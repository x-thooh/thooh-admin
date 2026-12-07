"""modules: 功能模块与路由注册表的双向对账。

本仓库的模块**不是靠约定被发现**的：`app/admin/router.go` 里的 import 与 `xxx.Init(e)`
是手写的，加一个模块要改两处。改漏一处的症状各不相同，所以四条断言分开判：

  MOD001  磁盘上有模块（router.go 导出 Init）但注册表没挂它——路由静默缺失，编译照过
  MOD002  注册表 import 了模块根下不存在的路径——死引用，`go build` 会失败但报错很绕
  MOD003  注册表 import 了模块，但既没有 `alias.Init(` 调用、也没有 `plugin.go` 里的
          `plugin.Register(` ——只 import 不挂路由，这一条 MOD001 抓不到
          （import 在，模块也在，缺的只是「挂」这个动作）。T-58 把「挂」从手写调用
          搬到了模块自己的 init 里，所以判据要同时认两种形态
  MOD004  模块形状不完整：有 api.go 却没有 router.go，或 router.go 里没有导出的
          `func Init(`——本仓库约定一个功能模块 = api.go + model.go + router.go
  MOD005  扫描样本为 0（模块根改名、注册表文件丢失）——扫不到东西和全绿长得一样（断言坑 #11）

匹配 `alias.Init(` 前一律先剥注释再抹字面量：注册表里有 `//file.InitFile(e)` 这种
注释掉的历史挂载，直接正则会在注释上命中，把「已下线」读成「已注册」。
"""

import re
from pathlib import Path

from .common import add, blank_strings, code_lines, go_package, quality_get

NAME = "modules"
PLAN = "业务模块清单与 `app/admin/router.go` 的注册表双向对账：多一个没注册的模块、" \
    "少一个还在注册的文件都算缺陷；模块骨架（api.go/model.go/router.go）齐不齐也在这里判"
REFLECT = ("MOD001", "MOD002", "MOD003", "MOD004", "MOD005", "MOD006", "PAGE001", "GTE001")
IMPORT_RE = re.compile(r'^(?:(?P<alias>[\w.]+|\.)\s+)?"(?P<path>[^"]+)"$')
INIT_RE = re.compile(r"\b(?P<alias>[A-Za-z_]\w*)\.Init\w*\(")
SHAPE_FILES = ("api.go", "model.go", "router.go")
FUNC_INIT_RE = re.compile(r"^func\s+Init\s*\(", re.M)


def module_prefix(root):
    """go.mod 的 module 名，本仓库是 `vben`。"""
    try:
        for line in (Path(root) / "go.mod").read_text(encoding="utf-8").splitlines():
            if line.strip().startswith("module "):
                return line.split()[1].strip()
    except (OSError, IndexError):
        return ""
    return ""


def find_modules(root, roots):
    """模块根下所有**含 .go 文件**的目录（父目录只当分组，不算模块）。"""
    out = []
    for rel_root in roots:
        base = Path(root) / rel_root
        if not base.is_dir():
            continue
        for path in sorted(base.rglob("*.go")):
            if not path.is_file():
                continue
            d = path.parent
            if d not in out:
                out.append(d)
    return out


def registry_imports(path):
    """注册表里的 [(alias, import_path, line)]；alias 为空表示包名即路径末段。"""
    out = []
    code = "\n".join(seg for _lineno, seg in code_lines(path))
    lines = [ln.strip() for ln in code.splitlines()]
    in_block = False
    for idx, line in enumerate(lines, 1):
        if in_block:
            if line.startswith(")"):
                in_block = False
                continue
        elif line.startswith("import ("):
            in_block = True
            continue
        elif line.startswith("import "):
            line = line[len("import "):]
        else:
            continue
        m = IMPORT_RE.match(line)
        if m:
            alias = m.group("alias") or ""
            if alias == ".":
                alias = "."
            out.append((alias, m.group("path"), idx))
    return out


def init_aliases(path):
    """注册表里真实出现的 `<alias>.Init...(` 调用的 alias 集合（注释与字面量已剔除）。"""
    aliases = set()
    for lineno, seg in code_lines(path):
        for m in INIT_RE.finditer(blank_strings(seg)):
            aliases.add(m.group("alias"))
    return aliases


GATE_RE = re.compile(r"\br\.Use\(\s*jwt\.Gate\(\)\s*\)")
ROUTERS_RE = re.compile(r"\b(?:html|admin)\.Routers\(")


def check_gate(root, gate_rel, findings):
    """GTE001：全局鉴权门 `r.Use(jwt.Gate())` 必须存在，且在 html/admin.Routers 之前（按行序）。

    删掉或挪到注册之后，go build 都不报错，整套路由静默免鉴权。注释里的不算。
    """
    path = root / gate_rel
    if not path.is_file():
        add(findings, "ERROR", NAME, gate_rel, 1, "GTE001", f"{gate_rel} 不存在——全局鉴权门无从判定")
        return
    gate = [n for n, seg in code_lines(path) if GATE_RE.search(seg)]
    routes = [n for n, seg in code_lines(path) if ROUTERS_RE.search(seg)]
    if not gate:
        add(findings, "ERROR", NAME, gate_rel, 1, "GTE001",
            "没有 `r.Use(jwt.Gate())`——全局鉴权门缺失，路由静默免鉴权")
    elif routes and gate[0] > min(routes):
        add(findings, "ERROR", NAME, gate_rel, gate[0], "GTE001",
            "`r.Use(jwt.Gate())` 在 html/admin.Routers 之后——gin 的 Use 只对其后注册的路由生效")



CODEGEN_BLOCKS = (
    ("// codegen:imports begin", "// codegen:imports end", "import"),
    ("// codegen:modules begin", "// codegen:modules end", "Init 调用"),
)


def check_codegen_blocks(registry, registry_rel, findings):
    """`make module-new` 往两段 codegen 块里写注册；块没了，生成器就无处可写。

    为什么这条要常驻：A9 的「加一个模块 = 一处声明」全靠这两段块。生成器自己会拒绝写入
    缺失的块，但那只在有人跑 `make module-new` 时才报——块被误删后，仓库可以静默退回
    「手改两处」的状态，而没有任何东西会响。
    """
    text = registry.read_text(encoding="utf-8", errors="replace")
    for begin, end, what in CODEGEN_BLOCKS:
        if begin in text and end in text:
            continue
        add(findings, "ERROR", NAME, registry_rel, 1, "MOD006",
            f"缺 codegen 标记块（`{begin}` … `{end}`）：`make module-new` 无处写 {what} 注册，"
            "「一处声明」静默退回手改两处")



PAGE_NUM = re.compile(r'DefaultQuery\(\s*"pageNum"')
PAGINATE = "r.Paginate("


def check_pagination(root, findings):
    """列表 handler 解析了 pageNum，就必须走 `r.Paginate`。

    WHY: `common/r/page.go` 已经给出唯一的列表形状（`PaginationQuery` / `PageData[T]` / `Paginate`），
    `modules/` 下 16 个目录 16/16 都在用它（集合完全相等）。另起一套解析再自己拼响应，就把
    「统一分页」退回 N 种形状，codegen 也只能生成 N 个例外。`app/admin/api` 那套
    `SearchTableDataParam` 是历史包袱，不在本断言范围——它要统一是另一件事。
    """
    base = root / "modules"
    if not base.is_dir():
        return
    for api in sorted(base.rglob("api.go")):
        try:
            body = api.read_text(encoding="utf-8", errors="replace")
        except OSError:
            continue
        if PAGE_NUM.search(body) and PAGINATE not in body:
            add(findings, "ERROR", NAME, api.relative_to(root).as_posix(), 1, "PAGE001",
                "解析了 pageNum 却没用 r.Paginate：列表形状另起一套，统一分页与 codegen 都跟着失效")


def run(ctx, findings):
    root = Path(ctx["root"])
    quality = ctx.get("quality") or {}
    gate_rel = quality_get(quality, "gate_file", "app/core/routers/routers.go")
    if gate_rel:
        check_gate(root, str(gate_rel), findings)
    roots = [str(r) for r in quality_get(quality, "module_roots", ["modules"]) or []]
    registry_rel = quality_get(quality, "registry_file", "app/admin/router.go")
    registry = root / str(registry_rel)

    if not registry.is_file():
        add(findings, "ERROR", NAME, str(registry_rel), 1, "MOD005",
            f"路由注册表 {registry_rel} 不存在——所有对账都失去了事实源")
        return

    check_codegen_blocks(registry, str(registry_rel), findings)
    check_pagination(root, findings)

    prefix = module_prefix(root)
    present = find_modules(root, roots)
    if not present:
        add(findings, "ERROR", NAME, roots[0] if roots else ".", 1, "MOD005",
            f"模块根 {roots} 下没扫到任何含 .go 的目录——先确认目录改名还是 glob 失效")
        return

    imports = registry_imports(registry)
    # 注册表里指向模块根目录的 import：路径 -> (alias, 行号)
    registered = {}
    for alias, imp_path, line in imports:
        if prefix and imp_path.startswith(prefix + "/"):
            sub = imp_path[len(prefix) + 1:]
            if any(sub == r or sub.startswith(r + "/") for r in roots):
                registered[imp_path] = (alias, line)

    # 死引用：注册表 import 了模块根下不存在的路径
    for imp_path, (alias, line) in sorted(registered.items()):
        if not (root / imp_path[len(prefix) + 1:]).is_dir():
            add(findings, "ERROR", NAME, str(registry_rel), line, "MOD002",
                f"import {imp_path} 指向的目录不存在——死引用")

    aliases = init_aliases(registry)
    seen_dirs = set()
    for d in present:
        rel = d.relative_to(root).as_posix()
        seen_dirs.add(rel)
        files = {p.name for p in d.iterdir() if p.is_file()}
        router = d / "router.go"
        if "api.go" in files and "router.go" not in files:
            add(findings, "ERROR", NAME, f"{rel}/api.go", 1, "MOD004",
                f"{rel} 有 api.go 但没有 router.go——本仓库一个功能模块 = "
                + " + ".join(SHAPE_FILES) + "，缺一个就挂不上路由")
            continue
        if not router.is_file():
            continue  # 纯 model/service 包（如 modules/sys/actor）不是模块，不判形状
        if go_package(router) == "":
            add(findings, "ERROR", NAME, f"{rel}/router.go", 1, "MOD004",
                "router.go 解析不出 package 子句")
            continue
        if not FUNC_INIT_RE.search(router.read_text(encoding="utf-8")):
            add(findings, "ERROR", NAME, f"{rel}/router.go", 1, "MOD004",
                "router.go 里没有导出的 `func Init(`——注册表靠这个名字挂载")

        imp_path = f"{prefix}/{rel}"
        entry = registered.get(imp_path)
        if entry is None:
            add(findings, "ERROR", NAME, str(registry_rel), 1, "MOD001",
                f"{rel} 导出 Init 但 {registry_rel} 没 import 它——路由静默缺失")
            continue
        alias, line = entry
        use = alias if alias else imp_path.rsplit("/", 1)[-1]
        if use not in aliases:
            # 注册表模式（T-58）：模块在自己的 plugin.go 里 init() 登记，注册表只需引用它。
            # 这时「只 import 不调 Init」是正确形态，判据换成「那个目录里有没有 plugin.go
            # 且它调了 plugin.Register」——否则两条路(手写/注册表)里总有一条会被误报。
            rel = imp_path[len(prefix) + 1:] if imp_path.startswith(prefix) else imp_path
            pgo = Path(root) / rel / "plugin.go"
            registered_by_plugin = pgo.is_file() and "plugin.Register(" in pgo.read_text(encoding="utf-8")
            if registered_by_plugin:
                continue
            add(findings, "ERROR", NAME, str(registry_rel), line, "MOD003",
                f"import 了 {imp_path}（别名 {use}）但没有 {use}.Init(...) 调用，"
                "也没有 plugin.go 登记——只 import 不挂路由，编译器不会报")

    # 注册表引用了模块根下的目录，但那个目录不在扫描结果里（例如只剩 .md）
    for imp_path, (alias, line) in sorted(registered.items()):
        rel = imp_path[len(prefix) + 1:]
        if rel not in seen_dirs and (root / rel).is_dir():
            add(findings, "ERROR", NAME, str(registry_rel), line, "MOD004",
                f"{rel} 被注册但没有 .go 文件——空的模块目录")
