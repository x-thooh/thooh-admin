"""platform：分层、错误透传、事务欠账代理、GOPATH 泄漏、产物引用七条断言的违规样本与正对照。

每条断言一个违规样本、一个正对照——正对照存在的理由：这四条全靠形状启发式
（哪个文件算什么层、哪个 import 算跨模块），只有「不该报的没报」才能证明判据没顺手误伤。
"""

from scopes import platform as sc_platform
from support import codes_of, ctx_for, git, new_root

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

ERR_LOG = (
    "package a\n\n"
    "func Get() string {\n"
    "\terr := do()\n"
    "\tif err != nil {\n"
    '\t\tlog.Printf("失败：%v", err.Error())\n'
    '\t\treturn "系统繁忙，请稍后重试"\n'
    "\t}\n"
    '\treturn ""\n'
    "}\n"
)

ERR_BOTH = (
    "package a\n\n"
    "func Get() string {\n"
    "\terr := do()\n"
    "\tif err != nil {\n"
    '\t\tlog.Printf("失败：%v", err.Error())\n'
    '\t\treturn "" + err.Error()\n'
    "\t}\n"
    '\treturn ""\n'
    "}\n"
)

# T-53 清完之后 model 层的正面写法：一个事务，错误靠返回值传，没有 recover
TX_SAVE = (
    "package a\n\n"
    "import \"gorm.io/gorm\"\n\n"
    "func Save(tx *gorm.DB, db *gorm.DB) error {\n"
    "\treturn db.Transaction(func(tx *gorm.DB) error {\n"
    "\t\treturn tx.Create(&struct{}{}).Error\n"
    "\t})\n"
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


def codes_with_git(files, add=()):
    """在临时仓库里 git init + git add 指定路径，再跑一遍：STL006 的运行时目录要问 git。"""
    root = new_root(files)
    git(root, "init", "-q")
    for rel in add:
        git(root, "add", "--", rel)
    findings = []
    sc_platform.run(ctx_for(root), findings)
    return codes_of(findings)


def err001(files):
    """取 ERR001 那条发现，核档位与条数：同一行既有日志又有裸返回时只该算一处。"""
    findings = []
    sc_platform.run(ctx_for(new_root(files)), findings)
    for finding in findings:
        if finding.code == "ERR001":
            return finding
    return None


MOUNT = 'r.Static("/admin", "./web/admin")'
DUMP = "INSERT INTO `sys_menu` VALUES (1, b'1', b'0', '%s', NULL);\n"
JS = 'var p="./real/index";\n'


def severity_of(files, code):
    """取某条 code 的档位：升档（WARN→ERROR）也必须被样本卡住，否则改回去没人红。"""
    findings = []
    sc_platform.run(ctx_for(new_root(files)), findings)
    for finding in findings:
        if finding.code == code:
            return finding.severity
    return None


def cases():
    return [
        ("LAY001", "model.go 里 import gin", "LAY001" in codes({"modules/a/model.go": GIN_IMPORT})),
        ("LAY001e", "LAY001 是 ERROR 档：升档之后回退成 WARN 要让样本红",
         severity_of({"modules/a/model.go": GIN_IMPORT}, "LAY001") == "ERROR"),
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
        ("ERR001b", "正对照：api.go 里写日志的 err.Error() 不报——原始错误要留在日志里",
         "ERR001" in codes({"modules/a/api.go": ERR_LOG})),
        ("ERR001c", "api.go 里既有日志又有裸返回：ERROR 档，且只算返回那一处",
         (lambda f: f is not None and f.severity == "ERROR" and f.line == 1
          and "1 处" in f.message)(err001({"modules/a/api.go": ERR_BOTH}))),
        ("TXN001", "model.go 用 defer+recover 兜底补偿",
         "TXN001" in codes({"modules/a/model.go": DEFER_RECOVER})),
        ("TXN001e", "TXN001 是 ERROR 档：原子性该由事务给，回删补偿不许悄悄回到 WARN",
         severity_of({"modules/a/model.go": DEFER_RECOVER}, "TXN001") == "ERROR"),
        ("TXN001t", "正对照：把回删补偿换成 gorm 事务后不报（T-53 的正面做法）",
         "TXN001" in codes({"modules/a/model.go": TX_SAVE})),
        ("TXN001n", "正对照：只有 defer 没有 recover 不报",
         "TXN001" in codes({"modules/a/model.go": DEFER_ONLY})),
        ("PLT001", "仓库根漏进 .go/ 模块缓存",
         "PLT001" in codes({".go/pkg/mod/protobuf@v1.30.0/x.go": "package x\n",
                            "modules/a/model.go": "package a\n"})),
        ("PLT001n", "正对照：没有 .go/ 的仓库", "PLT001" in codes({"modules/a/model.go": "package a\n"})),
        # STL006 分两类：构建产物缺了 = 真死（ERROR）；运行时目录缺了 = 正确状态（不报）
        ("STL006", "构建产物缺失：这条路由真的取不到东西",
         "STL006" in codes({"app/core/routers/routers.go": 'r.Static("/admin", "./web/missing")',
                            "modules/a/model.go": "package a\n"})),
        ("STL006n", "正对照：构建产物存在",
         "STL006" in codes({"app/core/routers/routers.go": MOUNT, "web/admin/index.html": "x",
                            "modules/a/model.go": "package a\n"})),
        ("STL006r", "正对照：运行时上传目录缺失是对的，不报（gin 会 MkdirAll）",
         "STL006" in codes({"app/core/routers/routers.go": 'r.Static("/profile", "./static/images")',
                            "modules/a/model.go": "package a\n"})),
        ("STL006t", "运行时上传目录被 git 跟踪：上传的文件会随提交进仓库",
         "STL006" in codes_with_git(
             {"app/core/routers/routers.go": 'r.Static("/profile", "./static/images")',
              "modules/a/model.go": "package a\n",
              "static/images/keep.png": "x"}, add=["static/images/keep.png"])),

        ("STL007", "web/ 下有目录既没挂载也没登记",
         "STL007" in codes({"app/core/routers/routers.go": MOUNT,
                            "web/admin/index.html": "x", "web/orphan/index.html": "x"})),
        ("STL007n", "正对照：未挂载但已在保留清单里逐条写理由",
         "STL007" in codes({"app/core/routers/routers.go": MOUNT,
                            "web/admin/index.html": "x", "web/orphan/index.html": "x",
                            ".harness/specs/web-artifacts.json": '{"keep": {"orphan": "历史产物，保留作对照"}}\n'})),
        ("STL007b", "保留了但目录已不存在：清单在说谎",
         "STL007" in codes({"app/core/routers/routers.go": MOUNT, "web/admin/index.html": "x",
                            ".harness/specs/web-artifacts.json": '{"keep": {"gone": "旧的"}}\n'})),

        ("MENU001", "sys_menu 指向的键产物里没有",
         "MENU001" in codes({"thooh-go.sql": DUMP % "ghost/index",
                             "web/admin/static/js/app.js": JS})),
        ("MENU001n", "正对照：component 在产物键里",
         "MENU001" in codes({"thooh-go.sql": DUMP % "real/index",
                             "web/admin/static/js/app.js": JS})),

        ("PLT002", "复核命令的期望值与实跑不符",
         "PLT002" in codes({".harness/specs/universal-platform.md":
                            "```bash\ngrep -c a f.txt  # 9   A1\n```\n", "f.txt": "a\na\n"})),
        ("PLT002n", "正对照：期望值与实跑一致",
         "PLT002" in codes({".harness/specs/universal-platform.md":
                            "```bash\ngrep -c a f.txt  # 2   A1\n```\n", "f.txt": "a\na\n"})),
        ("PLT002b", "复核命令越过白名单",
         "PLT002" in codes({".harness/specs/universal-platform.md":
                            "```bash\ngrep -c a f.txt | sh  # 2   A1\n```\n", "f.txt": "a\na\n"})),
        ]
