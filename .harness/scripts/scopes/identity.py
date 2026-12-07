"""identity: 身份与租户归属——谁在请求、属于哪个租户、能不能跳租户。

  TEN003  用了 `tenant.Platform()`（不按租户限定的句柄）却没在 `tenant-bypass.json` 登记：
          越权入口必须是可枚举的，登记表就是那份清单
  TEN005  租户状态只能取闭集（active/suspended/closed）：写别的词进去，
          「暂停」与「注销」在代码里就分不开了
  TEN006  租户归属的三种来源（请求头 / 子域 / 默认）都要被单测钉住：
          三条路径里漏一条，那条路径上的请求就会落到别的租户
  TEN008  定时任务（`pkg/scheduler`）必须声明系统租户身份：请求之外的 DB 访问要么有身份，
          要么就是没人认领的越权
  TEN010  代码里不许把「谁是超管」判成某个硬编码的 id（历史写法是 `== "u1"`）：
          多租户下每个租户里都可能有一个 u1，那样等于每个租户的第一个用户都是平台管理员
  TEN009  JWT 必须带 `tenant_id` 且 Gate 要拿它与请求解析的租户比对：不比对的话，
          同一个 token 换个子域就能用

为什么与 tenant 分开：`tenant` 判的是**数据面**（表有没有列、查询有没有走索引），
本域判的是**身份**（谁可以、以什么身份、能跳到哪里）。两者的失败态不同：数据面漏了是
「全表扫 / 跨租户读」，身份漏了是「越权」。塞在一个文件里时 BUDGET001 也先拦下来了
（311 行超过 300），拆开各自配反向样本是那条额度的正确解法。
"""

import json
import re
from pathlib import Path

from .common import add, go_files, go_src, rel_to

NAME = "identity"
PLAN = "身份与归属：越权入口可枚举、状态闭集、三种归属来源都有用例、任务有身份、token 带租户"
REFLECT = ("TEN003", "TEN005", "TEN006", "TEN008", "TEN009", "TEN010")

BYPASS_REL = ".harness/specs/tenant-bypass.json"
TENANT_TEST = "pkg/tenant/tenant_test.go"
JWT_FILE = "app/core/utils/jwt/jwt.go"
GATE_FILE = "app/core/utils/jwt/gate.go"
SCHED_DIR = "pkg/scheduler"
STATUSES = ("active", "suspended", "closed")
PLATFORM_CALL = re.compile(r"\bPlatform\(\)")
STATUS_LITERAL = re.compile(r'\bStatus:\s*"([^"]*)"')
SKIP_DEFS = {"pkg/tenant/resolver.go", "pkg/tenant/db.go"}  # 定义处不是调用点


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
            if rel in SKIP_DEFS:
                continue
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
    for rel, need, what in (
        (JWT_FILE, '"tenant_id"', "CreateToken 的 claims 里没有 tenant_id"),
        (GATE_FILE, 'claims["tenant_id"]', "Gate 没有把 token 里的租户与请求租户比对"),
    ):
        path = Path(root) / rel
        if not path.is_file():
            ctx.setdefault("not_applicable", []).append(f"{NAME}:{rel} 不存在——TEN009 判不了")
            continue
        if need not in path.read_text(encoding="utf-8"):
            add(findings, "ERROR", NAME, rel, 1, "TEN009", what)


def check_scheduler(root, findings):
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


def run(ctx, findings):
    root = Path(ctx["root"])
    check_bypass(root, findings, ctx)
    check_status(root, findings)
    check_resolution(root, findings, ctx)
    check_jwt(root, findings, ctx)
    check_scheduler(root, findings)
    check_hardcoded_admin(root, findings)


HARDCODED_ADMIN = re.compile(r'(?:==|!=)\s*"u1"|"u1"\s*(?:==|!=)')
HARDCODED_SKIP = ("_test.go",)


def check_hardcoded_admin(root, findings):
    """TEN010：超管身份不能写成某个 id 的字面量比较。注释里提可以，代码里比不行。"""
    src = go_src(root, {})
    for name in ("app", "modules", "pkg"):
        base = src / name
        if not base.is_dir():
            continue
        for path in go_files(base, include_tests=False):
            if path.name.endswith(HARDCODED_SKIP):
                continue
            try:
                lines = path.read_text(encoding="utf-8").split("\n")
            except OSError:
                continue
            for i, line in enumerate(lines, 1):
                stripped = line.lstrip()
                if stripped.startswith("//"):
                    continue  # 注释里解释历史写法是允许的
                if HARDCODED_ADMIN.search(line):
                    add(findings, "ERROR", NAME, rel_to(root, path), i, "TEN010",
                        '把超管判成硬编码的 "u1"：多租户下每个租户的第一个用户都会变成平台管理员，'
                        "判据应来自 ctl_tenant.owner_id")
