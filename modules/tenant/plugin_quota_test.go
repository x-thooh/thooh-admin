package tenant

import (
	"context"
	"testing"

	"github.com/x-thooh/thooh-admin/pkg/plugin"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// SetPlugin 必须按**被操作的租户**（tenantCode 参数）判配额，而不是按 ctx 里的租户。
//
// 这个函数是平台运营的操作：调用方 ctx 里可能没有租户。按 ctx 判的话，
// Current(ctx) 是空串，LoadLimits 查 code=” 查不到，限额全 0 = 不限——
// 超限的租户照样能开插件，而写开关行用的却是 tenantCode。判据与写入不是同一个租户。
func TestSetPluginJudgesQuotaOnTargetTenant(t *testing.T) {
	loadTestDB(t)
	plugin.Register(plugin.Manifest{Name: "quota-probe", Kind: plugin.KindBuild})
	base := apptenant.Platform()
	const code = "quotaprobe"
	cleanup := func() {
		_ = base.Exec("delete from ctl_tenant where code = ?", code).Error
		_ = base.Exec("delete from ctl_tenant_plugin where tenant_code = ?", code).Error
		ResetLimitCache()
	}
	cleanup()
	t.Cleanup(cleanup)

	// 插件限额 1，且已开满 1 个
	if err := base.Exec(`insert into ctl_tenant (code,name,isolation,status,limits_json) values (?,?,?,?,?)`,
		code, "配额探针", "row", "active", `{"plugins":1}`).Error; err != nil {
		t.Fatalf("建租户失败：%v", err)
	}
	if err := base.Exec(`insert into ctl_tenant_plugin (tenant_code,plugin_name,enabled,crtim) values (?,?,b'1',NOW(6))`,
		code, "ui").Error; err != nil {
		t.Fatalf("占插件名额失败：%v", err)
	}
	ResetLimitCache()

	// ctx 无租户：平台运营调用的真实形状。已满额，必须被拦。
	err := SetPlugin(context.Background(), code, "quota-probe", true)
	if err == nil {
		t.Fatalf("已满额却放行：判据读的是 ctx 租户（空串→不限），不是参数 tenantCode")
	}
	t.Logf("如预期拒绝：%v", err)

	// 正对照：同租户 ctx 有租户时也要同样拒绝——证明判据不是「ctx 有没有租户」决定的
	ctx2 := apptenant.WithContext(context.Background(), code)
	if err := SetPlugin(ctx2, code, "quota-probe", true); err == nil {
		t.Fatalf("ctx 带租户时也满额，却放行了")
	}
}
