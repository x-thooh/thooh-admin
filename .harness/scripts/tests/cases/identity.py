"""identity：越权入口、状态闭集、归属来源、JWT、定时任务身份。

夹具是最小的假仓库：每个样本只造断言要看的那一个文件。正对照与违规样本成对——
只造反例判不出这条断言是不是永远在报。
"""

from scopes import identity as sc_identity
from support import codes_of, ctx_for, new_root

NAME = "identity"

BYPASS_EMPTY = '{"entries": []}'
BYPASS_OK = '{"entries": [{"path": "app/core/routers/perm.go", "reason": "平台资产"}]}'

PLATFORM_CALL_GO = """package routers

func loadRules() {
	db := tenant.Platform()
	_ = db
}
"""

STATUS_BAD = """package tenant

type CtlTenant struct {
	Status string
}

func newTenant() CtlTenant {
	return CtlTenant{Status: "running"}
}
"""

STATUS_OK = """package tenant

type CtlTenant struct {
	Status string
}

func newTenant() CtlTenant {
	return CtlTenant{Status: "active"}
}
"""

TENANT_TEST_INCOMPLETE = """package tenant

import "testing"

func TestFromRequest(t *testing.T) {
	_ = Header
	_ = Default
}
"""

TENANT_TEST_OK = """package tenant

import "testing"

func TestFromRequest(t *testing.T) {
	_ = Header
	_ = "acme.example.com"
	_ = Default
}
"""

JWT_NO_TENANT = """package jwt

func CreateToken() string {
	return jwt.SigningMethodHS256.Alg()
}
"""

JWT_OK = """package jwt

func CreateToken() string {
	return "tenant_id"
}
"""

GATE_NO_CHECK = """package jwt

func Gate() {}
"""

GATE_OK = """package jwt

func Gate() {
	_ = claims["tenant_id"]
}
"""

HARDCODED_ADMIN_GO = """package system

func IsAdmin(user *SysUser) bool {
	return user.UserId == "u1"
}
"""

OWNER_FROM_TABLE_GO = """package system

func IsTenantOwner(ctx context.Context, userId string) bool {
	// 注释里可以写 "u1"，代码里不许比
	var owner string
	_ = owner
	return false
}
"""

SCHED_NO_SYSTEM = """package scheduler

func RunSqlCron() {
	_ = monitor.SelectJobList()
}
"""

SCHED_SYSTEM = """package scheduler

func RunSqlCron() {
	sysCtx := tenant.WithContext(context.Background(), tenant.System)
	_ = monitor.SelectJobList(sysCtx)
}
"""


def codes_for(files):
    root = new_root(files)
    out = []
    sc_identity.run(ctx_for(root), out)
    return codes_of(out)


def cases():
    return [
        ("TEN003", "用了 Platform() 却没登记：越权入口不可枚举",
         "TEN003" in codes_for({
             ".harness/specs/tenant-bypass.json": BYPASS_EMPTY,
             "app/core/routers/perm.go": PLATFORM_CALL_GO,
         })),
        ("TEN00c", "正对照：Platform() 已登记时不报",
         bool(codes_for({
             ".harness/specs/tenant-bypass.json": BYPASS_OK,
             "app/core/routers/perm.go": PLATFORM_CALL_GO,
         }))),
        ("TEN005", "租户状态写了闭集外的词",
         "TEN005" in codes_for({"modules/tenant/model.go": STATUS_BAD})),
        ("TEN00d", "正对照：闭集内的状态不报",
         bool(codes_for({"modules/tenant/model.go": STATUS_OK}))),
        ("TEN006", "归属来源缺一条用例：子域那条没写",
         "TEN006" in codes_for({"pkg/tenant/tenant_test.go": TENANT_TEST_INCOMPLETE})),
        ("TEN00g", "正对照：三种来源都有用例",
         bool(codes_for({"pkg/tenant/tenant_test.go": TENANT_TEST_OK}))),
        ("TEN009", "claims 里没有 tenant_id",
         "TEN009" in codes_for({
             "app/core/utils/jwt/jwt.go": JWT_NO_TENANT,
             "app/core/utils/jwt/gate.go": GATE_NO_CHECK,
         })),
        ("TEN00e", "正对照：claims 带 tenant_id 且 Gate 比对过",
         bool(codes_for({
             "app/core/utils/jwt/jwt.go": JWT_OK,
             "app/core/utils/jwt/gate.go": GATE_OK,
         }))),
        ("TEN010", "超管身份写成硬编码的 u1 比较",
         "TEN010" in codes_for({"app/admin/model/system/sysUser.go": HARDCODED_ADMIN_GO})),
        ("TEN00i", "正对照：判据来自表而不是字面量",
         bool(codes_for({"app/admin/model/system/sysUser.go": OWNER_FROM_TABLE_GO}))),
        ("TEN008", "定时任务没声明系统租户身份",
         "TEN008" in codes_for({"pkg/scheduler/cron.go": SCHED_NO_SYSTEM})),
        ("TEN00f", "正对照：定时任务声明了系统租户",
         bool(codes_for({"pkg/scheduler/cron.go": SCHED_SYSTEM}))),
    ]
