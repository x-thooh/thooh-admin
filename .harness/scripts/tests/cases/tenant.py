"""tenant：数据面的租户隔离——表有列、查询有索引、句柄带租户。

夹具是最小的假仓库：登记表用 JSON 造，model 用两段 Go 源码造，
索引检查读一份假 dump。正对照与违规样本成对。
"""

from scopes import tenant as sc_tenant
from support import codes_of, ctx_for, new_root

NAME = "tenant"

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

DUMP_NO_INDEX = """CREATE TABLE `sys_user`  (
  `id` varchar(36) NOT NULL,
  `username` varchar(32) NULL DEFAULT NULL,
  `tenant_id` varchar(32) NOT NULL DEFAULT 'default',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4;
"""

DUMP_NARROW_TENANT = """CREATE TABLE `sys_user`  (
  `id` varchar(36) NOT NULL,
  `tenant_id` varchar(8) NOT NULL DEFAULT 'default',
  INDEX `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4;
"""

DUMP_WITH_INDEX = """CREATE TABLE `sys_user`  (
  `id` varchar(36) NOT NULL,
  `tenant_id` varchar(32) NOT NULL DEFAULT 'default',
  INDEX `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4;
"""

USAGE_DELETE = """package tenant

func purge(db any) {
	_ = `delete from ctl_usage where tenant_code = 'x'`
}
"""

USAGE_INSERT = """package tenant

func record(db any) {
	_ = `insert into ctl_usage (id,tenant_code,kind,amount) values (?,?,?,?)`
}
"""

BAD = '''package api

import "github.com/x-thooh/thooh-admin/pkg/mysql"

func List() {
	_ = mysql.MysqlDb().Find(nil)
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
        ("TEN011", "租户表有列但没有 tenant_id 打头的索引",
         "TEN011" in codes_for({
             ".harness/specs/tenant-tables.json": REG_MISSING,
             "modules/sys/user/model.go": MODEL_WITH_TENANT,
             "thooh-go.sql": DUMP_NO_INDEX,
         })),
        ("TEN00h", "正对照：有 tenant_id 打头的索引时不报",
         bool(codes_for({
             ".harness/specs/tenant-tables.json": REG_MISSING,
             "modules/sys/user/model.go": MODEL_WITH_TENANT,
             "thooh-go.sql": DUMP_WITH_INDEX,
         }))),
        ("TEN012", "对 ctl_usage 发 DELETE：改历史",
         "TEN012" in codes_for({"modules/tenant/q.go": USAGE_DELETE})),
        ("TEN00j", "正对照：只 INSERT 用量",
         bool(codes_for({"modules/tenant/q.go": USAGE_INSERT}))),
        ("TEN004", "tenant_id 列宽与 MaxLen 不一致",
         "TEN004" in codes_for({
             ".harness/specs/tenant-tables.json": REG_MISSING,
             "modules/sys/user/model.go": MODEL_WITH_TENANT,
             "thooh-go.sql": DUMP_NARROW_TENANT,
         })),
        ("TEN00k", "正对照：列宽是 varchar(32)",
         bool(codes_for({
             ".harness/specs/tenant-tables.json": REG_MISSING,
             "modules/sys/user/model.go": MODEL_WITH_TENANT,
             "thooh-go.sql": DUMP_WITH_INDEX,
         }))),
        ("TEN002", "直调全局句柄",
         "TEN002" in codes_for({"app/admin/api/x.go": BAD})),
        ("TEN00n", "正对照：走 tenant.DB(ctx) 的代码不报",
         bool(codes_for({"app/admin/api/x.go": GOOD}))),
        ("TEN00m", "正对照：测试文件里的直调不报（不算棘轮）",
         bool(codes_for({"app/admin/api/x_test.go": TEST_FILE}))),
    ]
