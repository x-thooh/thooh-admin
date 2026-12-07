package singlec

import "github.com/x-thooh/thooh-admin/pkg/plugin"

// 这一行就是这个模块的全部注册声明。原来要手改 app/admin/router.go 里的
// import 与 singlec.Init(e)，漏一处路由静默不存在、编译照过（矩阵 A1）。
//
// Migrate 显式写 nil：本模块的表结构由 thooh-go.sql 与 cmd/migrate/sql 提供，
// 没有插件自己的迁移。PLG002 要求这一项「想过」而不是漏掉。
func init() {
	plugin.Register(plugin.Manifest{
		Name:    "singlec",
		Kind:    plugin.KindBuild,
		Init:    Init,
		Migrate: nil,
	})
}
