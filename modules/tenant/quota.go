package tenant

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// 配额（T-62）：四个限额，每个都有**真实读取方**——查数据库或数进程内的东西，
// 不读任何「预先算好的缓存」。超限的行为写死一种：**拒绝**。
//
// 为什么只做拒绝不做降级：降级要回答「降到什么程度、降级期间数据怎么办」，
// 那是产品决策；而「超了就不让写」是唯一不需要额外解释的行为，也最容易被复现。

// 四种限额的名字，同时是 ctl_usage.kind 的闭集。
const (
	QuotaUsers   = "users"   // 用户数
	QuotaStorage = "storage" // 存储（MB）
	QuotaQPS     = "qps"     // 每秒请求数
	QuotaPlugins = "plugins" // 插件数
)

// Limits 是 ctl_tenant.limits_json 的形状。0 表示不限。
type Limits struct {
	Users     int64 `json:"users"`
	StorageMB int64 `json:"storageMB"`
	QPS       int64 `json:"qps"`
	Plugins   int64 `json:"plugins"`
}

// LoadLimits 读当前租户的配额。读不到或没配就返回全 0（不限）——
// 存量租户在配额表建立之前就在跑，默认拦住会让升级当场不可用。
// 限额缓存的 TTL。配额是人工改的低频配置，而 Check 现在挂在请求路径上，
// 每个请求都去 ctl_tenant 点查一次是没必要的往返。用量（usage）不缓存——那是另一回事。
const limitsTTL = 30 * time.Second

var (
	limitsMu    sync.RWMutex
	limitsCache = map[string]limitsEntry{}
)

type limitsEntry struct {
	l  Limits
	at time.Time
}

// ResetLimitCache 给测试与「刚改完配额要继续验」的场景用。
// 不调它也能生效，最多等 limitsTTL。
func ResetLimitCache() {
	limitsMu.Lock()
	limitsCache = map[string]limitsEntry{}
	limitsMu.Unlock()
}

func LoadLimits(ctx context.Context) Limits {
	tid := apptenant.Current(ctx)
	limitsMu.RLock()
	e, ok := limitsCache[tid]
	limitsMu.RUnlock()
	if ok && time.Since(e.at) < limitsTTL {
		return e.l
	}
	var raw string
	_ = apptenant.Platform().WithContext(ctx).
		Raw("select coalesce(limits_json,'') from ctl_tenant where code = ?", tid).
		Scan(&raw).Error
	var l Limits
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &l)
	}
	limitsMu.Lock()
	limitsCache[tid] = limitsEntry{l: l, at: time.Now()}
	limitsMu.Unlock()
	return l
}

// usageOf 是单个限额的读取方。每个限额都能当场算出来，不读「预先算好的缓存」。
//
// 为什么按 kind 分开而不是一次全算：Check 现在挂在请求路径上（quotaGate），
// 每个请求只关心一个限额。全算的话每请求要多跑 3 条 SQL，其中一条是
// `sum(fsize)` 全表聚合——限流本身变成了新的慢查询。
func usageOf(ctx context.Context, kind string) int64 {
	tid := apptenant.Current(ctx)
	switch kind {
	case QuotaUsers:
		var users int64
		_ = apptenant.DB(ctx).Raw("select count(*) from sys_user where tenant_id = ?", tid).Scan(&users).Error
		return users
	case QuotaStorage:
		// tool_oss_file 上没有 tenant_id（它不在租户数据表清单里），所以这个数是
		// **整个实例**的字节数，不是这个租户的。写在这里，不假装。
		var bytes int64
		_ = apptenant.DB(ctx).Raw("select coalesce(sum(fsize),0) from tool_oss_file").Scan(&bytes).Error
		return bytes / (1024 * 1024)
	case QuotaPlugins:
		var plugins int64
		_ = apptenant.Platform().WithContext(ctx).
			Raw("select count(*) from ctl_tenant_plugin where tenant_code = ? and enabled = b'1'", tid).
			Scan(&plugins).Error
		return plugins
	case QuotaQPS:
		return qpsOf(tid)
	}
	return 0
}

// usage 是四个限额一起算的版本，给「展示用量」这类一次要看全的场景用。
// 请求路径上不要用它——那是 usageOf 的活。
//
// 四项逐条赋值而不是循环：TEN007 判「每个限额都有读取方」，它按 `out[<kind>]`
// 逐个对账。写成 for 循环的话断言扫不到那四个字面量，于是「有读取方」这件事
// 在门禁上变成看不见——门禁看不见的保证等于没有保证。
func usage(ctx context.Context) map[string]int64 {
	out := map[string]int64{}
	out[QuotaUsers] = usageOf(ctx, QuotaUsers)
	out[QuotaStorage] = usageOf(ctx, QuotaStorage)
	out[QuotaQPS] = usageOf(ctx, QuotaQPS)
	out[QuotaPlugins] = usageOf(ctx, QuotaPlugins)
	return out
}

// QPS 是进程内滑动窗口：按秒计数，不落库。
//
// 为什么不落库：QPS 的粒度是秒，落库意味着每秒一次写，成本比限流本身还高；
// 而它天然只在单实例内成立——多实例部署时这个限额要换成 Redis 计数，写在这里。
var (
	qpsMu   sync.Mutex
	qpsBags = map[string]*qpsBag{}
)

type qpsBag struct {
	second int64
	count  int64
}

func qpsOf(tid string) int64 {
	qpsMu.Lock()
	defer qpsMu.Unlock()
	if b, ok := qpsBags[tid]; ok && b.second == time.Now().Unix() {
		return b.count
	}
	return 0
}

// Record 记一次用量：进程内计数 + 追加一行 ctl_usage。
//
// ctl_usage **只追加**：没有 UPDATE 也没有 DELETE（TEN012 判这条）。
// 账要对得上就不许改历史，写错了只能再追加一条冲正。
func Record(ctx context.Context, kind string, amount int64) {
	tid := apptenant.Current(ctx)
	if kind == QuotaQPS {
		qpsMu.Lock()
		sec := time.Now().Unix()
		b, ok := qpsBags[tid]
		if !ok || b.second != sec {
			b = &qpsBag{second: sec}
			qpsBags[tid] = b
		}
		b.count += amount
		qpsMu.Unlock()
	}
	_ = apptenant.Platform().WithContext(ctx).Exec(
		"insert into ctl_usage (id, tenant_code, kind, amount, crtim) values (?,?,?,?,NOW(6))",
		time.Now().UnixNano(), tid, kind, amount).Error
}

// HitQPS 给进程内的 QPS 计数 +1。
//
// 为什么单独一个函数而不是 Record：Record 会往 ctl_usage 追加一行，而 QPS 的粒度是秒
// ——每个请求写一行，用量表比业务表还大，写成本比限流本身还高。QPS 的读取方是
// 进程内的 qpsBags，不落库。
func HitQPS(ctx context.Context) {
	tid := apptenant.Current(ctx)
	if tid == "" {
		return
	}
	qpsMu.Lock()
	sec := time.Now().Unix()
	b, ok := qpsBags[tid]
	if !ok || b.second != sec {
		b = &qpsBag{second: sec}
		qpsBags[tid] = b
	}
	b.count++
	qpsMu.Unlock()
}

// Check 判这一次操作会不会超限。超了就拒绝——这是唯一的行为，没有降级分支。
func Check(ctx context.Context, kind string, delta int64) error {
	l := LoadLimits(ctx)
	var limit int64
	switch kind {
	case QuotaUsers:
		limit = l.Users
	case QuotaStorage:
		limit = l.StorageMB
	case QuotaQPS:
		limit = l.QPS
	case QuotaPlugins:
		limit = l.Plugins
	default:
		return fmt.Errorf("未知的限额类型 %q：闭集是 %v", kind, []string{QuotaUsers, QuotaStorage, QuotaQPS, QuotaPlugins})
	}
	if limit <= 0 {
		return nil // 0 表示不限
	}
	now := usageOf(ctx, kind)
	if now+delta > limit {
		return fmt.Errorf("超出 %s 限额：当前 %d，本次 %+d，上限 %d（超限即拒绝，不做降级）",
			kind, now, delta, limit)
	}
	return nil
}
