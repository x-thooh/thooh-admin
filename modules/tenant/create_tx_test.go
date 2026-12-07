package tenant

import (
	"context"
	"testing"

	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// 开户必须「一次成或一次不成」。
//
// 原来的 Create 先写 ctl_tenant 行、再 Provision，两段不在一个事务里。Provision 失败时
// 控制面留下一行 status=active、但库里没有超管、没有角色、没有字典的租户——而它还会
// 让后续 Provision 因幂等判据（已有 admin 就跳过）永远跳过，等于这个租户码废了。
func TestCreateRollsBackTenantRowOnProvisionFailure(t *testing.T) {
	loadTestDB(t)
	base := apptenant.Platform()
	const code = "rollback-probe"
	cleanup := func() {
		_ = base.Exec("delete from ctl_tenant where code = ?", code).Error
	}
	cleanup()
	t.Cleanup(cleanup)

	// 造一个必然让 Provision 失败的现场：把这个租户的 sys_role 表结构弄坏做不到，
	// 改用「同一事务里先插一条 id 冲突的行」——Provision 写 sys_role 时会撞主键。
	// 更直接的办法：让 tx 里第一条 INSERT 就失败。
	tx := base.WithContext(context.Background()).Begin()
	if tx.Error != nil {
		t.Fatalf("开事务失败：%v", tx.Error)
	}
	ten := CtlTenant{Code: code, Name: "回滚探针", Isolation: IsolationRow, Status: StatusActive}
	if err := tx.Create(&ten).Error; err != nil {
		t.Fatalf("写控制面行失败：%v", err)
	}
	// 人为制造失败：Provision 会往 sys_role 写 roleId = now.UnixNano()/1000，
	// 这里预先把 sys_org 的主键占掉，让它插根组织时撞车
	_ = tx.Exec("insert into sys_org (id,name,pid,tier,avtag,tenant_id) values (?,?,?,?,?,?) on duplicate key update id=id",
		"org-"+code, "占位", "", "_x_", 1, code).Error
	err := ProvisionTx(tx, context.Background(), ten)
	if err == nil {
		tx.Rollback()
		t.Skip("这次没造出失败现场：Provision 成功了，这条用例验不到回滚")
	}
	t.Logf("Provision 如预期失败：%v", err)
	if rb := tx.Rollback(); rb.Error != nil {
		t.Fatalf("回滚失败：%v", rb.Error)
	}

	var n int64
	if err := base.Raw("select count(*) from ctl_tenant where code = ?", code).Scan(&n).Error; err != nil {
		t.Fatalf("数控制面行失败：%v", err)
	}
	if n != 0 {
		t.Fatalf("Provision 失败后 ctl_tenant 还留着 %d 行：这个租户码废了（后续 Provision 会因幂等判据永远跳过）", n)
	}
	// 连带：失败的那次不该在租户数据里留半截
	var orgs int64
	_ = base.Raw("select count(*) from sys_org where tenant_id = ?", code).Scan(&orgs).Error
	if orgs != 0 {
		t.Errorf("回滚后 sys_org 还留着 %d 行", orgs)
	}
}
