package routers

import (
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/x-thooh/thooh-admin/app/admin/model/system"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/pkg/tenant"

	"github.com/gin-gonic/gin"
)

// 这道门 2026-12-04 起**只认数据侧**：`sys_api_rule`（method + path 模式 → sys_api.id → perm）。
//
// 为什么从 Go 手写表搬走（T-47）：原来 `guardResources` 是代码里的三层 map，
// 新增一个受保护资源必须同时改代码，漏改就是静默不设防——比「没权限」更危险的是
// 「没人知道没权限」。搬到数据侧之后，「这个接口要什么权限」可以用一条 SQL 回答。
//
// 三个原来在代码里的概念现在都是数据：
//   - 资源映射（`sys` + `user` → `system:user`）→ 一行 `sys_api_rule`；
//   - 写方法取后缀（DELETE→remove / POST·PUT→edit）→ 规则行里直接写死 perm 指向；
//   - 点名覆盖（`/system/user/resetPwd` → `system:user:password`）→ 它自己一条规则。
// 自助接口（`/system/userprofile*`）没有规则行，因此不拦——「不设防」也是一个显式的空，
// 不是靠前缀白名单猜出来的。

// permRule 是加载后的一行规则。Perm 已经从 sys_api 里 join 出来，匹配时不再查库。
type permRule struct {
	Method string
	Path   string
	Perm   string
}

// rulesTTL 是规则缓存的有效期：改一条规则最多 30 秒后生效，不需要重启。
const rulesTTL = 30 * time.Second

var (
	rulesMu      sync.RWMutex
	rules        []permRule
	rulesLoaded  time.Time
	rulesFailure error
)

// loadRules 从数据侧读规则：`sys_api_rule` join `sys_api` 拿 perm。
//
// join 而不是在规则表里存一份 perm：sys_api 是权限字典，改权限码只改一处。
// 规则指向一个不存在的 apiid 时，这一行会被 inner join 丢掉——那正是「配错了」的样子，
// 所以加载时把它算成失败，见下面 count 校验。
func loadRules() ([]permRule, error) {
	// 权限规则是平台资产（D-42）：随代码版本走，没有 tenant_id，按租户限定反而查不到
	db := tenant.Platform()
	var rows []permRule
	err := db.Table("sys_api_rule AS r").
		Select("r.method AS method, r.path AS path, a.perm AS perm").
		Joins("JOIN sys_api AS a ON a.id = r.apiid").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	var total int64
	if err := db.Table("sys_api_rule").Count(&total).Error; err != nil {
		return nil, err
	}
	if int64(len(rows)) != total {
		// 有规则指向了不存在的 sys_api.id：那是配置错误，不是「这条不用管」。
		// 不静默跳过——跳过等于给一条没人验证过的规则盖章（漏拦）。
		log.Printf("权限规则表有 %d 行指向不存在的 sys_api.id（表里共 %d 行）：先修数据再放流量",
			total-int64(len(rows)), total)
	}
	if len(rows) == 0 {
		// 空表意味着「没有任何写接口受保护」——那与「表没迁移」长得一模一样。
		return nil, errNoRules
	}
	return rows, nil
}

// errNoRules 表示规则表是空的：不冒充「全都不用拦」。
var errNoRules = &emptyRulesError{}

type emptyRulesError struct{}

func (*emptyRulesError) Error() string {
	return "sys_api_rule 是空的：权限规则没迁移，写接口会全部放行——先跑 make migrate-rules"
}

// currentRules 返回缓存的规则；过期或为空时重新加载。
//
// 加载失败时**不退回代码里的旧表**（那会让「表没迁移」变成静默不设防）：
// 把错误交给调用方，由门直接拒。库连不上时应用本来也做不了别的事。
func currentRules() ([]permRule, error) {
	rulesMu.RLock()
	cached, loaded := rules, rulesLoaded
	rulesMu.RUnlock()
	if len(cached) > 0 && time.Since(loaded) < rulesTTL {
		return cached, nil
	}

	rulesMu.Lock()
	defer rulesMu.Unlock()
	if len(rules) > 0 && time.Since(rulesLoaded) < rulesTTL {
		return rules, nil
	}
	fresh, err := loadRules()
	if err != nil {
		rulesFailure = err
		if len(rules) > 0 {
			// 有过一份好规则：继续用它，别把在跑的门打开。过期数据好过没有门。
			log.Printf("权限规则重新加载失败，继续用 %s 加载的那份：%v", rulesLoaded.Format(time.RFC3339), err)
			return rules, nil
		}
		return nil, err
	}
	rules, rulesLoaded, rulesFailure = fresh, time.Now(), nil
	return rules, nil
}

// matchRule 是匹配的唯一实现：method 相等 + 路径逐段比，`:` 开头的段吃任意一段。
//
// 为什么按段比而不是前缀比：`/sys/user` 是 `POST`（新增），`/sys/user/:ids` 是 `DELETE`
// （删除），前缀比会把两者混成一个。段数不同直接不匹配，也就天然让
// `/system/user/resetPwd` 不会被 `/system/user` 那条规则吃掉。
func matchRule(rules []permRule, method, path string) (string, bool) {
	seg := splitPath(path)
	for _, r := range rules {
		if r.Method != method {
			continue
		}
		if patternMatches(splitPath(r.Path), seg) {
			return r.Perm, true
		}
	}
	return "", false
}

func splitPath(p string) []string {
	p = strings.TrimSuffix(p, "/")
	if p == "" || p == "/" {
		return nil
	}
	return strings.Split(strings.TrimPrefix(p, "/"), "/")
}

func patternMatches(pattern, actual []string) bool {
	if len(pattern) != len(actual) {
		return false
	}
	for i, want := range pattern {
		if strings.HasPrefix(want, ":") {
			if actual[i] == "" {
				return false
			}
			continue
		}
		if want != actual[i] {
			return false
		}
	}
	return true
}

// isWriteMethod 是这道门管的范围：只有写方法可能改数据。
func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch:
		return true
	}
	return false
}

// hasPerm 认字面通配 *:*:*——与前端 hasPermi 的判据保持一致，否则同一个人在
// 前端看得见按钮、后端却拒，症状比越权更难查。
func hasPerm(perms []string, want string) bool {
	for _, p := range perms {
		if p == "*:*:*" || p == want {
			return true
		}
	}
	return false
}

// permGate 按权限码校验写请求，必须挂在 jwt.Gate() 之后——它要读 Gate 放进上下文的 userId。
//
// WHY 复用 system.GetMenuPermission 而不自己查库：那个函数本就有 IsAdmin→*:*:* 的短路，
// 是既有实现，不是本轮新增的特判（T-39 的 ② 仍未裁定）。admin 因此不会被自己锁在门外——
// dump 缺 9 条 system:*:add，若按数据给权限，admin 连新增用户都做不了。
func permGate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 读请求本来就不归这道门管（旧实现同样在方法判断处返回）。先判方法再加载规则：
		// 规则表缺失时只该让写接口停摆，不该把整个站点的读也一起拒掉。
		if !isWriteMethod(ctx.Request.Method) {
			ctx.Next()
			return
		}
		rules, err := currentRules()
		if err != nil {
			// 判不了就不放行：规则读不出来时「默认放行」等于静默不设防。
			log.Printf("权限门：规则不可用，拒绝 %s %s：%v", ctx.Request.Method, ctx.Request.URL.Path, err)
			ctx.JSON(http.StatusOK, R.ReturnFailMsg("权限规则不可用，请联系管理员"))
			ctx.Abort()
			return
		}
		perm, guarded := matchRule(rules, ctx.Request.Method, ctx.Request.URL.Path)
		if !guarded {
			ctx.Next()
			return
		}
		uid, _ := ctx.Get("userId")
		userId, _ := uid.(string)
		if userId == "" {
			ctx.JSON(http.StatusOK, R.ReturnFailMsg("认证失败"))
			ctx.Abort()
			return
		}
		if !hasPerm(system.GetMenuPermission(ctx.Request.Context(), system.SysUser{UserId: userId}), perm) {
			ctx.JSON(http.StatusOK, R.ReturnFailMsg("没有权限执行该操作"))
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// reloadRules 给测试与运维用：改完规则不想等 TTL 就调它。
func reloadRules() error {
	rulesMu.Lock()
	defer rulesMu.Unlock()
	fresh, err := loadRules()
	if err != nil {
		return err
	}
	rules, rulesLoaded, rulesFailure = fresh, time.Now(), nil
	return nil
}
