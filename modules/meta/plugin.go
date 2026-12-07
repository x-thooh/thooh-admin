package meta

import "github.com/x-thooh/thooh-admin/pkg/plugin"

// 元数据层（D-36 的 meta）：它自己是一个 build 型插件，但它产出的资源是运行时的——
// 加一个 tool_form 行就有 CRUD，不改代码。
func init() {
	plugin.Register(plugin.Manifest{
		Name:    "meta",
		Kind:    plugin.KindMeta,
		Init:    Init,
		Migrate: nil,
	})
}
