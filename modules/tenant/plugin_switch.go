package tenant

import (
	"context"
	"fmt"

	"github.com/x-thooh/thooh-admin/common/json/boolx"
	"github.com/x-thooh/thooh-admin/common/json/timex"
	"github.com/x-thooh/thooh-admin/pkg/plugin"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// CtlTenantPlugin 是租户级插件开关。每一行的 plugin_name 必须指向一个已注册的 manifest
// ——指向不存在的插件不是「暂时没实现」，是账对不上（PLG003）。
type CtlTenantPlugin struct {
	TenantCode string     `json:"tenantCode" gorm:"column:tenant_code;type:varchar(32);primaryKey"`
	PluginName string     `json:"pluginName" gorm:"column:plugin_name;type:varchar(64);primaryKey"`
	Enabled    boolx.Bool `json:"enabled" gorm:"column:enabled"`
	Crtim      timex.Time `json:"crtim" gorm:"column:crtim"`
}

func (CtlTenantPlugin) TableName() string {
	return "ctl_tenant_plugin"
}

// SetPlugin 开关一个插件。插件名不在注册表里就拒绝——账号与账对不上比「静默没生效」好查。
func SetPlugin(ctx context.Context, tenantCode, name string, enabled bool) error {
	known := false
	for _, m := range plugin.All() {
		if m.Name == name {
			known = true
			break
		}
	}
	if !known {
		return fmt.Errorf("插件 %q 不在注册表里（已注册：%d 个）", name, len(plugin.All()))
	}
	// 配额判据必须按**被操作的那个租户**（tenantCode）算，不是按 ctx 里的租户。
	//
	// 这个函数是平台运营的操作：调用方 ctx 里可能根本没有租户（平台身份），
	// Current(ctx) 是空串，LoadLimits 查 code='' 查不到，限额全 0 = 不限——
	// 超限的租户照样能开。真库复现过：限额 1、已开满，ctx 无租户时返回 nil。
	// 写开关行用的也是 tenantCode，判据与写入必须是同一个租户，否则两件事各说各的。
	ctx = apptenant.WithContext(ctx, tenantCode)
	// 插件数限额（T-62）：只在「开」的时候 +1。「关」不释放额度——已经记在
	// ctl_usage 里的用量是事实，改它等于改历史；要降下来由平台运营改 limits_json。
	if enabled {
		if err := Check(ctx, QuotaPlugins, 1); err != nil {
			return err
		}
	}
	// 仓外进程（process 层）：开关它等于起停它。build/meta 两层没有进程，
	// 它们的开与关只影响路由是否可见，不在这里处理。
	if spec, ok := plugin.ProcessSpecOf(name); ok {
		if enabled {
			if err := plugin.Processes.Start(ctx, spec); err != nil {
				return fmt.Errorf("启动仓外插件 %q 失败：%w", name, err)
			}
		} else {
			_ = plugin.Processes.Stop(ctx, name)
		}
	}

	db := apptenant.Platform().WithContext(ctx)
	row := CtlTenantPlugin{TenantCode: tenantCode, PluginName: name}
	if err := db.Where("tenant_code = ? AND plugin_name = ?", tenantCode, name).
		Assign(map[string]any{"enabled": enabled}).FirstOrCreate(&row).Error; err != nil {
		return fmt.Errorf("开关插件 %q 失败：%w", name, err)
	}
	return nil
}

// PluginEnabled 判某个租户开了没开某个插件。没有这一行时按「开」处理：
// 存量模块在开关表建立之前就已经在跑，默认关掉会让升级当场变白屏。
func PluginEnabled(ctx context.Context, tenantCode, name string) bool {
	var rows []CtlTenantPlugin
	if err := apptenant.Platform().WithContext(ctx).
		Where("tenant_code = ? AND plugin_name = ?", tenantCode, name).Find(&rows).Error; err != nil {
		return true
	}
	if len(rows) == 0 {
		return true
	}
	return bool(rows[0].Enabled)
}
