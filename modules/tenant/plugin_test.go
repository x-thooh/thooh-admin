package tenant

import (
	"context"
	"testing"

	"github.com/x-thooh/thooh-admin/pkg/plugin"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// PLG003 的判据：开关表里的每一行都必须指向一个已注册的 manifest。
// 这条要读数据库，静态判不了，所以它是用例而不是 scope 里的断言。
//
// 没有 THOOH_TEST_MYSQL 就 Skip（loadTestDB 里判），跳过的不是通过。
func TestTenantPluginSwitch(t *testing.T) {
	loadTestDB(t)
	ctx := context.Background()

	// 造一个注册项：本包没 import 任何模块，注册表默认是空的
	plugin.Register(plugin.Manifest{Name: "t58-probe", Kind: plugin.KindBuild, Migrate: nil})

	if err := SetPlugin(ctx, "default", "t58-probe", false); err != nil {
		t.Fatalf("注册过的插件开关失败：%v", err)
	}
	t.Cleanup(func() {
		_ = apptenant.Platform().Exec("delete from ctl_tenant_plugin where plugin_name = ?", "t58-probe").Error
	})
	if PluginEnabled(ctx, "default", "t58-probe") {
		t.Fatal("刚关掉的插件读回来还是启用")
	}
	if err := SetPlugin(ctx, "default", "t58-probe", true); err != nil {
		t.Fatalf("再开失败：%v", err)
	}
	if !PluginEnabled(ctx, "default", "t58-probe") {
		t.Fatal("刚开的插件读回来还是关的")
	}

	// 不在注册表里的名字必须被拒
	if err := SetPlugin(ctx, "default", "no-such-plugin", true); err == nil {
		t.Fatal("不存在的插件也被放行了：开关表里的行会指向没人实现的东西")
	}
}
