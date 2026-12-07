"""plugin：注册表。

夹具是一棵只有模块目录的假仓库。PLG001 的违规样本是「有 router.go 没 plugin.go」与
「两个模块同名」，正对照是「每个模块都有 plugin.go 且名字不同」。
PLG002 的违规样本是 Manifest 里漏了 Migrate。
"""

from scopes import plugin as sc_plugin
from support import codes_of, ctx_for, new_root

NAME = "plugin"

ROUTER = """package demo

import "github.com/gin-gonic/gin"

func Init(e *gin.Engine) {
}
"""

PLUGIN_OK = """package demo

import "github.com/x-thooh/thooh-admin/pkg/plugin"

func init() {
	plugin.Register(plugin.Manifest{
		Name:    "%s",
		Kind:    plugin.KindBuild,
		Init:    Init,
		Migrate: nil,
	})
}
"""

PLUGIN_NO_MIGRATE = """package demo

import "github.com/x-thooh/thooh-admin/pkg/plugin"

func init() {
	plugin.Register(plugin.Manifest{
		Name: "alpha",
		Kind: plugin.KindBuild,
		Init: Init,
	})
}
"""


def codes_for(files):
    root = new_root(files)
    out = []
    sc_plugin.run(ctx_for(root), out)
    return codes_of(out)


def cases():
    return [
        ("PLG001", "模块定义了 Init 却没有 plugin.go",
         "PLG001" in codes_for({"modules/demo/router.go": ROUTER})),
        ("PLG001", "两个模块注册了同一个名字",
         "PLG001" in codes_for({
             "modules/alpha/router.go": ROUTER,
             "modules/alpha/plugin.go": PLUGIN_OK % "same",
             "modules/beta/router.go": ROUTER,
             "modules/beta/plugin.go": PLUGIN_OK % "same",
         })),
        ("PLG00n", "正对照：两个模块各自 plugin.go 且名字不同",
         bool(codes_for({
             "modules/alpha/router.go": ROUTER,
             "modules/alpha/plugin.go": PLUGIN_OK % "alpha",
             "modules/beta/router.go": ROUTER,
             "modules/beta/plugin.go": PLUGIN_OK % "beta",
         }))),
        ("PLG002", "Manifest 里漏了 Migrate",
         "PLG002" in codes_for({
             "modules/alpha/router.go": ROUTER,
             "modules/alpha/plugin.go": PLUGIN_NO_MIGRATE,
         })),
        ("PLG00m", "正对照：Migrate 显式写 nil",
         bool(codes_for({
             "modules/alpha/router.go": ROUTER,
             "modules/alpha/plugin.go": PLUGIN_OK % "alpha",
         }))),
    ]
