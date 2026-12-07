package tenant

import (
	"context"
	"testing"

	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// T-62 的停机条件：四个限额各有读取方、超限即拒绝、ctl_usage 只追加。
//
// 没有 THOOH_TEST_MYSQL 就 Skip，跳过的不是通过。
func TestQuotaLimits(t *testing.T) {
	loadTestDB(t)
	base := apptenant.Platform()
	ctx := apptenant.WithContext(context.Background(), "default")

	cleanup := func() {
		_ = base.Exec("update ctl_tenant set limits_json = NULL where code = 'default'").Error
		_ = base.Exec("delete from ctl_usage where tenant_code = 'default'").Error
		// 限额有 TTL 缓存：这里用原始 SQL 改库，缓存不知道，不清就会读到上一轮的旧值
		ResetLimitCache()
	}
	cleanup()
	t.Cleanup(cleanup)

	// 1) 没配额 = 不限
	if err := Check(ctx, QuotaUsers, 1000); err != nil {
		t.Fatalf("没配配额却拦了：%v", err)
	}

	// 2) 配上限额，四个读取方都要能当场算出数
	if err := base.Exec(
		`update ctl_tenant set limits_json = '{"users":1,"storageMB":1,"qps":2,"plugins":1}' where code='default'`).Error; err != nil {
		t.Fatalf("写配额失败：%v", err)
	}
	// 绕过应用层直接改库，缓存必须手动清——这正是 ResetLimitCache 存在的理由
	ResetLimitCache()
	l := LoadLimits(ctx)
	if l.Users != 1 || l.QPS != 2 || l.Plugins != 1 || l.StorageMB != 1 {
		t.Fatalf("读回来的配额不对：%+v", l)
	}
	got := usage(ctx)
	for _, k := range []string{QuotaUsers, QuotaStorage, QuotaQPS, QuotaPlugins} {
		if _, ok := got[k]; !ok {
			t.Fatalf("限额 %q 没有读取方", k)
		}
	}

	// 3) 超限即拒绝：默认租户本来就有多个用户，再加一个必然超
	if err := Check(ctx, QuotaUsers, 1); err == nil {
		t.Fatal("用户数超限没被拒绝")
	}
	// 插件同理：先记一条用量把窗口拉起来，再验 QPS
	Record(ctx, QuotaQPS, 1)
	Record(ctx, QuotaQPS, 1)
	if err := Check(ctx, QuotaQPS, 1); err == nil {
		t.Fatalf("QPS 超限没被拒绝（当前 %d，上限 %d）", usage(ctx)[QuotaQPS], l.QPS)
	}

	// 4) ctl_usage 只追加：记录几次就有几行
	before := countUsage(t)
	Record(ctx, QuotaUsers, 1)
	if after := countUsage(t); after != before+1 {
		t.Fatalf("记一次用量后行数 %d → %d，期望 +1", before, after)
	}
}

func countUsage(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := apptenant.Platform().Raw("select count(*) from ctl_usage where tenant_code = 'default'").Scan(&n).Error; err != nil {
		t.Fatalf("数用量行失败：%v", err)
	}
	return n
}
