"""四段落点的登记表与对账。

每个 scope 必须自己说清两件事：`PLAN`（这个域在动手前管什么）、`REFLECT`（它在复盘时能报哪些
code）。本域把这张表与源码逐条对账——**漏登记、多登记、空登记都报**，因为「规则写了但工具从没
跑过」是本仓库真踩过的坑（见 .harness/memory/lessons.md L-2）。

为什么集中在这一个文件里读，而不是让每个 scope 自带两个函数：额度（BUDGET001）只减不增，
多数 scope 已贴着线；集中登记不动额度，而且「登记了却没实现」这种半真半假的账，
比空函数更容易被逐条对账抓出来。

可测性：`reconcile()` 与 `check_registration()` 都接受注入的模块清单与目录，`run()` 只负责
从真实仓库取它们。反向样本要造的是一棵假的 scopes/ 树，不是假的 registry import。
"""

import inspect
import re
from pathlib import Path

import gitenv

from scopes.common import add, rel_to

NAME = "hooks"

PLAN = "动手前每个域说清自己管什么（PLAN）、复盘时能报哪些 code（REFLECT）；这张表与 scopes/ 源码逐条对账"
REFLECT = ("HOOK001", "HOOK002", "HOOK003", "HOOK004", "HOOK005", "HOOK006", "HOOK007", "HOOK008")

CODE_RE = re.compile(r"\b([A-Z]{3,6}[0-9]{3})\b")
# 不是 scope，但里面的 code 字面量同样算「有人宣称会报这条」
SHARED_FILES = ("common.py",)
# 对账时按模块名（p.stem）比；按 "common.py" 比会漏排除，把共享 helper 当成没注册的域
NOT_SCOPES = {"__init__", *(name[:-3] for name in SHARED_FILES if name.endswith(".py"))}


def scopes_dir(root=None):
    """优先用被检仓库自己的 scopes/，退回到本文件所在目录。

    绝对路径：verify 可以从任何 cwd 调用，相对路径会扫到错的目录。
    """
    if root is not None:
        cand = Path(root) / ".harness" / "scripts" / "scopes"
        if cand.is_dir():
            return cand
    return Path(__file__).resolve().parent


def source_codes(path):
    """文件里出现过的 code 字面量。整行 `#` 注释剥掉，其余原样——
    注释里点名的 code 如果没人认领，那本来就是一条该报的裂缝。
    """
    codes = set()
    try:
        lines = Path(path).read_text(encoding="utf-8").splitlines()
    except OSError:
        return codes
    for line in lines:
        if line.strip().startswith("#"):
            continue
        codes.update(CODE_RE.findall(line))
    return codes


def module_source(mod):
    return Path(getattr(mod, "SOURCE", None) or inspect.getfile(mod))


def registry_of():
    """延迟 import：registry.py 会 import 本模块，模块级 import 会绕成环。"""
    import registry

    return registry.SCOPES, registry


def reconcile(root, sd, mods, registry_rel, findings):
    """registry.py 的清单 ↔ scopes/ 目录的模块，双向比对。

    多一个（目录里有但没注册）= 这个域永远不会被跑到；少一个（注册了但文件没了）= 调度直接崩。
    """
    files = {p.stem for p in Path(sd).glob("*.py") if p.stem not in NOT_SCOPES}
    if not mods:
        add(findings, "ERROR", NAME, registry_rel, 1, "HOOK001", "registry.SCOPES 是空的：一个域都没跑")
        return
    registered = {mod.NAME for mod in mods}
    for missing in sorted(files - registered):
        add(
            findings,
            "ERROR",
            NAME,
            rel_to(root, Path(sd) / f"{missing}.py"),
            1,
            "HOOK001",
            f"scope {missing} 在 scopes/ 里但没进 registry.SCOPES：这条断言从没被执行过",
        )
    for ghost in sorted(registered - files):
        add(
            findings,
            "ERROR",
            NAME,
            registry_rel,
            1,
            "HOOK001",
            f"registry 里有 {ghost}，但 scopes/{ghost}.py 不存在：调度会 import 失败",
        )


def check_registration(mods, root, sd, findings):
    """PLAN/REFLECT 非空 → 登记的 code 真在源码里 → 源码里的 code 都登记了 → 没有孤儿。"""
    all_registered = set()
    for mod in mods:
        all_registered |= set(getattr(mod, "REFLECT", None) or ())

    shared_codes = set()
    for name in SHARED_FILES:
        shared_codes |= source_codes(Path(sd) / name)

    for mod in mods:
        rel = rel_to(root, module_source(mod))
        plan = getattr(mod, "PLAN", None)
        reflect = getattr(mod, "REFLECT", None)
        if not (isinstance(plan, str) and plan.strip()):
            add(findings, "ERROR", NAME, rel, 1, "HOOK002", f"{mod.NAME}: PLAN 缺失或为空——这个域管什么没说清")
        if not (isinstance(reflect, tuple) and reflect):
            add(findings, "ERROR", NAME, rel, 1, "HOOK002", f"{mod.NAME}: REFLECT 缺失或为空——它能报哪些 code 没说清")
            continue
        own = source_codes(module_source(mod))
        for code in reflect:
            if code not in own and code not in shared_codes:
                add(
                    findings,
                    "ERROR",
                    NAME,
                    rel,
                    1,
                    "HOOK003",
                    f"{mod.NAME} 登记了 {code}，但源码里没有它：登记了不会报的账等于假账",
                )
        for code in sorted(own - set(reflect)):
            # 跨域引用（secret 提到 baseline 的 BASE012）不是本域的输出，不算漏登记
            if code in all_registered or code in shared_codes:
                continue
            add(
                findings,
                "ERROR",
                NAME,
                rel,
                1,
                "HOOK004",
                f"{mod.NAME} 源码里会报 {code}，但没进 REFLECT：加了没人知道",
            )

    for name in SHARED_FILES:
        path = Path(sd) / name
        if not path.is_file():
            continue
        for code in sorted(source_codes(path) - all_registered):
            add(
                findings,
                "ERROR",
                NAME,
                rel_to(root, path),
                1,
                "HOOK005",
                f"{name} 提到 {code}，但没有任何 scope 认领它：这是一条没人实现的规则",
            )



def hooks_path(root):
    """`core.hooksPath` 的值；没有这一项返回 None。

    直接读文件而不调 git：少一次子进程，也就不用为 GTE001 的那条约定解释目标是谁。
    路径解析在 `gitenv.config_file()` 里一处算——任务树与主树读的是同一份 config。
    """
    try:
        lines = gitenv.config_file(root).read_text(encoding="utf-8").splitlines()
    except OSError:
        return None
    section, value = "", None
    for raw in lines:
        line = raw.strip()
        if line.startswith("[") and line.endswith("]"):
            section = line[1:-1].strip().lower()
            continue
        if section == "core" and line.lower().startswith("hookspath"):
            value = line.partition("=")[2].strip()
    return value


def check_hooks_path(root, findings):
    """钩子装机状态：`make init` 把 core.hooksPath 指到 .harness/git-hooks 才算装上。

    判 WARN 而不是 ERROR，理由是「判据不属仓库内容」：新克隆的仓库天生没装钩子，
    判 ERROR 会让每一次干净检出都是红的——那种门禁的结局是被 --no-verify 绕过去。
    """
    value = hooks_path(root)
    if value and value.rstrip("/").endswith(".harness/git-hooks"):
        return
    add(findings, "WARN", NAME, ".git/config", 1, "HOOK006",
        "`core.hooksPath` 没指向 .harness/git-hooks：钩子没装机，落笔时的 commit-msg/pre-commit 其实没跑（make init 装）")



MATRIX_REL = ".harness/specs/universal-platform.md"
# 形如 CMD00x / STATE00x 的占位符：不是编号，机器永远核验不到它
PLACEHOLDER = re.compile(r"\b([A-Z]{3,6}[0-9]{2}[A-Za-z])\b")


def check_matrix_refs(root, mods, findings):
    """能力矩阵的「判定」列引用的 code 必须真的有人登记。

    为什么要有它：矩阵写「这一格由某条断言判」而那条断言不存在，是最难发现的一种漂移——
    `make check` 全绿，因为没有任何断言判「文档引用的断言是否存在」，第三方只能人工 grep。
    本轮审计就是这么抓到三格指错、一格指向不存在的 code，所以把它变成机器判据。
    """
    path = Path(root) / MATRIX_REL
    if not path.is_file():
        return
    registered = set()
    for mod in mods:
        registered |= set(getattr(mod, "REFLECT", None) or ())
    for lineno, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        if not line.startswith("|"):
            continue
        for code in sorted(set(CODE_RE.findall(line)) - registered):
            add(findings, "ERROR", NAME, MATRIX_REL, lineno, "HOOK007",
                f"矩阵这一格引用 {code}，但没有任何域的 REFLECT 登记它：文档在承诺一条不存在的断言")
        # 占位符编号（CMD00x）比「引用了不存在的 code」更隐蔽：它不是合法编号，
        # CODE_RE 匹配不到，于是绿门禁替它兜着——审计就是这么抓到 A9 的。
        for token in sorted(set(PLACEHOLDER.findall(line))):
            add(findings, "ERROR", NAME, MATRIX_REL, lineno, "HOOK007",
                f"矩阵这一格用 `{token}` 这种占位符编号：它不是可核验的断言编号，"
                "要么填真实 code，要么写 not_applicable")



SEV_CLAIM = re.compile(r"`([A-Z]{3,6}[0-9]{3})`（(ERROR|WARN)）")
SEV_IN_SRC = re.compile(r'add\(\s*findings,\s*"(ERROR|WARN)"[^)]*?"([A-Z]{3,6}[0-9]{3})"', re.S)


def source_severity(mods):
    """源码里每个 code 实际用过的严重度。"""
    out = {}
    for mod in mods:
        try:
            src = module_source(mod).read_text(encoding="utf-8")
        except OSError:
            continue
        for m in SEV_IN_SRC.finditer(src):
            out.setdefault(m.group(2), set()).add(m.group(1))
    return out


def check_severity_claims(root, mods, findings):
    """矩阵里明写的严重度（`` `CODE`（WARN） `` 这种紧贴写法）必须与源码一致。

    为什么只认这一种写法：散文里的「= ERROR」会有历史留痕、有多种限定，正则判不准；
    而「code 后紧跟括号严重度」是无歧义的声明，可以机器判。所以矩阵里要声明的，用这个写法写。
    """
    path = Path(root) / MATRIX_REL
    if not path.is_file():
        return
    actual = source_severity(mods)
    for lineno, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        for code, sev in SEV_CLAIM.findall(line):
            real = actual.get(code)
            if not real or sev in real:
                continue
            add(findings, "ERROR", NAME, MATRIX_REL, lineno, "HOOK008",
                f"矩阵写 {code} 是 {sev}，源码里它只报 {'/'.join(sorted(real))}：严重度声明与实现不符")


def run(ctx, findings):
    root = Path(ctx["root"])
    sd = scopes_dir(root)
    mods, registry_module = registry_of()
    registry_rel = rel_to(root, Path(inspect.getfile(registry_module)))
    reconcile(root, sd, mods, registry_rel, findings)
    check_registration(mods, root, sd, findings)
    check_hooks_path(root, findings)
    check_matrix_refs(root, mods, findings)
    check_severity_claims(root, mods, findings)
