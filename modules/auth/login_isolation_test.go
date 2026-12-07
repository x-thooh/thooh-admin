package auth

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/common/config"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// T-65 的停机条件：**同用户名**在两个租户里各自登录成功，且拿到的是各自的用户。
//
// 之前只有源码文本判据（「SQL 里有没有 tenant_id」），那是必要条件不是充分条件。
// 这条走真实的 findUser/findUserById，两个租户各插一个 admin，断言互相拿不到对方。
func loadTestDB(t *testing.T) {
	t.Helper()
	port := os.Getenv("THOOH_TEST_MYSQL")
	pw := os.Getenv("THOOH_TEST_MYSQL_PW")
	if port == "" || pw == "" {
		t.Skip("没有 THOOH_TEST_MYSQL / THOOH_TEST_MYSQL_PW：这条用例没跑，不是通过")
	}
	file := filepath.Join(t.TempDir(), "config.yaml")
	text := "database:\n  primary:\n    host: 127.0.0.1\n    port: \"" + port + "\"\n" +
		"    username: root\n    password: " + pw + "\n    dbname: thooh-go\n" +
		"  secondary:\n    enabled: false\n  max_idle_conn: 2\n  max_open_conn: 4\n"
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatalf("写测试配置失败：%v", err)
	}
	config.InitAppConfig(file)
}

func TestSameUsernameTwoTenants(t *testing.T) {
	loadTestDB(t)
	base := apptenant.Platform()

	hash, err := utils2.PasswordHash("shared-pwd")
	if err != nil {
		t.Fatalf("散列失败：%v", err)
	}

	type tc struct{ code, uid string }
	tenants := []tc{{"iso-a", "u-iso-a"}, {"iso-b", "u-iso-b"}}

	for _, x := range tenants {
		_ = base.Exec("delete from ctl_tenant where code = ?", x.code)
		_ = base.Exec("delete from sys_user where tenant_id = ?", x.code)
		if err := base.Exec(
			"insert into ctl_tenant (code,name,isolation,status,crtim) values (?,?,'row','active',NOW(6))",
			x.code, x.code).Error; err != nil {
			t.Fatalf("建租户 %q 失败：%v", x.code, err)
		}
		if err := base.Exec(
			"insert into sys_user (id,username,name,avtag,password,tenant_id) values (?,?,?,?,?,?)",
			x.uid, "admin", "同名管理员", 1, hash, x.code).Error; err != nil {
			t.Fatalf("建 %q 的用户失败：%v", x.code, err)
		}
	}
	t.Cleanup(func() {
		for _, x := range tenants {
			_ = apptenant.Platform().Exec("delete from sys_user where tenant_id = ?", x.code).Error
			_ = apptenant.Platform().Exec("delete from ctl_tenant where code = ?", x.code).Error
		}
	})

	// 两个租户各用自己的 ctx 走真实登录查询
	for _, x := range tenants {
		ctx := apptenant.WithContext(context.Background(), x.code)
		u, err := findUser(ctx, "admin")
		if err != nil {
			t.Fatalf("租户 %q 登录查询失败：%v", x.code, err)
		}
		if u.Id != x.uid {
			t.Fatalf("租户 %q 拿到的是用户 %q，期望 %q：同名用户串号了", x.code, u.Id, x.uid)
		}
		if !utils2.PasswordVerify("shared-pwd", u.Password) {
			t.Fatalf("租户 %q 的口令校验失败", x.code)
		}
		// 按 id 刷新 token 的路径也要隔离
		u2, err := findUserById(ctx, x.uid)
		if err != nil {
			t.Fatalf("租户 %q 按 id 查失败：%v", x.code, err)
		}
		if u2.TenantId != x.code {
			t.Fatalf("租户 %q 按 id 查到 tenant_id=%q", x.code, u2.TenantId)
		}
		// 拿对方 id 查必须查不到——那才是「互不可见」
		other := "u-iso-b"
		if x.code == "iso-b" {
			other = "u-iso-a"
		}
		if _, err := findUserById(ctx, other); err == nil {
			t.Fatalf("租户 %q 用对方 id %q 查到了人：跨租户可读", x.code, other)
		}
	}
}
