"""webrefs: 产物侧的引用关系——挂载点、死产物、菜单指向的模块。

  STL006  `r.Static()` 的挂载目标必须存在：目标不在磁盘上，那条路由就是死的
  STL007  `web/` 下有目录没被任何 `r.Static()` 覆盖，且没在保留清单里逐条写理由
  MENU001 `sys_menu.component` 的懒加载键必须在 `web/admin` 产物里真的存在

code id 沿用 `STL`/`MENU` 前缀，而不是改成 `WBA`：矩阵（`.harness/specs/universal-platform.md`）
与对照表（`.harness/specs/standards.md`）按 id 引用它们，改名等于让两处引用失焦。
本域是从 `stale` 折出来的（原名 `webassets` 与 PyPI 上一个包同名，pyright 会把它判成 unknown import symbol，所以换名）——`stale` 涨到 341 行越过 `BUDGET001` 的 300 行额度，
而额度规则明写「按域拆开、不许调大额度」。拆的边界是「引用的对象」：`stale` 管生成物本身
新不新（swagger 三方、index.html 的引用、dump 里的表），本域管**产物目录之间谁指向谁**。

判不了的三处，都走 `not_applicable` 而不是沉默：
  * 没有 dump → `MENU001` 无从取 component；
  * 产物里抽不到任何懒加载键（压缩 js、无 sourcemap）→ 没有可比对的另一侧；
  * 保留清单读不动 → `STL007` 的豁免失效，此时宁可报出来也不假装通过。
"""

import json
import re
from pathlib import Path

from scopes.common import add

NAME = "webrefs"

PLAN = ("产物侧的引用关系：`r.Static()` 挂载点必须存在（STL006）、`web/` 下没被挂载覆盖的目录要么删"
        "要么在保留清单里写理由（STL007）、`sys_menu` 指向的前端模块键必须在产物里存在（MENU001）")

REFLECT = ("STL006", "STL007", "MENU001")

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


def run(ctx, findings):
    root = Path(ctx["root"])
    na = ctx.setdefault("not_applicable", [])
    check_mount_targets(root, findings)
    check_web_dirs(root, findings, na)
    check_menu(root, findings, na)
