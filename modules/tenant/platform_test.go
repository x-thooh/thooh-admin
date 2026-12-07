package tenant

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/common/config"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// 这条测 T-68 的两件事：平台运营能从自己的表里查到，且本租户的超管由
// ctl_tenant.owner_id 决定，不是某个硬编码的 id。
//
// 没有 THOOH_TEST_MYSQL 就 Skip——跳过的不是通过。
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

func TestPlatformUserAndOwner(t *testing.T) {
	loadTestDB(t)
	ctx := context.Background()
	db := apptenant.Platform()

	// 造一个平台运营账号，自清理
	hash, err := utils2.PasswordHash("platform-secret")
	if err != nil {
		t.Fatalf("散列失败：%v", err)
	}
	id := uuid.New().String()
	if err := db.Exec("delete from ctl_platform_user where username = ?", "ops-test").Error; err != nil {
		t.Fatalf("清理失败：%v", err)
	}
	t.Cleanup(func() { _ = db.Exec("delete from ctl_platform_user where username = ?", "ops-test").Error })
	if err := db.Exec(
		"insert into ctl_platform_user (id,username,password,status,crtim) values (?,?,?,?,NOW(6))",
		id, "ops-test", hash, "active").Error; err != nil {
		t.Fatalf("建平台运营失败：%v", err)
	}

	u, err := FindPlatformUser(ctx, "ops-test")
	if err != nil {
		t.Fatalf("查平台运营失败：%v", err)
	}
	if u.Username != "ops-test" {
		t.Fatalf("查到的是 %q", u.Username)
	}
	if !utils2.PasswordVerify("platform-secret", u.Password) {
		t.Fatal("口令校验失败：平台运营登不进来")
	}

	// 平台运营不在 sys_user 里：这一条是「看不到租户业务数据」的结构性保证
	var n int64
	if err := db.Table("sys_user").Where("id = ?", u.Id).Count(&n).Error; err != nil {
		t.Fatalf("查 sys_user 失败：%v", err)
	}
	if n != 0 {
		t.Fatalf("平台运营 id 在 sys_user 里出现了 %d 次：两套身份混在一起了", n)
	}

	// 超管判据来自表
	owner, err := OwnerID(ctx, "default")
	if err != nil {
		t.Fatalf("查超管失败：%v", err)
	}
	if owner == "" {
		t.Fatal("ctl_tenant.owner_id 是空的：超管判据没有来源")
	}
	if got, _ := OwnerID(ctx, "system"); got != "" {
		t.Fatalf("系统租户不该有超管，却有 %q", got)
	}
}
