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

# 正对照要满足同域**所有**断言：UIS001 看 fixture，PLG003 看开关表与校验代码。
# 少一样，正对照就会被同域的另一条断言打红——那不是断言坏了，是样本不够完整。
UI_OK = '{"schemaVersion": 1, "resource": "x", "list": {}, "form": {}, "perms": [], "dicts": {}}'

OK_BASE = {
    "tests/ui-schema/x.json": UI_OK,
    "thooh-go.sql": "CREATE TABLE `ctl_tenant_plugin`  (\n  `tenant_code` varchar(32) NOT NULL\n) ENGINE = InnoDB;\n",
    "modules/tenant/plugin_switch.go": """package tenant

import "github.com/x-thooh/thooh-admin/pkg/plugin"

func SetPlugin(name string) error {
	_ = plugin.All()
	return nil
}
""",
}

SWITCH_NO_CHECK = """package tenant

func SetPlugin(name string) error {
	return nil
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
         bool(codes_for({**OK_BASE,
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
        ("PLG003", "写开关的地方没查注册表：未注册的插件名会被放行",
         "PLG003" in codes_for({
             "thooh-go.sql": "CREATE TABLE `ctl_tenant_plugin`  (\n  `tenant_code` varchar(32) NOT NULL\n) ENGINE = InnoDB;\n",
             "modules/tenant/plugin_switch.go": SWITCH_NO_CHECK,
         })),
        ("UIS001", "fixture 缺段：没有 perms",
         "UIS001" in codes_for({
             "tests/ui-schema/x.json": '{"schemaVersion": 1, "resource": "a", "list": {}, "form": {}, "dicts": {}}',
         })),
        ("UIS00n", "正对照：四段齐且版本在",
         bool(codes_for({**OK_BASE,
             "tests/ui-schema/x.json": '{"schemaVersion": 1, "resource": "a", "list": {}, "form": {}, "perms": [], "dicts": {}}',
         }))),
        ("PLG00m", "正对照：Migrate 显式写 nil",
         bool(codes_for({**OK_BASE,
             "modules/alpha/router.go": ROUTER,
             "modules/alpha/plugin.go": PLUGIN_OK % "alpha",
         }))),
    ]
