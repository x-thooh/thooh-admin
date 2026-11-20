"""platform: 后端契约的三条线——分层、错误、事务。

  LAY001  `model.go` / `model/` 下的文件 import 了 gin：框架对象渗进持久化层
  LAY002  一个模块 import 了另一个含 `api.go` / `service.go` 的模块包：两个模块被焊死
  ERR001  `err.Error()` 被直接塞进响应（裸错误透传）：客户端看到的报错不可判类型
  TXN001  `model.go` / `service.go` 用 `defer` + `recover()` 兜底补偿：事务欠账的代理形态

严重度为什么不全用 ERROR（D-26 的代价栏已写明，这里是它的落地）：

  LAY001 / ERR001 / TXN001 在落地当天就有存量（model 层 4 个文件 import gin；裸 `err.Error()`
  223 处；`SaveUser` 的 defer 补偿）。把它们判成 ERROR 会让 `make check` 从第一天起就是红的，
  而 `baseline.txt` 首版必须是空的——「把当天的错误整表灌进来不是记账，是开张即免罪」。
  所以存量走 WARN：看得见、不阻断、`make check-strict` 后可升 ERROR。
  LAY002 现在零命中，从第一天就是 ERROR——新欠当场就拦。

判据边界（判不了的不硬判）：
  * LAY001 只看「持久化层」这两个形状（`model.go` 与 `*/model/*.go`），不猜 `api.go` 里
    那些本来就该持有 `gin.Context` 的文件。
  * ERR001 只认 `api` 这一层（`api.go` 与 `*/api/*.go`），不判 `service`/`model` 内部
    写日志时的 `err.Error()`——那里是排障用的，不是给客户端的。
  * TXN001 判的是「用 recover 兜底」这个形态，不是「该不该开事务」。一次写了几张表、
    要不要原子，静态分析判不了，那条留在能力矩阵 A4 里等 application 层落地。
"""

import re
from pathlib import Path

from scopes.common import add, go_files, go_imports, go_src, rel_to

NAME = "platform"

PLAN = ("后端三条契约线：持久化层不许 import gin（LAY001）、模块之间不许 import 对方的 "
        "api/service（LAY002）、api 层不许把 err.Error() 直接透传（ERR001）、"
        "model/service 不许靠 defer+recover 兜底（TXN001）")

REFLECT = ("LAY001", "LAY002", "ERR001", "TXN001", "PLT001")

GIN = "gin-gonic/gin"
MODULES_MARK = "/modules/"
ERR_PASSTHROUGH = re.compile(r"err\w*\.Error\(\)")
RECOVER = re.compile(r"\brecover\(\)")
DEFER = re.compile(r"\bdefer\s+func\s*\(")


def is_persistence(rel):
    """持久化层的两种形状：`model.go` 与 `*/model/*.go`。"""
    parts = Path(rel).parts
    return Path(rel).name == "model.go" or "model" in parts


def is_api_layer(rel):
    """api 层的两种形状：`api.go` 与 `*/api/*.go`。"""
    parts = Path(rel).parts
    return Path(rel).name == "api.go" or "api" in parts


def module_of(rel):
    """`modules/sys/user/model.go` → `sys/user`；不在 modules 下返回 None。"""
    parts = Path(rel).parts
    if "modules" not in parts:
        return None
    i = parts.index("modules")
    return "/".join(parts[i + 1 : -1]) or None


def package_dirs(root, files):
    """哪些模块目录里含 api.go / service.go——LAY002 用来判断「这个包是不是模块本体」。

    键与 `module_of()` 同构（`sys/user` 而不是 `modules/sys/user`），
    因为 import 路径侧也是按 `/modules/` 切完直接比的：两边不一致时这条断言永远不会命中。
    """
    dirs = set()
    for p in files:
        if p.name in ("api.go", "service.go"):
            dirs.add(module_of(rel_to(root, p)))
    return {d for d in dirs if d}


WAITING = (
    ("A3 按钮级权限", "判据依赖 sys_menu.perms 与校验中间件，两者都不存在：先落能力，再落断言"),
    ("A6 外键先决行", "判不了：Go 侧写入多数走 gorm Create，表名不出现在语句里，"
                      "正则分不清「读这张表」与「写这张表」。缺陷本身进看板，不在这里假装能判"),
    ("A7 审计覆盖", "缺少「哪些写接口必须落审计」的登记表；登记表不定，判据就是猜"),
    ("A8 通用导入导出", "使用者 2026-11-20 裁决不承诺：只在出现第二个真实导入需求时再开"),
    ("A11 统一分页", "统一分页结构尚不存在，判据的前提物缺失；结构落地当天同步上线断言"),
    ("B1 前端版本戳", "web/ 产物侧还没有版本戳文件，判据的前提物缺失"),
    ("A10 注解↔真实路由一致", "全仓 0 条 @Router 注解（STL003 的样本守卫也依赖这一点）："
                              "没有注解就没有可比对的另一侧，先有注解才谈得上一致"),
    ("C1 容器编排", "compose 三件能否起得来要真起一遍才知道，静态分析判不了；"
                    "`make up` 是手工步骤，不在门禁里。判不了就说判不了，不当作通过"),
)


def run(ctx, findings):
    root = Path(ctx["root"])
    na = ctx.setdefault("not_applicable", [])
    for label, why in WAITING:
        na.append(f"{label}：{why}")
    leak = root / ".go"
    if leak.is_dir():
        add(findings, "WARN", NAME, ".go", 1, "PLT001",
            "仓库根出现 .go/：GOPATH 漏进仓库了。.gitignore 的 `.*` 挡住了入库，"
            "但一次 `git add -A` 就会把上万个模块缓存对象写进 .git")
    src = go_src(root, ctx.get("quality") or {})
    files = go_files(src, include_tests=False)
    if not files:
        for code in REFLECT:
            add(findings, "ERROR", NAME, rel_to(root, src), 1, code,
                "一个 .go 文件都没扫到——路径写错与全绿长得一样（断言坑 #11）")
        return

    heavy = package_dirs(root, files)
    for p in files:
        rel = rel_to(root, p)
        imports = go_imports(p)
        own = module_of(rel)

        if is_persistence(rel) and any(GIN in i for i in imports):
            add(findings, "WARN", NAME, rel, 1, "LAY001",
                "持久化层 import 了 gin：`gin.Context` 只许出现在 api 层，进 model 就是把分层作废")

        if own:
            for imp in imports:
                if MODULES_MARK not in imp:
                    continue
                target = imp.split(MODULES_MARK, 1)[1]
                if target == own or target not in heavy:
                    continue
                add(findings, "ERROR", NAME, rel, 1, "LAY002",
                    f"模块 `{own}` import 了 `{target}`，而后者含 api.go/service.go："
                    "跨模块只能引共享模型包、common/、pkg/，不许引另一个模块的本体")

        try:
            body = p.read_text(encoding="utf-8")
        except OSError:
            continue

        if is_api_layer(rel):
            hits = len(ERR_PASSTHROUGH.findall(body))
            if hits:
                add(findings, "WARN", NAME, rel, 1, "ERR001",
                    f"api 层 {hits} 处把 err.Error() 直接塞进返回：客户端拿到的是裸错误串，"
                    "判不了类型也稳不住文案")

        if (Path(rel).name in ("model.go", "service.go") or is_persistence(rel)) \
                and RECOVER.search(body) and DEFER.search(body):
            add(findings, "WARN", NAME, rel, 1, "TXN001",
                "用 defer+recover 兜底补偿写废的数据：这是事务缺口的症状，"
                "原子性该由 service 层的事务给，不该由回删补")
