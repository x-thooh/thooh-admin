"""webrefs：挂载点、死产物、菜单指向的模块键——三条引用关系的违规样本与正对照。

从 `cases/stale.py` 折出来的（`stale` 撞了 `BUDGET001` 的额度）。每条断言一个违规样本，
`STL007` 与 `MENU001` 各带一个正对照：这两条的判据都靠「清单/产物里有没有」，
只有「该不报的没报」才能证明判据没顺手误伤。
"""

from scopes import webrefs as sc_webrefs
from support import codes_of, ctx_for, new_root

NAME = "webrefs"

MOUNT = 'r.Static("/admin", "./web/admin")'
DUMP = "INSERT INTO `sys_menu` VALUES (1, b'1', b'0', '%s', NULL);\n"
JS = 'var p="./real/index";\n'


def codes(files):
    findings = []
    sc_webrefs.run(ctx_for(new_root(files)), findings)
    return codes_of(findings)


def cases():
    return [
        ("STL006", "r.Static 挂载的目录不存在",
         "STL006" in codes({"app/core/routers/routers.go": 'r.Static("/profile", "./static/images")'})),
        ("STL006n", "正对照：挂载目标存在",
         "STL006" in codes({"app/core/routers/routers.go": MOUNT, "web/admin/index.html": "x"})),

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
    ]
