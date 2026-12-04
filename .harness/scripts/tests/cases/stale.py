"""stale：生成物（swagger）与注解、前端产物三方一致。

STL003 需要「docs 落后 N 天」：用**真实 git 提交 + 回填日期**造现场，不 mock 时钟、
也不改 mtime——git 允许提交时写日期，那就用它，脚本看到的仍是普通的提交时间。
两条样本正好卡住 2026-12-04 改的判据：改注解 → 报；只改 handler 正文、注解行不动 → 不报。
"""

import os
import subprocess
import time

from scopes import stale as sc_stale
from support import codes_of, ctx_for, new_root

NAME = "stale"

UNCOVERED = ()

SWAG_JSON = '{"swagger": "2.0", "info": {"title": "%s", "version": "v1"}, "host": "127.0.0.1:8080", "basePath": "/", "paths": {}}'
SWAG_YAML = 'swagger: "2.0"\ninfo:\n  title: %s\n  version: v1\nhost: 127.0.0.1:8080\nbasePath: /\npaths: {}\n'
MAIN_GO = 'package main\n\n// @title vben-go 接口文档\n// @version v1\n// @host 127.0.0.1:8080\n// @BasePath /\n\nfunc main() {}\n'


def commit_at(root, days_ago, msg):
    """在 root 里提交一次，作者与提交日期都回填到 days_ago 天前。"""
    stamp = f"@{int(time.time()) - days_ago * 86400}"
    saved = {k: os.environ.get(k) for k in ("GIT_AUTHOR_DATE", "GIT_COMMITTER_DATE")}
    os.environ["GIT_AUTHOR_DATE"] = stamp
    os.environ["GIT_COMMITTER_DATE"] = stamp
    env = dict(os.environ, GIT_AUTHOR_NAME="t", GIT_AUTHOR_EMAIL="t@t",
               GIT_COMMITTER_NAME="t", GIT_COMMITTER_EMAIL="t@t")
    try:
        for argv in (("git", "add", "-A"), ("git", "commit", "-q", "-m", msg)):
            subprocess.run(argv, cwd=str(root), check=False, capture_output=True, text=True, env=env)
    finally:
        for key, value in saved.items():
            if value is None:
                os.environ.pop(key, None)
            else:
                os.environ[key] = value


def swagger_repo(api_src, days_docs=20, days_src=0):
    """docs 在 days_docs 天前提交，带 @Router 的源码在 days_src 天前提交。"""
    root = new_root({
        "main.go": MAIN_GO,
        "docs/swagger.json": SWAG_JSON % "vben-go 接口文档",
        "docs/swagger.yaml": SWAG_YAML % "vben-go 接口文档",
        "app/core/routers/routers.go": 'package routers\n\nfunc R() { r.Static("/admin", "./web/admin") }\n',
        "web/admin/index.html": '<link href=/admin/static/css/app.css>',
        "web/admin/static/css/app.css": "",
    })
    subprocess.run(["git", "init", "-q", "-b", "main"], cwd=str(root), capture_output=True, text=True)
    commit_at(root, days_docs, "docs")
    api_path = root / "modules/a/api.go"
    api_path.parent.mkdir(parents=True, exist_ok=True)
    api_path.write_text(api_src, encoding="utf-8")
    commit_at(root, days_src, "api")
    return root


def stale_codes(root, quality=None):
    quality = quality or {"swagger_json": "docs/swagger.json", "swagger_yaml": "docs/swagger.yaml",
                          "web_index": "web/admin/index.html", "stale_days_warn": 7,
                          "stale_days_error": 14}
    findings = []
    sc_stale.run(ctx_for(root, quality), findings)
    return codes_of(findings)


def cases():
    out = []
    quality = {"swagger_json": "docs/swagger.json", "swagger_yaml": "docs/swagger.yaml",
               "web_index": "web/admin/index.html", "stale_days_warn": 7, "stale_days_error": 14}
    root = new_root({
        "main.go": MAIN_GO,
        "docs/swagger.json": SWAG_JSON % "vben-g 接口文档",
        "docs/swagger.yaml": SWAG_YAML % "vben-go 接口文档",
        "app/core/routers/routers.go": 'package routers\n\nfunc R() { r.Static("/admin", "./web/admin") }\n',
        "web/admin/index.html": '<link href=/admin/static/css/missing.css>',
    })
    f = []
    sc_stale.run(ctx_for(root, quality), f)
    got = codes_of(f)
    out.append(("STL001", "json 的 title 与 main.go/yaml 不一致", "STL001" in got))
    out.append(("STL002", "入口 HTML 引用了不存在的产物", "STL002" in got))
    out.append(("STL004", "paths 为空", "STL004" in got))

    root = new_root({"app/core/routers/routers.go": "package r\n", "main.go": MAIN_GO,
                     "docs/swagger.json": SWAG_JSON % "vben-go 接口文档",
                     "docs/swagger.yaml": SWAG_YAML % "vben-go 接口文档"})
    f = []
    sc_stale.run(ctx_for(root, quality), f)
    out.append(("STL005", "web 入口产物不存在", "STL005" in codes_of(f)))

    root = new_root({
        "main.go": MAIN_GO.replace("// @version v1", "// @version v1\n// @description 同一份"),
        "docs/swagger.json": '{"swagger":"2.0","info":{"title":"vben-go 接口文档","version":"v1","description":"同一份"},"host":"127.0.0.1:8080","basePath":"/","paths":{"/x":{"get":{}}}}',
        "docs/swagger.yaml": 'info:\n  title: vben-go 接口文档\n  version: v1\n  description: 同一份\nhost: 127.0.0.1:8080\nbasePath: /\npaths:\n  /x:\n    get: {}\n',
        "app/core/routers/routers.go": 'package routers\n\nfunc R() { r.Static("/admin", "./web/admin") }\n',
        "web/admin/index.html": '<link href=/admin/static/css/app.aaa.css><script src=/admin/static/js/app.bbb.js>',
        "web/admin/static/css/app.aaa.css": "",
        "web/admin/static/js/app.bbb.js": "",
    })
    f = []
    sc_stale.run(ctx_for(root, quality), f)
    out.append(("STL00n", "正对照：三方一致 + 产物齐全 + 条件注释不参与判定",
                bool([c for c in codes_of(f) if c != "STL004"])))

    # STL003：注解行改了才算 docs 过期。docs 20 天前生成、注解行今天才改 → ERROR
    api = 'package a\n\n// @Router /x [get]\nfunc Get() {}\n'
    out.append(("STL003", "注解行比 docs 新 20 天 → ERROR",
                "STL003" in stale_codes(swagger_repo(api, days_src=0))))
    # 正对照：注解行 20 天前就定了，今天只改 handler 正文（diff 里没有 @Router）→ 不报。
    # 这正是 2026-12-04 修掉的那个误报：T-51 改了 128 处错误出站、一个注解都没动
    api_old = 'package a\n\n// @Router /x [get]\nfunc Get() { println(0) }\n'
    root = swagger_repo(api_old, days_src=20)
    (root / "modules/a/api.go").write_text(
        'package a\n\n// @Router /x [get]\nfunc Get() { println(1) }\n', encoding="utf-8")
    commit_at(root, 0, "只改正文")
    out.append(("STL003n", "正对照：注解行没动、只改 handler 正文 → 不报",
                "STL003" in stale_codes(root)))

    # MIG002：migrate 的清单必须覆盖每一张有 model 的表
    MIGRATE = "cmd/migrate/main.go"
    model = 'package x\nfunc (A) TableName() string {\n\treturn "%s"\n}\n'
    # 清单里列的是别的类型（`Other`），model 声明的表在清单里没有对应项
    root = new_root({MIGRATE: "var t = []any{&a.Other{}}\n", "modules/x/model.go": model % "real"})
    f = []
    sc_stale.check_migrate_list(root, f, [])
    out.append(("MIG002", "表有 model 但没进 migrate 清单：这张表永远迁移不到",
                "MIG002" in codes_of(f)))
    root = new_root({MIGRATE: "var t = []any{&a.A{}}\n", "modules/x/model.go": model % "real"})
    f = []
    sc_stale.check_migrate_list(root, f, [])
    out.append(("MIG002n", "正对照：清单里有这张表的 model",
                "MIG002" in codes_of(f)))
    root = new_root({MIGRATE: "var t = []any{}\n", "modules/x/model.go": model % "real"})
    f = []
    sc_stale.check_migrate_list(root, f, [])
    out.append(("MIG002b", "清单里一项都没解析到：正则失效与「清单空了」同形",
                "MIG002" in codes_of(f)))

    model = 'package x\nfunc (A) TableName() string {\n\treturn "%s"\n}\n'
    root = new_root({"thooh-go.sql": "CREATE TABLE `real` (id int);\n",
                     "modules/x/model.go": model % "ghost"})
    f = []
    sc_stale.run(ctx_for(root, {}), f)
    out.append(("MIG001", "model 的表在 dump 里没有 CREATE TABLE", "MIG001" in codes_of(f)))
    root = new_root({"thooh-go.sql": "CREATE TABLE `real` (id int);\n",
                     "modules/x/model.go": model % "real"})
    f = []
    sc_stale.run(ctx_for(root, {}), f)
    out.append(("MIG001n", "正对照：表在 dump 里", "MIG001" in codes_of(f)))
    return out
