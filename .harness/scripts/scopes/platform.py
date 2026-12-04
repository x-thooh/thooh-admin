"""platform: 后端契约的三条线——分层、错误、事务。

  LAY001  `model.go` / `model/` 下的文件 import 了 gin：框架对象渗进持久化层
  LAY002  一个模块 import 了另一个含 `api.go` / `service.go` 的模块包：两个模块被焊死
  ERR001  `err.Error()` 被直接塞进响应（裸错误透传）：客户端看到的报错不可判类型。写日志不算
  TXN001  `model.go` / `service.go` 用 `defer` + `recover()` 兜底补偿：事务欠账的代理形态

严重度：LAY002 判 ERROR（8 条存量已盖章进 `accepted.json`）。LAY001/TXN001/ERR001 三条 2026-12-04
全部清到 0 并升 ERROR（ERR001 收口成 `R.FailErr`/`R.FailParam`/`R.FailResult`；LAY001 把 gin 换成值参数；
TXN001 把 defer+recover 回删补偿换成 gorm 事务）。清干净还留在 WARN 档，等于给下一次留绿灯。

判据边界：LAY001 只看 `model.go` 与 `*/model/*.go`；ERR001 只认 `api.go` 与 `*/api/*.go`；TXN001 判「用
recover 兜底」这个形态，不是「该不该开事务」（后者静态判不了，留在矩阵 A4）。
"""

import json
import re
import subprocess
from pathlib import Path

from scopes.common import add, go_files, go_imports, go_src, rel_to

NAME = "platform"

PLAN = ("后端契约线：持久化层不许 import gin（LAY001）、模块之间不许 import 对方的 "
        "api/service（LAY002）、api 层不许把 err.Error() 直接透传（ERR001）、"
        "model/service 不许靠 defer+recover 兜底（TXN001）、仓库根不许漏进 .go/（PLT001）；"
        "产物引用：r.Static 挂载点必须存在（STL006）、web/ 下未被挂载的目录要么删要么登记保留（STL007）、"
        "sys_menu 指向的前端模块键必须在产物里存在（MENU001）")

REFLECT = ("LAY001", "LAY002", "ERR001", "TXN001", "PLT001", "PLT002",
           "STL006", "STL007", "MENU001")

GO_CODES = ("LAY001", "LAY002", "ERR001", "TXN001", "PLT001")

GIN = "gin-gonic/gin"
MODULES_MARK = "/modules/"
ERR_PASSTHROUGH = re.compile(r"err\w*\.Error\(\)")
LOG_SINKS = ("log.", "lolog.", "monitor.LoginInfoAdd", "fmt.Print", "fmt.Errorf", "logger.")  # 保留排查线索，不算透传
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


# —— 产物引用（STL006 / STL007 / MENU001）——
# 这三个 code 沿用它出生时的前缀：能力矩阵与对照表按 id 引用它们，改名等于让两处引用失焦。

STATIC_MOUNT_RE = re.compile(r'\.Static\(\s*"([^"]+)"\s*,\s*".?/?([^"]*)"')
MOUNT_FILE = "app/core/routers/routers.go"
MENU_INSERT = re.compile(r"INSERT INTO `sys_menu` VALUES \((.*?)\);", re.S)
MENU_TOKEN = re.compile(r"(b'[01]'|'[^']*'|NULL|-?\d+)")
MENU_KEY = re.compile(r'"\./([A-Za-z0-9_/\-]+/index)"')
MENU_SKIP = frozenset({"", "Layout", "ParentView", "InnerLink"})
DUMP_REL = "thooh-go.sql"
WEB_REL = "web"
KEEP_REL = ".harness/specs/web-artifacts.json"


def dump_text(root):
    path = Path(root) / DUMP_REL
    if not path.is_file():
        return None
    return path.read_text(encoding="utf-8", errors="replace")


def check_mount_targets(root, findings):
    """`r.Static()` 的挂载目标必须存在——目标不存在时那条路由是死的。"""
    mount_file = Path(root) / MOUNT_FILE
    if not mount_file.is_file():
        return
    for m in STATIC_MOUNT_RE.finditer(mount_file.read_text(encoding="utf-8", errors="replace")):
        target = (m.group(2) or "").strip().lstrip("./")
        if not target:
            continue
        if (Path(root) / target).exists():
            continue
        add(findings, "WARN", NAME, MOUNT_FILE, 1, "STL006",
            f"`r.Static(\"{m.group(1)}\")` 挂载的 `{target}` 在磁盘上不存在：这条路由是死的")


def keep_registry(root, na):
    """`web/` 下被有意保留的目录，逐条带理由。

    为什么要有它：STL007 的判据是「没被挂载覆盖」，但「有意保留」也是合法状态
    （生成器模板、历史产物对照）。没有登记表时，正确的决定也无处表达，
    那条 WARN 就既红不了也消不掉——沉默与噪声都让人不再看它。
    """
    path = Path(root) / KEEP_REL
    if not path.is_file():
        return {}
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        na.append(f"STL007({KEEP_REL} 读不动，保留清单不参与判定)")
        return {}
    keep = data.get("keep") if isinstance(data, dict) else None
    return keep if isinstance(keep, dict) else {}


def check_web_dirs(root, findings, na):
    """`web/` 下的目录必须被某条 `r.Static()` 覆盖，或在保留清单里。"""
    mount_file = Path(root) / MOUNT_FILE
    if not mount_file.is_file():
        return
    mounted = {m.group(2).lstrip("./") for m in STATIC_MOUNT_RE.finditer(
        mount_file.read_text(encoding="utf-8", errors="replace"))}
    web = Path(root) / WEB_REL
    if not web.is_dir():
        return
    keep = keep_registry(root, na)
    for child in sorted(p for p in web.iterdir() if p.is_dir()):
        rel = f"{WEB_REL}/{child.name}"
        if any(m == rel or m.startswith(rel + "/") for m in mounted):
            continue
        if child.name in keep:
            continue
        add(findings, "WARN", NAME, rel, 1, "STL007",
            f"web/ 下这个目录没有任何 r.Static() 挂载覆盖：删掉，或在 {KEEP_REL} 里逐条写理由保留")
    for name in sorted(keep):
        if not (web / name).is_dir():
            add(findings, "WARN", NAME, KEEP_REL, 1, "STL007",
                f"保留了 `{name}` 但 web/{name} 已不存在：删掉这条登记，别让清单说谎")


def check_menu(root, findings, na):
    """sys_menu.component 里的懒加载键必须在 web/admin 产物里真的存在。

    为什么用正则从压缩 js 里抽键：产物没有 sourcemap（T-42 已核实全仓 0 个 `.map`），
    唯一的证据就是产物自己出现了这个键。抽不到键时登记 not_applicable，不当作通过。
    """
    text = dump_text(root)
    if text is None:
        na.append("MENU001(没有 dump，判不了 sys_menu 的 component)")
        return
    comps = []
    for body in MENU_INSERT.findall(text):
        tokens = MENU_TOKEN.findall(body)
        if len(tokens) > 3:
            comps.append(tokens[3].strip("'"))
    need = {c.lstrip("./") for c in comps if c not in MENU_SKIP}
    keys = set()
    for js in (Path(root) / "web" / "admin" / "static" / "js").rglob("*.js"):
        keys |= set(MENU_KEY.findall(js.read_text(encoding="utf-8", errors="replace")))
    if not need or not keys:
        na.append(f"MENU001(component {len(need)} 条、产物键 {len(keys)} 个：样本缺一头，判不了)")
        return
    for comp in sorted(need - keys):
        add(findings, "ERROR", NAME, DUMP_REL, 1, "MENU001",
            f"sys_menu 指向 `{comp}`，但 web/admin 产物里没有这个键：点开就是 Cannot find module")

WAITING = (
    ("A3 按钮级权限", "判据依赖 sys_menu.perms 与校验中间件，两者都不存在：先落能力，再落断言"),
    ("A6 外键先决行", "判不了：Go 侧写入多数走 gorm Create，表名不出现在语句里，"
                      "正则分不清「读这张表」与「写这张表」。缺陷本身进看板，不在这里假装能判"),
    ("A7 审计覆盖", "缺少「哪些写接口必须落审计」的登记表；登记表不定，判据就是猜"),
    ("A8 通用导入导出", "使用者 2026-11-20 裁决不承诺：只在出现第二个真实导入需求时再开"),
    ("B1 前端版本戳", "web/ 产物侧还没有版本戳文件，判据的前提物缺失"),
    ("A10 注解↔真实路由一致", "注解只有 10 条、集中在 2 个文件，而模块有 20 个 router.go、106 处注册："
                              "缺的是「哪些 handler 必须有注解」的口径，以及「注解里写的 path 与真实注册是否一致」"
                              "的比对实现——两件都还没有判据"),
    ("C1 容器编排", "compose 三件能否起得来要真起一遍才知道，静态分析判不了；"
                    "`make up` 是手工步骤，不在门禁里。判不了就说判不了，不当作通过"),
)



MATRIX_REL = ".harness/specs/universal-platform.md"
NUM_LINE = re.compile(r"^(find|grep)\b.*#\s*(\d+)\s")
PIPE_HEADS = frozenset({"find", "grep", "wc", "sort", "head", "cut", "uniq"})


def cmd_is_safe(cmd):
    """只放行白名单起头的管道段，禁 `;`/`&&`/`$(`：跑的是文档里的命令，范围必须比 shell 小。"""
    bare = re.sub(r"'[^']*'|\"[^\"]*\"", "", cmd)  # 引号内的竖线是 grep 交替式，不是管道
    if re.search(r";|&&|\$\(", bare):
        return False
    return all(h in PIPE_HEADS for h in re.findall(r"(?:^|\|)\s*([A-Za-z]+)", bare))


def check_matrix_numbers(root, findings):
    """矩阵「复核命令」块的期望值必须与实跑一致——「现状」栏全是这些数字，靠人手跑必然漂。"""
    path = root / MATRIX_REL
    if not path.is_file():
        return
    for lineno, raw in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        m = NUM_LINE.match(raw.strip())
        if not m:
            continue
        cmd = raw.split("#", 1)[0].strip()
        if not cmd_is_safe(cmd):
            add(findings, "ERROR", NAME, MATRIX_REL, lineno, "PLT002",
                "复核命令越过白名单（只许 find/grep 起头，禁 `;` `&&` `$(`）")
            continue
        # WHY 用 shell：复核命令自带管道；边界由 cmd_is_safe 的白名单与禁令牌给，cwd 钉仓库根。
        # nosemgrep: python.lang.security.audit.subprocess-shell-true.subprocess-shell-true
        proc = subprocess.run(cmd, shell=True, cwd=str(root), capture_output=True, text=True)
        words = (proc.stdout or "").split()
        got = words[-1] if words else ""
        if got != m.group(2):
            add(findings, "ERROR", NAME, MATRIX_REL, lineno, "PLT002",
                f"复核命令期望 {m.group(2)}，实跑 {got or '空'}：数字漂了")


def run(ctx, findings):
    root = Path(ctx["root"])
    na = ctx.setdefault("not_applicable", [])
    for label, why in WAITING:
        na.append(f"{label}：{why}")
    check_mount_targets(root, findings)
    check_web_dirs(root, findings, na)
    check_menu(root, findings, na)
    check_matrix_numbers(root, findings)
    leak = root / ".go"
    if leak.is_dir():
        add(findings, "WARN", NAME, ".go", 1, "PLT001",
            "仓库根出现 .go/：GOPATH 漏进仓库了。.gitignore 的 `.*` 挡住了入库，"
            "但一次 `git add -A` 就会把上万个模块缓存对象写进 .git")
    src = go_src(root, ctx.get("quality") or {})
    files = go_files(src, include_tests=False)
    if not files:
        # 只报依赖 .go 的那几个码：产物检查（STL006/STL007/MENU001）不看 Go 文件，
        # 拿它们一起报警会让「仓库里没有 .go」把产物结论污染成 ERROR
        for code in GO_CODES:
            add(findings, "ERROR", NAME, rel_to(root, src), 1, code,
                "一个 .go 文件都没扫到——路径写错与全绿长得一样（断言坑 #11）")
        return

    heavy = package_dirs(root, files)
    for p in files:
        rel = rel_to(root, p)
        imports = go_imports(p)
        own = module_of(rel)

        if is_persistence(rel) and any(GIN in i for i in imports):
            add(findings, "ERROR", NAME, rel, 1, "LAY001",
                "持久化层 import 了 gin：`gin.Context` 只许出现在 api 层，进 model 就是把分层作废"
                "（把要用的值摘成参数传进来：ip、User-Agent、userId、method、path）")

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
            leaks = [ln for ln in body.splitlines()
                     if ERR_PASSTHROUGH.search(ln) and not any(k in ln for k in LOG_SINKS)]
            if leaks:
                add(findings, "ERROR", NAME, rel, len(leaks), "ERR001",
                    f"api 层 {len(leaks)} 处把 err.Error() 直接塞进返回：客户端拿到的是裸错误串，"
                    "判不了类型也稳不住文案——收口到 R.FailErr/FailParam/FailResult，原始错误只进日志")

        if (Path(rel).name in ("model.go", "service.go") or is_persistence(rel)) \
                and RECOVER.search(body) and DEFER.search(body):
            add(findings, "ERROR", NAME, rel, 1, "TXN001",
                "用 defer+recover 兜底补偿写废的数据：这是事务缺口的症状，"
                "原子性该由事务给，不该由回删补（回删本身也会失败，且窗口里别人读得到半成品）")
