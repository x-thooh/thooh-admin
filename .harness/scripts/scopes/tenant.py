"""tenant: 租户隔离的入口只有一处——所有业务 DB 访问都得带租户。

  TEN002  `app/` 与 `modules/` 下直接调用 `mysql.MysqlDb()`：这是**全局句柄**，
          拿不到租户。它现在是 254 处、38 个文件（2026-12-07 计数），每一处都是
          潜在的跨租户读写。要换成走 `tenant.DB(ctx)`。

为什么单独一个域而不是塞进 platform：`platform` 已经 300 行顶到 `BUDGET001` 的额度
（见看板 T-63），而租户这一族要落十条断言（TEN 开头那一族）。塞进去的后果是「额度爆了→拆域」
与「隔离没做」两件事混在一次改动里，谁也说不清是哪条红了。

判不了的地方写清楚：`TEN002` 只判「有没有直调全局句柄」，**判不了**「这一处的 SQL 有
没有带 tenant_id」——后者要解析 GORM 的链式调用，静态判不出；它由每个数据面 model 的
`TenantId` 字段与登记表那条断言共同兜住。

2026-12-08：直调已清到 **0 处**（T-64 逐模块贯穿 ctx 之后），所以这条从 WARN 升 ERROR。
升档留痕：T-64 落地期间它以 WARN 做棘轮，数从 254 处 / 38 个文件一路降下来；
棘轮只往一个方向转，清干净之后就不能再出现新的直调。
"""

import re
from pathlib import Path

from .common import add, go_files, go_src, rel_to

NAME = "tenant"
PLAN = "业务 DB 访问只有一条入口：不许直调全局句柄，租户必须能被传进数据层"
REFLECT = ("TEN002",)

# 直调全局句柄的两种写法：MysqlDb() 与 MysqlDb(true)
DIRECT_DB = re.compile(r"mysql\.MysqlDb\(")
SCAN_DIRS = ("app", "modules")


def run(ctx, findings):
    root = Path(ctx["root"])
    src = go_src(root, ctx.get("quality") or {})
    total, files = 0, 0
    for name in SCAN_DIRS:
        base = src / name
        if not base.is_dir():
            continue
        for path in go_files(base, include_tests=False):
            try:
                body = path.read_text(encoding="utf-8")
            except OSError:
                continue
            hits = len(DIRECT_DB.findall(body))
            if not hits:
                continue
            total += hits
            files += 1
            add(findings, "ERROR", NAME, rel_to(root, path), 1, "TEN002",
                f"{hits} 处直接调用 mysql.MysqlDb()：全局句柄拿不到租户，"
                "应走 tenant.DB(ctx)（平台资产表走 tenant.Platform()）")
    if total:
        ctx.setdefault("not_applicable", []).append(
            f"{NAME}:{files} 个文件、{total} 处直调全局句柄——「这一处的 SQL 带没带 tenant_id」"
            "静态判不了，由 model 的 TenantId 字段与登记表那条断言兜住")
