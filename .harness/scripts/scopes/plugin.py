"""plugin: 模块与定时任务只有一张注册表。

  PLG001  有 `router.go` 且定义了 `Init(e *gin.Engine)` 的模块目录，必须有 `plugin.go`
          并在里面 `plugin.Register(...)`；且所有注册名唯一。漏一个就是「模块在磁盘上，
          路由却静默不存在」——那正是矩阵 A1 记的那个坑
  PLG002  每处 `plugin.Register(plugin.Manifest{...})` 必须显式写 `Migrate:`（哪怕是 nil）：
          判的不是「有没有迁移」，而是「有没有想过这件事」

  PLG003  `ctl_tenant_plugin` 要存在、模型要映射、写它的地方要查 `plugin.All()`：
          少了任何一条，「开关表指向已注册插件」这件事就没有实现处
  UIS001  `tests/ui-schema/*.json` 每份都要有四段 + `schemaVersion`，份数要与
          dump 里的菜单资源数一致：加菜单不加 fixture，新资源就没人钉住

判不了的部分写清楚：这两条的**行为**靠数据库用例（开关的拒绝、golden fixture 的比对），
本域判的是「行为还能不能发生」的前提。前提没了，数据库用例会因为跳过而变绿——那是假绿。
"""

import json
import re
from pathlib import Path

from .common import add, go_files, go_src, rel_to

NAME = "plugin"
PLAN = ("模块与定时任务共用一张注册表：每个模块一处声明、注册名唯一、Migrate 显式；"
    "开关表能拒绝未注册的插件名；UI 契约每个资源都有一份形状正确的 fixture")
REFLECT = ("PLG001", "PLG002", "PLG003", "UIS001")

MODULE_DIRS = ("modules", "admin")
INIT_DECL = re.compile(r"func Init\(e \*gin\.Engine\)")
REGISTER = re.compile(r'plugin\.Register\(plugin\.Manifest\{(?P<body>.*?)\n\t?\}\)', re.S)
NAME_FIELD = re.compile(r'Name:\s*"([^"]+)"')


def module_dirs(root):
    """返回 [(目录, router.go)]：定义了 Init 的模块目录。"""
    out = []
    src = go_src(root, {})
    for top in MODULE_DIRS:
        base = src / top
        if not base.is_dir():
            continue
        for path in go_files(base, include_tests=False):
            if path.name != "router.go":
                continue
            try:
                body = path.read_text(encoding="utf-8")
            except OSError:
                continue
            if INIT_DECL.search(body):
                out.append(path.parent)
    return out


def run(ctx, findings):
    root = Path(ctx["root"])
    names = {}
    for d in module_dirs(root):
        plugin_go = d / "plugin.go"
        rel_dir = rel_to(root, d)
        if not plugin_go.is_file():
            add(findings, "ERROR", NAME, rel_dir, 1, "PLG001",
                "这个模块定义了 Init 但没有 plugin.go：注册表里没有它，路由就不会被挂上")
            continue
        body = plugin_go.read_text(encoding="utf-8")
        if "plugin.Register(" not in body:
            add(findings, "ERROR", NAME, rel_to(root, plugin_go), 1, "PLG001",
                "plugin.go 里没有 plugin.Register(...)：文件在，注册没发生")
            continue
        m = NAME_FIELD.search(body)
        if not m:
            add(findings, "ERROR", NAME, rel_to(root, plugin_go), 1, "PLG001",
                "plugin.Register 里没有 Name：注册名是查表的键，不能缺")
            continue
        names.setdefault(m.group(1), []).append(rel_to(root, plugin_go))

    for name, where in sorted(names.items()):
        if len(where) > 1:
            add(findings, "ERROR", NAME, where[1], 1, "PLG001",
                f"注册名 {name} 出现在 {len(where)} 个模块里（{', '.join(where)}）："
                "同名注册在启动时会 panic，改名字是唯一出路")

    check_plugin_table(root, findings, ctx)
    check_ui_fixtures(root, findings, ctx)

    # PLG002：Migrate 必须显式
    src = go_src(root, {})
    for top in MODULE_DIRS:
        base = src / top
        if not base.is_dir():
            continue
        for path in go_files(base, include_tests=False):
            try:
                body = path.read_text(encoding="utf-8")
            except OSError:
                continue
            for m in REGISTER.finditer(body):
                if "Migrate:" not in m.group("body"):
                    add(findings, "ERROR", NAME, rel_to(root, path), 1, "PLG002",
                        "plugin.Manifest 里没有 Migrate：显式写 nil 表示「本模块没有自己的表」，"
                        "漏掉表示「没想过」——两者在磁盘上长得一样")


# --- PLG003 / UIS001：契约的静态可判部分 ---
#
# 这两条的**行为**要靠数据库用例（modules/tenant 的开关用例、modules/ui 的 golden
# fixture 用例）。这里判的是「行为还能不能发生」的前提：表在、映射在、校验在、
# fixture 齐。前提没了，数据库用例会因为「跳过」而变绿——那是假绿。

UI_DIR = "tests/ui-schema"
UI_SECTIONS = ("schemaVersion", "resource", "list", "form", "perms", "dicts")
PLUGIN_TABLE = "ctl_tenant_plugin"


def check_plugin_table(root, findings, ctx):
    """PLG003：开关表在、模型映射在、写它的地方真的查过注册表。"""
    dump = Path(root) / "thooh-go.sql"
    if dump.is_file():
        if PLUGIN_TABLE not in dump.read_text(encoding="utf-8"):
            add(findings, "ERROR", NAME, "thooh-go.sql", 1, "PLG003",
                f"dump 里没有 {PLUGIN_TABLE}：租户级开关无处可存，"
                "「每行指向已注册 manifest」就无从谈起")
    else:
        ctx.setdefault("not_applicable", []).append(f"{NAME}:thooh-go.sql 不存在——PLG003 判不了")

    model = Path(root) / "modules" / "tenant" / "plugin_switch.go"
    if not model.is_file():
        add(findings, "ERROR", NAME, "modules/tenant/plugin_switch.go", 1, "PLG003",
            "开关的模型与写入函数不在：PLG003 的行为一半（拒绝未注册的插件名）没有实现处")
        return
    body = model.read_text(encoding="utf-8")
    if "plugin.All(" not in body:
        add(findings, "ERROR", NAME, "modules/tenant/plugin_switch.go", 1, "PLG003",
            "写开关的地方没有查 plugin.All()：未注册的插件名会被放行，"
            "开关表就会指向没人实现的东西")


def check_ui_fixtures(root, findings, ctx):
    """UIS001：每个菜单资源都要有一份形状正确的 golden fixture。"""
    src = Path(root) / UI_DIR
    if not src.is_dir():
        add(findings, "ERROR", NAME, UI_DIR, 1, "UIS001",
            "没有 tests/ui-schema：契约形状没有基线，改坏了也没人报")
        return
    files = sorted(src.glob("*.json"))
    if not files:
        add(findings, "ERROR", NAME, UI_DIR, 1, "UIS001", "fixture 目录是空的")
        return
    for path in files:
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError) as exc:
            add(findings, "ERROR", NAME, rel_to(root, path), 1, "UIS001", f"读不出 JSON：{exc}")
            continue
        missing = [k for k in UI_SECTIONS if k not in data]
        if missing:
            add(findings, "ERROR", NAME, rel_to(root, path), 1, "UIS001",
                f"fixture 缺段 {missing}：四段是契约，少一段前端就不知道该渲染什么")
        if data.get("schemaVersion") in (None, 0):
            add(findings, "ERROR", NAME, rel_to(root, path), 1, "UIS001",
                "schemaVersion 缺失或为 0：不兼容变更要靠它分支")

    # 菜单资源数要跟 fixture 数对上：加一个菜单不加 fixture，这里就红
    dump = Path(root) / "thooh-go.sql"
    if not dump.is_file():
        ctx.setdefault("not_applicable", []).append(f"{NAME}:dump 不存在——UIS001 的资源数判不了")
        return
    comps = set()
    for line in dump.read_text(encoding="utf-8").split("\n"):
        if not line.startswith("INSERT INTO `sys_menu` VALUES"):
            continue
        for tok in re.findall(r"'([^']*)'", line):
            # 菜单资源 = 前端懒加载键：`xxx/index` 与父级布局节点 `Layout`
            if tok.endswith("index") or tok == "Layout":
                comps.add(tok)
    if comps and len(files) != len(comps):
        add(findings, "ERROR", NAME, UI_DIR, 1, "UIS001",
            f"fixture 有 {len(files)} 份，dump 里的菜单资源有 {len(comps)} 个："
            "加菜单不加 fixture，新资源的契约就没人钉住")
