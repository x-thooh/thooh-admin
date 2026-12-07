package tenant

import (
	"context"
	"strings"
	"testing"

	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"

	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// T-56 的停机条件：开户之后那个租户能用——有超管、有组织、有角色、有授权。
func TestProvisionCreatesUsableTenant(t *testing.T) {
	loadTestDB(t)
	base := apptenant.Platform()
	_ = base.Exec("delete from ctl_tenant where code = 'p56'")
	t.Cleanup(func() {
		for _, q := range []string{
			"delete from sys_role_api where tenant_id = 'p56'",
			"delete from sys_role_actor where tenant_id = 'p56'",
			"delete from sys_post_actor where tenant_id = 'p56'",
			"delete from sys_role where tenant_id = 'p56'",
			"delete from sys_user where tenant_id = 'p56'",
			"delete from sys_actor where tenant_id = 'p56'",
			"delete from sys_post where tenant_id = 'p56'",
			"delete from sys_org where tenant_id = 'p56'",
			"delete from tool_dict_data where tenant_id = 'p56'",
			"delete from tool_dict where tenant_id = 'p56'",
			"delete from sys_config where tenant_id = 'p56'",
			"delete from ctl_tenant where code = 'p56'",
		} {
			_ = base.Exec(q).Error
		}
	})

	ten := CtlTenant{Code: "p56", Name: "开户探针", Isolation: IsolationRow, Status: StatusActive}
	if err := base.Create(&ten).Error; err != nil {
		t.Fatalf("建租户行失败：%v", err)
	}
	if err := Provision(context.Background(), ten); err != nil {
		t.Fatalf("开户失败：%v", err)
	}

	ctx := apptenant.WithContext(context.Background(), "p56")
	checks := []struct{ what, sql string }{
		{"超管用户", "select count(*) from sys_user where tenant_id = 'p56' and username = 'admin'"},
		{"根组织", "select count(*) from sys_org where tenant_id = 'p56'"},
		{"岗位", "select count(*) from sys_post where tenant_id = 'p56'"},
		{"参与者", "select count(*) from sys_actor where tenant_id = 'p56'"},
		{"角色", "select count(*) from sys_role where tenant_id = 'p56'"},
		{"角色绑参与者", "select count(*) from sys_role_actor where tenant_id = 'p56'"},
		{"岗位绑参与者", "select count(*) from sys_post_actor where tenant_id = 'p56'"},
		{"超管授权", "select count(*) from sys_role_api where tenant_id = 'p56'"},
	}
	for _, c := range checks {
		var n int64
		if err := base.Raw(c.sql).Scan(&n).Error; err != nil {
			t.Fatalf("%s 查询失败：%v", c.what, err)
		}
		if n == 0 {
			t.Errorf("%s 是 0 行：开户没把这个租户开成能用的样子", c.what)
		}
	}

	// 超管要登记到控制面：IsTenantOwner 读的就是这一列，不写它，
	// 新租户的 admin 在系统眼里不是超管——「开户成功但什么都干不了」。
	var owner string
	if err := base.Raw("select coalesce(owner_id,'') from ctl_tenant where code = 'p56'").Scan(&owner).Error; err != nil {
		t.Fatalf("查 owner_id 失败：%v", err)
	}
	if owner != "u-p56" {
		t.Errorf("ctl_tenant.owner_id 是 %q，期望 u-p56：开户没登记超管", owner)
	}

	// 字典与配置要跟着开户走：不复制的话新租户每个下拉都是空的（tool_dict_data 空），
	// 验证码开关这类配置也读不到值——现象是「能登录，但界面上所有下拉都是空白」。
	for _, c := range []struct{ what, sql string }{
		{"字典分类", "select count(*) from tool_dict where tenant_id = 'p56'"},
		{"字典数据", "select count(*) from tool_dict_data where tenant_id = 'p56'"},
		{"配置", "select count(*) from sys_config where tenant_id = 'p56'"},
	} {
		var got, want int64
		_ = base.Raw(c.sql).Scan(&got).Error
		_ = base.Raw(strings.Replace(c.sql, "'p56'", "'default'", 1)).Scan(&want).Error
		if got != want || want == 0 {
			t.Errorf("%s：新租户 %d 行、默认租户 %d 行——开户没把种子复制过去", c.what, got, want)
		}
	}

	// 超管必须能真的登进来：开户建了用户却没有口令散列的话，
	// PasswordVerify 永远 false——「开户成功，谁都登不进去」。
	var hash string
	if err := base.Raw("select coalesce(password,'') from sys_user where tenant_id = 'p56' and username = 'admin'").
		Scan(&hash).Error; err != nil {
		t.Fatalf("查口令失败：%v", err)
	}
	if hash == "" {
		t.Fatal("开户建的超管没有口令散列：这个租户谁都登不进去")
	}
	ok := false
	for _, pwd := range []string{"123456", "admin123"} {
		if utils2.PasswordVerify(pwd, hash) {
			ok = true
			break
		}
	}
	if !ok {
		t.Fatal("超管的口令散列对不上任何候选初始口令")
	}

	// 幂等：再开一次不该多出行
	var before int64
	_ = base.Raw("select count(*) from sys_role where tenant_id = 'p56'").Scan(&before).Error
	if err := Provision(ctx, ten); err != nil {
		t.Fatalf("第二次开户失败：%v", err)
	}
	var after int64
	_ = base.Raw("select count(*) from sys_role where tenant_id = 'p56'").Scan(&after).Error
	if after != before {
		t.Fatalf("重复开户产生了新角色：%d → %d", before, after)
	}
}
