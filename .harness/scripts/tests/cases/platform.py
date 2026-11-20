"""platform：分层、错误透传、事务欠账代理四条断言的违规样本与正对照。

每条断言一个违规样本、一个正对照——正对照存在的理由：这四条全靠形状启发式
（哪个文件算什么层、哪个 import 算跨模块），只有「不该报的没报」才能证明判据没顺手误伤。
"""

from scopes import platform as sc_platform
from support import codes_of, ctx_for, new_root

NAME = "platform"

GIN_IMPORT = 'package a\n\nimport (\n\t"github.com/gin-gonic/gin"\n)\n'

# a 模块 import b 模块本体：b 目录里有 api.go
IMP_MODULE = 'package a\n\nimport (\n\t"github.com/x-thooh/thooh-admin/modules/b"\n)\n'

# a 模块 import 共享模型包：目标目录只有 model.go
IMP_SHARED = 'package a\n\nimport (\n\t"github.com/x-thooh/thooh-admin/modules/sys/actor"\n)\n'

ERR_RETURN = (
    "package a\n\n"
    "func Get() string {\n"
    "\terr := do()\n"
    "\tif err != nil {\n"
    '\t\treturn "" + err.Error()\n'
    "\t}\n"
    '\treturn ""\n'
    "}\n"
)

DEFER_RECOVER = (
    "package a\n\n"
    "func Save() {\n"
    "\tdefer func() {\n"
    "\t\tif r := recover(); r != nil {\n"
    "\t\t\tpanic(r)\n"
    "\t\t}\n"
    "\t}()\n"
    "}\n"
)

DEFER_ONLY = (
    "package a\n\n"
    "func Save() {\n"
    "\tdefer func() {\n"
    "\t\tclose(x)\n"
    "\t}()\n"
    "}\n"
)


def codes(files):
    findings = []
    sc_platform.run(ctx_for(new_root(files)), findings)
    return codes_of(findings)


def cases():
    return [
        ("LAY001", "model.go 里 import gin", "LAY001" in codes({"modules/a/model.go": GIN_IMPORT})),
        ("LAY001m", "持久化层判据也认 */model/*.go 这条形状",
         "LAY001" in codes({"app/admin/model/system/x.go": GIN_IMPORT})),
        ("LAY001n", "正对照：api.go 里 import gin 不报", "LAY001" in codes({"modules/a/api.go": GIN_IMPORT})),
        ("LAY002", "模块 import 了另一个含 api.go 的模块",
         "LAY002" in codes({"modules/a/api.go": IMP_MODULE, "modules/b/api.go": "package b\n"})),
        ("LAY002n", "正对照：import 只有 model.go 的共享包不报",
         "LAY002" in codes({"modules/a/api.go": IMP_SHARED, "modules/sys/actor/model.go": "package actor\n"})),
        ("ERR001", "api.go 把 err.Error() 塞进返回", "ERR001" in codes({"modules/a/api.go": ERR_RETURN})),
        ("ERR001n", "正对照：service.go 里写日志用的 err.Error() 不报",
         "ERR001" in codes({"modules/a/service.go": ERR_RETURN})),
        ("TXN001", "model.go 用 defer+recover 兜底补偿",
         "TXN001" in codes({"modules/a/model.go": DEFER_RECOVER})),
        ("TXN001n", "正对照：只有 defer 没有 recover 不报",
         "TXN001" in codes({"modules/a/model.go": DEFER_ONLY})),
        ("PLT001", "仓库根漏进 .go/ 模块缓存",
         "PLT001" in codes({".go/pkg/mod/protobuf@v1.30.0/x.go": "package x\n",
                            "modules/a/model.go": "package a\n"})),
        ("PLT001n", "正对照：没有 .go/ 的仓库", "PLT001" in codes({"modules/a/model.go": "package a\n"})),
    ]
