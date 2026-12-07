"""tenant：业务 DB 访问的唯一入口。

夹具是一棵只有 `app/` 与 `modules/` 的假仓库。TEN002 的违规样本是「直调全局句柄」，
正对照是「走 tenant.DB(ctx)」。另造一条测试文件样本：测试代码不计入，否则加一个
带 MysqlDb 的测试就会把棘轮数抬起来。
"""

from scopes import tenant as sc_tenant
from support import codes_of, ctx_for, new_root

NAME = "tenant"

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

REG_MISSING = '{"platform": [], "tenant": [{"table": "sys_user", "reason": "登录身份"}]}'
REG_PLATFORM = '{"platform": [{"table": "sys_user", "reason": "算作平台资产的样本"}], "tenant": []}'

MODEL_NO_TENANT = """package user

type SysUser struct {
	Id       string `json:"id" gorm:"primaryKey"`
	Username string `json:"username"`
}

func (SysUser) TableName() string {
	return "sys_user"
}
"""

MODEL_WITH_TENANT = """package user

type SysUser struct {
	Id       string `json:"id" gorm:"primaryKey"`
	Username string `json:"username"`
	TenantId string `json:"tenantId" gorm:"column:tenant_id;default:default"`
}

func (SysUser) TableName() string {
	return "sys_user"
}
"""

BAD = '''package api

import "github.com/x-thooh/thooh-admin/pkg/mysql"

func List() {
	_ = mysql.MysqlDb().Find(nil)
	_ = mysql.MysqlDb().First(nil)
}
'''

GOOD = '''package api

import "context"

func List(ctx context.Context) {
	_ = tenant.DB(ctx)
}
'''

TEST_FILE = '''package api

import "github.com/x-thooh/thooh-admin/pkg/mysql"

func helper() {
	_ = mysql.MysqlDb()
}
'''


def codes_for(files):
    root = new_root(files)
    out = []
    sc_tenant.run(ctx_for(root), out)
    return codes_of(out)


def cases():
    return [
        ("TEN001", "登记的租户表，model 里没有 tenant_id",
         "TEN001" in codes_for({
             ".harness/specs/tenant-tables.json": REG_MISSING,
             "modules/sys/user/model.go": MODEL_NO_TENANT,
         })),
        ("TEN00a", "正对照：model 带 tenant_id 映射时不报",
         bool(codes_for({
             ".harness/specs/tenant-tables.json": REG_MISSING,
             "modules/sys/user/model.go": MODEL_WITH_TENANT,
         }))),
        ("TEN00b", "正对照：平台资产表不要求 tenant_id",
         bool(codes_for({
             ".harness/specs/tenant-tables.json": REG_PLATFORM,
             "modules/sys/user/model.go": MODEL_NO_TENANT,
         }))),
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
        ("TEN002", "app 下直调全局句柄（两处）",
         "TEN002" in codes_for({"app/admin/api/x.go": BAD})),
        ("TEN002", "modules 下直调全局句柄",
         "TEN002" in codes_for({"modules/sys/user/x.go": BAD})),
        ("TEN00n", "正对照：走 tenant.DB(ctx) 的代码不报",
         bool(codes_for({"app/admin/api/x.go": GOOD}))),
        ("TEN00m", "正对照：测试文件里的直调不报（不算棘轮）",
         bool(codes_for({"app/admin/api/x_test.go": TEST_FILE}))),
    ]
