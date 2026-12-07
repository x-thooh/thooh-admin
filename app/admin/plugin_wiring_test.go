package admin

import (
	"testing"

	"github.com/x-thooh/thooh-admin/pkg/plugin"
)

// 注册表装配的验收：模块与定时任务 handler 都进了同一张表。
//
// 这个测试在 package admin 里，import 它的同时就会跑各模块（含 tesk）的 init()——
// 这正是「按 import 触发注册」这件事的可验证形态。
func TestPluginWiring(t *testing.T) {
	mods := plugin.All()
	if len(mods) == 0 {
		t.Fatal("一个模块都没注册：plugin.InitAll 会挂不出任何路由")
	}
	seen := map[string]bool{}
	for _, m := range mods {
		if seen[m.Name] {
			t.Fatalf("模块名 %q 重复", m.Name)
		}
		seen[m.Name] = true
		// 仓内模块只可能是 build（编译期加载）或 meta（元数据驱动，T-59）：
		// process 层在仓外，不该出现在这张表里
		if m.Kind != plugin.KindBuild && m.Kind != plugin.KindMeta {
			t.Fatalf("模块 %q 的 Kind 是 %q，仓内模块只能是 build 或 meta", m.Name, m.Kind)
		}
		if m.Init == nil {
			t.Fatalf("模块 %q 没有 Init：注册了但挂不出路由", m.Name)
		}
	}

	jobs := plugin.Jobs()
	if len(jobs) == 0 {
		t.Fatal("一个定时任务 handler 都没注册：cron 里写死的 map 已经退役，没注册就一个都跑不了")
	}
	if _, ok := plugin.Job("ryTask.ryNoParams"); !ok {
		t.Fatalf("ryTask.ryNoParams 不在注册表里（已注册：%v）：tesk 的 init 没跑，检查 router.go 的引用", jobs)
	}
}
