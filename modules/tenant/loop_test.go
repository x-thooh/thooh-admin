package tenant

import (
	"context"
	"testing"

	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// 开户 → 登录 → 被认作超管：完整闭环。
//
// 前三条用例各验一段（开户有行、有 owner_id、有口令散列），但没人验过
// 「这三段连起来能不能用」。这条走的是用户真正会走的那条路。
func TestProvisionedAdminCanLogInAndOwn(t *testing.T) {
	loadTestDB(t)
	base := apptenant.Platform()
	_ = base.Exec("delete from ctl_tenant where code = 'loop'")
	t.Cleanup(func() {
		for _, q := range []string{
			"delete from sys_role_api where tenant_id = 'loop'",
			"delete from sys_role_actor where tenant_id = 'loop'",
			"delete from sys_post_actor where tenant_id = 'loop'",
			"delete from sys_role where tenant_id = 'loop'",
			"delete from sys_user where tenant_id = 'loop'",
			"delete from sys_actor where tenant_id = 'loop'",
			"delete from sys_post where tenant_id = 'loop'",
			"delete from sys_org where tenant_id = 'loop'",
			"delete from tool_dict_data where tenant_id = 'loop'",
			"delete from tool_dict where tenant_id = 'loop'",
			"delete from sys_config where tenant_id = 'loop'",
			"delete from ctl_tenant where code = 'loop'",
		} {
			_ = apptenant.Platform().Exec(q).Error
		}
	})

	ten := CtlTenant{Code: "loop", Name: "闭环探针", Isolation: IsolationRow, Status: StatusActive}
	if err := base.Create(&ten).Error; err != nil {
		t.Fatalf("建租户失败：%v", err)
	}
	if err := Provision(context.Background(), ten); err != nil {
		t.Fatalf("开户失败：%v", err)
	}

	ctx := apptenant.WithContext(context.Background(), "loop")

	// ① 登录：按租户查到 admin，口令能验过
	var u struct {
		Id       string
		Password string
	}
	if err := apptenant.DB(ctx).Raw(
		"select id, coalesce(password,'') as password from sys_user where tenant_id = ? and username = ? and avtag = 1",
		"loop", "admin").Scan(&u).Error; err != nil {
		t.Fatalf("查超管失败：%v", err)
	}
	if u.Id == "" {
		t.Fatal("开户后查不到 admin：这个租户登不进去")
	}
	ok := false
	for _, pwd := range []string{"123456", "admin123"} {
		if utils2.PasswordVerify(pwd, u.Password) {
			ok = true
			break
		}
	}
	if !ok {
		t.Fatalf("admin 的口令验不过（散列长度 %d）", len(u.Password))
	}

	// ② 被认作超管：ctl_tenant.owner_id 指向他
	var owner string
	if err := base.Raw("select coalesce(owner_id,'') from ctl_tenant where code = 'loop'").Scan(&owner).Error; err != nil {
		t.Fatalf("查 owner_id 失败：%v", err)
	}
	if owner != u.Id {
		t.Fatalf("owner_id=%q 而超管是 %q：开户建的人和登记的超管不是同一个", owner, u.Id)
	}

	// ③ 他有全量授权：sys_role_api 里的行数与 sys_api 一致
	var granted, total int64
	_ = base.Raw("select count(*) from sys_role_api where tenant_id = 'loop'").Scan(&granted).Error
	_ = base.Raw("select count(*) from sys_api").Scan(&total).Error
	if total == 0 {
		t.Fatal("sys_api 是空的：授权无从谈起（dump 里应有 73 行）")
	}
	if granted != total {
		t.Fatalf("超管授权 %d 条，而 sys_api 有 %d 条：不是全量授权", granted, total)
	}
}
