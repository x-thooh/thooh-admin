"""tenant: 数据面的租户隔离——表有没有列、查询走不走索引、句柄带不带租户。

  TEN001  `specs/tenant-tables.json` 里登记的租户数据表，它的 model 必须有 `tenant_id` 列映射：
          漏一个就是「这张表全租户共用一份数据」
  TEN002  `app/` 与 `modules/` 下直接调用 `mysql.MysqlDb()`：全局句柄拿不到租户
  TEN004  租户表的 `tenant_id` 列宽必须与 `pkg/tenant.MaxLen` 一致：
          窄了会在写入时被截断，而截断的表现是「写入成功、查不出来」
  TEN007  四个限额（用户数 / 存储 / QPS / 插件数）必须各有读取方：只声明不读取的限额
          等于「配了也不生效」，而它在配置界面上看起来完全正常
  TEN012  `ctl_usage` 只许追加：任何针对它的 UPDATE / DELETE 都是「改历史」，
          而用量账对不上时没人说得清哪一条是对的。写错了只能再追加一条冲正
  TEN011  登记的租户表必须有一条以 `tenant_id` 打头的索引：回调会给每条查询加
          `WHERE tenant_id = ?`，没有这条索引，那些查询全是全表扫

为什么只判数据面：身份与归属（越权入口、状态闭集、JWT、定时任务身份）在 `identity` 域。
两件事的失败态不同——数据面漏了是「全表扫 / 跨租户读」，身份漏了是「越权」。
"""

import json
import re
from pathlib import Path

from .common import add, go_files, go_src, rel_to

NAME = "tenant"
PLAN = "数据面的租户隔离：表有 tenant_id 列、查询有索引可走、句柄带租户"
REFLECT = ("TEN001", "TEN002", "TEN004", "TEN007", "TEN011", "TEN012")

TABLES_REL = ".harness/specs/tenant-tables.json"
DUMP_REL = "thooh-go.sql"
DIRECT_DB = re.compile(r"mysql\.MysqlDb\(")
INDEX_FIRST_COL = re.compile(r"(?:KEY|INDEX) `\w+` \(`(\w+)`")
SCAN_DIRS = ("app", "modules")


def load_registry(root):
    """返回 (tenant 表名集合, platform 表名集合)，读不到就给 (None, None)。"""
    try:
        data = json.loads((Path(root) / TABLES_REL).read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError):
        return None, None
    tenant = {e["table"] for e in data.get("tenant") or [] if isinstance(e, dict) and e.get("table")}
    platform = {e["table"] for e in data.get("platform") or [] if isinstance(e, dict) and e.get("table")}
    return tenant, platform


def models_of(root):
    """table -> (路径, 接收者类型名)。同文件可能有多个 TableName，按表名配对。"""
    out = {}
    src = go_src(root, {})
    for name in ("app", "modules", "admin"):
        base = src / name
        if not base.is_dir():
            continue
        for path in go_files(base, include_tests=False):
            try:
                body = path.read_text(encoding="utf-8")
            except OSError:
                continue
            for m in re.finditer(r'func \(([A-Za-z_]\w*)\) TableName\(\) string \{\s*return "(\w+)"', body):
                out[m.group(2)] = (path, m.group(1))
    return out


def struct_has_tenant(path, recv):
    """结构体体内有没有 tenant_id 的列映射。"""
    try:
        lines = path.read_text(encoding="utf-8").split("\n")
    except OSError:
        return False
    head = f"type {recv} struct {{"
    for i, line in enumerate(lines):
        if line.strip() == head:
            for body_line in lines[i + 1:]:
                if body_line == "}":
                    break
                if "column:tenant_id" in body_line:
                    return True
            return False
    return False


def check_columns(root, findings, ctx):
    tenant, _platform = load_registry(root)
    if tenant is None:
        ctx.setdefault("not_applicable", []).append(
            f"{NAME}:读不到 {TABLES_REL}——租户数据表清单缺失，TEN001 判不了")
        return
    models = models_of(root)
    missing = []
    for table in sorted(tenant):
        found = models.get(table)
        if not found:
            missing.append(table)
            continue
        path, recv = found
        if not recv or not struct_has_tenant(path, recv):
            add(findings, "ERROR", NAME, rel_to(root, path), 1, "TEN001",
                f"{table} 是租户数据表，但 model 里没有 tenant_id 的列映射："
                "这张表会被所有租户共用一份数据")
    if missing:
        ctx.setdefault("not_applicable", []).append(
            f"{NAME}:{len(missing)} 张登记表没有 model（{', '.join(sorted(missing)[:4])}…）"
            "——TEN001 只判有 model 的表")


def check_indexes(root, findings, ctx):
    tenant, _platform = load_registry(root)
    if tenant is None:
        return
    path = Path(root) / DUMP_REL
    if not path.is_file():
        ctx.setdefault("not_applicable", []).append(f"{NAME}:{DUMP_REL} 不存在——TEN011 判不了")
        return
    blocks, cur = {}, None
    for line in path.read_text(encoding="utf-8").split("\n"):
        m = re.match(r"^CREATE TABLE `(\w+)`", line)
        if m:
            cur = m.group(1)
            blocks[cur] = []
            continue
        if cur and "ENGINE =" in line:
            cur = None
            continue
        if cur:
            blocks[cur].append(line)
    for table in sorted(tenant):
        body = blocks.get(table)
        if body is None:
            continue  # 表在不在 dump 里由 MIG001 判
        if "tenant_id" not in [m.group(1) for m in INDEX_FIRST_COL.finditer("\n".join(body))]:
            add(findings, "ERROR", NAME, DUMP_REL, 1, "TEN011",
                f"{table} 没有以 tenant_id 打头的索引：每条查询都要扫全表才能筛出租户")


def check_direct_db(root, findings, ctx):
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


def run(ctx, findings):
    root = Path(ctx["root"])
    check_columns(root, findings, ctx)
    check_indexes(root, findings, ctx)
    check_direct_db(root, findings, ctx)
    check_usage_append_only(root, findings)
    check_column_width(root, findings, ctx)
    check_quota_readers(root, findings, ctx)


USAGE_WRITE = re.compile(r"(?i)\b(?:update|delete\s+from)\s+`?ctl_usage`?")


def check_usage_append_only(root, findings):
    """TEN012：ctl_usage 只追加。"""
    src = go_src(root, {})
    for name in SCAN_DIRS:
        base = src / name
        if not base.is_dir():
            continue
        for path in go_files(base, include_tests=False):
            try:
                lines = path.read_text(encoding="utf-8").split("\n")
            except OSError:
                continue
            for i, line in enumerate(lines, 1):
                if line.lstrip().startswith("//"):
                    continue
                if USAGE_WRITE.search(line):
                    add(findings, "ERROR", NAME, rel_to(root, path), i, "TEN012",
                        "对 ctl_usage 发了 UPDATE/DELETE：用量账只许追加，写错了只能再追加一条冲正")

TENANT_COL = re.compile(r"`tenant_id`\s+(\w+\(\d+\)|\w+)")
MAXLEN = 32  # 与 pkg/tenant.MaxLen 一致


def check_column_width(root, findings, ctx):
    """TEN004：tenant_id 的列宽必须与 pkg/tenant.MaxLen 一致。

    宽了浪费、窄了截断；而截断的表现是「写入成功、查不出来」——最难查的一类。
    这一格原来空着（TEN004 从未用过），补上是因为它真的有判据。
    """
    path = Path(root) / DUMP_REL
    if not path.is_file():
        ctx.setdefault("not_applicable", []).append(f"{NAME}:{DUMP_REL} 不存在——TEN004 判不了")
        return
    tenant, _platform = load_registry(root)
    if tenant is None:
        return
    current = None
    for line in path.read_text(encoding="utf-8").split("\n"):
        m = re.match(r"^CREATE TABLE `(\w+)`", line)
        if m:
            current = m.group(1)
            continue
        if current not in tenant:
            continue
        if current and "ENGINE =" in line:
            current = None
            continue
        if not current:
            continue
        col = TENANT_COL.search(line)
        if not col:
            continue
        want = f"varchar({MAXLEN})"
        if col.group(1).lower() != want:
            add(findings, "ERROR", NAME, DUMP_REL, 1, "TEN004",
                f"{current}.tenant_id 是 {col.group(1)}，期望 {want}（与 pkg/tenant.MaxLen 一致）："
                "窄了会在写入时被截断，而截断的表现是「写成功、查不出来」")

QUOTA_REL = "modules/tenant/quota.go"
QUOTA_KINDS = ("QuotaUsers", "QuotaStorage", "QuotaQPS", "QuotaPlugins")


def check_quota_readers(root, findings, ctx):
    """TEN007：四个限额必须各有读取方。

    判据是 usage() 里对每个 kind 都有赋值——一个只声明不读取的限额，
    等于「配了也不生效」，而它在配置界面上看起来完全正常。
    """
    path = Path(root) / QUOTA_REL
    if not path.is_file():
        add(findings, "ERROR", NAME, QUOTA_REL, 1, "TEN007",
            "配额实现不在：四个限额没有读取方，配了也不会生效")
        return
    body = path.read_text(encoding="utf-8")
    for kind in QUOTA_KINDS:
        if f"out[{kind}]" not in body:
            add(findings, "ERROR", NAME, QUOTA_REL, 1, "TEN007",
                f"usage() 没有给 {kind} 赋值：这个限额配了也不会生效，"
                "而它在配置界面上看起来完全正常")
    dump = Path(root) / DUMP_REL
    if dump.is_file() and "ctl_usage" not in dump.read_text(encoding="utf-8"):
        add(findings, "ERROR", NAME, DUMP_REL, 1, "TEN007",
            "dump 里没有 ctl_usage：用量无处累积，计量只有「当前值」没有「发生过什么」")
