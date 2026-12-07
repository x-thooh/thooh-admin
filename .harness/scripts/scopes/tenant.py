"""tenant: 租户隔离的入口只有一处——所有业务 DB 访问都得带租户。

  TEN001  `specs/tenant-tables.json` 里登记的租户数据表，它的 model 必须有 `tenant_id` 列映射：
          漏一个就是「这张表全租户共用一份数据」，而那通常没人会发现
  TEN003  用了 `tenant.Platform()`（不按租户限定的句柄）却没在 `tenant-bypass.json` 里登记：
          越权入口必须是可枚举的，登记表就是那份清单
  TEN005  租户状态只能取闭集（active/suspended/closed）：写别的词进去，
          「暂停」与「注销」在代码里就分不开了
  TEN006  租户归属的三种来源（请求头 / 子域 / 默认）都要被单测钉住：
          三条路径里漏一条，那条路径上的请求就会落到别的租户
  TEN008  定时任务（`pkg/scheduler`）必须声明系统租户身份：请求之外的 DB 访问要么有系统租户，
          要么就是没人认领的越权
  TEN009  JWT 必须带 `tenant_id` 且 Gate 要拿它与请求解析的租户比对：不比对的话，
          同一个 token 换个子域就能用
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

import json
import re
from pathlib import Path

from .common import add, go_files, go_src, rel_to

NAME = "tenant"
PLAN = "业务 DB 访问只有一条入口：不许直调全局句柄，租户必须能被传进数据层"
REFLECT = ("TEN001", "TEN002", "TEN003", "TEN005", "TEN006", "TEN008", "TEN009")

# 直调全局句柄的两种写法：MysqlDb() 与 MysqlDb(true)
DIRECT_DB = re.compile(r"mysql\.MysqlDb\(")
SCAN_DIRS = ("app", "modules")


# 租户数据表清单：机器可读的一份，理由写在那里（每个条目一条）
TABLES_REL = ".harness/specs/tenant-tables.json"
TABLE_NAME = re.compile(r'func \(\w+\) TableName\(\) string \{\s*return "(\w+)"')
STRUCT_HEAD = r"type %s struct \{"


def load_registry(root):
    """返回 (tenant 表名集合, platform 表名集合)；读不到就返回 (None, None)。"""
    try:
        data = json.loads((Path(root) / TABLES_REL).read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError):
        return None, None
    tenant = {e["table"] for e in data.get("tenant") or [] if isinstance(e, dict) and e.get("table")}
    platform = {e["table"] for e in data.get("platform") or [] if isinstance(e, dict) and e.get("table")}
    return tenant, platform


def models_of(root):
    """table -> (相对路径, 接收者类型名)。只认 `func (X) TableName() string { return "t" }` 这种形状。"""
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
            for m in TABLE_NAME.finditer(body):
                out.setdefault(m.group(1), (path, None))
    # 接收者类型名要与表名配对：同文件里可能有多张表
    for table, (path, _recv) in list(out.items()):
        try:
            body = path.read_text(encoding="utf-8")
        except OSError:
            continue
        for m in re.finditer(r'func \(([A-Za-z_]\w*)\) TableName\(\) string \{\s*return "' + re.escape(table) + '"', body):
            out[table] = (path, m.group(1))
            break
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


def check_tenant_tables(root, findings, ctx):
    tenant, _platform = load_registry(root)
    if tenant is None:
        ctx.setdefault("not_applicable", []).append(
            f"{NAME}:读不到 {TABLES_REL}——租户数据表清单缺失，TEN001 判不了")
        return
    models = models_of(root)
    missing_model = []
    for table in sorted(tenant):
        found = models.get(table)
        if not found:
            missing_model.append(table)
            continue
        path, recv = found
        if not recv or not struct_has_tenant(path, recv):
            add(findings, "ERROR", NAME, rel_to(root, path), 1, "TEN001",
                f"{table} 是租户数据表，但 model 里没有 tenant_id 的列映射："
                "这张表会被所有租户共用一份数据")
    if missing_model:
        ctx.setdefault("not_applicable", []).append(
            f"{NAME}:{len(missing_model)} 张登记表没有 model（{', '.join(sorted(missing_model)[:4])}…）"
            "——TEN001 只判有 model 的表")


def run(ctx, findings):
    root = Path(ctx["root"])
    check_tenant_tables(root, findings, ctx)
    check_bypass(root, findings, ctx)
    check_status(root, findings)
    check_resolution(root, findings, ctx)
    check_jwt(root, findings, ctx)
    check_scheduler(root, findings, ctx)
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


BYPASS_REL = ".harness/specs/tenant-bypass.json"
STATUSES = ("active", "suspended", "closed")
PLATFORM_CALL = re.compile(r"\bPlatform\(\)")
STATUS_LITERAL = re.compile(r'\bStatus:\s*"([^"]*)"')


def check_bypass(root, findings, ctx):
    """TEN003：越权入口逐条登记。"""
    try:
        data = json.loads((Path(root) / BYPASS_REL).read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError):
        ctx.setdefault("not_applicable", []).append(
            f"{NAME}:读不到 {BYPASS_REL}——越权入口没有清单，TEN003 判不了")
        return
    registered = {e["path"] for e in data.get("entries") or [] if isinstance(e, dict) and e.get("path")}
    src = go_src(root, {})
    for name in ("app", "modules", "pkg"):
        base = src / name
        if not base.is_dir():
            continue
        for path in go_files(base, include_tests=False):
            rel = rel_to(root, path)
            if rel == "pkg/tenant/resolver.go" or rel == "pkg/tenant/db.go":
                continue  # 定义处不是调用点
            try:
                body = path.read_text(encoding="utf-8")
            except OSError:
                continue
            if PLATFORM_CALL.search(body) and rel not in registered:
                add(findings, "ERROR", NAME, rel, 1, "TEN003",
                    "用了 tenant.Platform()（不按租户限定的句柄）但没在 "
                    f"{BYPASS_REL} 登记：越权入口必须可枚举，写不出理由就改用 tenant.DB(ctx)")


def check_status(root, findings):
    """TEN005：租户状态只能取闭集。"""
    base = Path(root) / "modules" / "tenant"
    if not base.is_dir():
        return
    for path in sorted(base.glob("*.go")):
        if path.name.endswith("_test.go"):
            continue
        try:
            body = path.read_text(encoding="utf-8")
        except OSError:
            continue
        for m in STATUS_LITERAL.finditer(body):
            if m.group(1) not in STATUSES:
                add(findings, "ERROR", NAME, rel_to(root, path), 1, "TEN005",
                    f'状态字面量 "{m.group(1)}" 不在闭集 {list(STATUSES)}：'
                    "同义词会让「暂停」与「注销」在代码里分不开")


TENANT_TEST = "pkg/tenant/tenant_test.go"
TENANT_SOURCES = ("Header", "example.com", "Default")

JWT_FILE = "app/core/utils/jwt/jwt.go"
GATE_FILE = "app/core/utils/jwt/gate.go"
SCHED_DIR = "pkg/scheduler"


def check_resolution(root, findings, ctx):
    """TEN006：三种来源各要有用例。判的是「用例在不在」，行为由 go test 兜。"""
    path = Path(root) / TENANT_TEST
    if not path.is_file():
        ctx.setdefault("not_applicable", []).append(f"{NAME}:{TENANT_TEST} 不存在——TEN006 判不了")
        return
    body = path.read_text(encoding="utf-8")
    for token, what in (("Header", "请求头"), ("example.com", "子域"), ("Default", "默认租户")):
        if token not in body:
            add(findings, "ERROR", NAME, TENANT_TEST, 1, "TEN006",
                f"租户归属的{what}这条路径没有用例：漏一条，那条路径上的请求就落到别的租户")


def check_jwt(root, findings, ctx):
    """TEN009：租户既要在 claims 里，也要在 Gate 里比对过。"""
    jwt_path = Path(root) / JWT_FILE
    gate_path = Path(root) / GATE_FILE
    for path, need, what in (
        (jwt_path, '"tenant_id"', "CreateToken 的 claims 里没有 tenant_id"),
        (gate_path, 'claims["tenant_id"]', "Gate 没有把 token 里的租户与请求租户比对"),
    ):
        if not path.is_file():
            ctx.setdefault("not_applicable", []).append(f"{NAME}:{path.name} 不存在——TEN009 判不了")
            continue
        if need not in path.read_text(encoding="utf-8"):
            add(findings, "ERROR", NAME, rel_to(root, path), 1, "TEN009", what)


def check_scheduler(root, findings, ctx):
    """TEN008：定时任务必须有系统租户身份。"""
    base = Path(root) / SCHED_DIR
    if not base.is_dir():
        return
    declared = False
    for path in sorted(base.glob("*.go")):
        try:
            body = path.read_text(encoding="utf-8")
        except OSError:
            continue
        if "tenant.System" in body:
            declared = True
    if not declared:
        add(findings, "ERROR", NAME, SCHED_DIR, 1, "TEN008",
            "定时任务没有声明系统租户身份：它在请求之外，没有身份就只能靠裸句柄，"
            "而那意味着没人知道那些查询跨了哪些租户")
