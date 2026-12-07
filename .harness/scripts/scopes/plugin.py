"""plugin: 模块与定时任务只有一张注册表。

  PLG001  有 `router.go` 且定义了 `Init(e *gin.Engine)` 的模块目录，必须有 `plugin.go`
          并在里面 `plugin.Register(...)`；且所有注册名唯一。漏一个就是「模块在磁盘上，
          路由却静默不存在」——那正是矩阵 A1 记的那个坑
  PLG002  每处 `plugin.Register(plugin.Manifest{...})` 必须显式写 `Migrate:`（哪怕是 nil）：
          判的不是「有没有迁移」，而是「有没有想过这件事」

判不了的部分写清楚：控制面对「租户开了哪些插件」的表要读数据库，静态判不了——
那一半是 `modules/tenant` 里的数据库用例，不在本域。
"""

import re
from pathlib import Path

from .common import add, go_files, go_src, rel_to

NAME = "plugin"
PLAN = "模块与定时任务共用一张注册表：每个模块一处声明、注册名唯一、Migrate 显式"
REFLECT = ("PLG001", "PLG002")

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
