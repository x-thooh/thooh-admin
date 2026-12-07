package tenant

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/x-thooh/thooh-admin/common/config"
)

// 这条测的是 T-56 的停机条件：「两个租户各建一个用户，A 读不到 B」。
//
// 没有 THOOH_TEST_MYSQL 就 Skip——跳过的不是通过，输出里会写清楚。
// 真跑的方法（本机有 docker 时）：
//
//	docker run -d --rm --name thooh-t56-mysql -e MYSQL_ROOT_PASSWORD=... \
//	  -e MYSQL_DATABASE=thooh-go -p 13306:3306 mysql:8.0
//	docker exec -i thooh-t56-mysql mysql -uroot -p... thooh-go < thooh-go.sql
//	THOOH_TEST_MYSQL=13306 THOOH_TEST_MYSQL_PW=... go test ./pkg/tenant/ -run Row -v
func loadTestDB(t *testing.T) {
	t.Helper()
	port := os.Getenv("THOOH_TEST_MYSQL")
	pw := os.Getenv("THOOH_TEST_MYSQL_PW")
	if port == "" || pw == "" {
		t.Skip("没有 THOOH_TEST_MYSQL / THOOH_TEST_MYSQL_PW：这条用例没跑，不是通过")
	}
	file := filepath.Join(t.TempDir(), "config.yaml")
	text := "database:\n" +
		"  primary:\n" +
		"    host: 127.0.0.1\n" +
		"    port: \"" + port + "\"\n" +
		"    username: root\n" +
		"    password: " + pw + "\n" +
		"    dbname: thooh-go\n" +
		"  secondary:\n" +
		"    enabled: false\n" +
		"  max_idle_conn: 2\n" +
		"  max_open_conn: 4\n"
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatalf("写测试配置失败：%v", err)
	}
	config.InitAppConfig(file)
}

// 两个租户各建一个同名用户：登录查询、列表查询都必须只看到自己那个。
func TestRowIsolation(t *testing.T) {
	loadTestDB(t)

	base := Platform()
	// 自足：T-57 起策略层要求租户在 ctl_tenant 里，否则 DB(ctx) 直接返回错误。
	// 这条用例写在 T-57 之前，当时没有策略层——现在补上它需要的前置。
	for _, code := range []string{"acme", "globex"} {
		_ = base.Exec("delete from ctl_tenant where code = ?", code)
		if err := base.Exec(
			"insert into ctl_tenant (code,name,isolation,status,crtim) values (?,?,'row','active',NOW(6))",
			code, code+" 租户").Error; err != nil {
			t.Fatalf("建租户 %q 失败：%v", code, err)
		}
	}
	t.Cleanup(func() {
		_ = Platform().Exec("delete from ctl_tenant where code in ('acme','globex')").Error
	})
	// 自清理：这类用例要能反复跑，否则第二次就撞主键——而「第二次失败」看起来像回归
	if err := base.Exec("delete from sys_user where id like ?", "u-test-%").Error; err != nil {
		t.Fatalf("清理失败：%v", err)
	}
	t.Cleanup(func() {
		_ = Platform().Exec("delete from sys_user where id like ?", "u-test-%").Error
	})
	for _, code := range []string{"acme", "globex"} {
		if err := base.Exec(
			"insert into sys_user (id,username,name,avtag,tenant_id) values (?,?,?,?,?)",
			"u-test-"+code, "dupe", "同名用户", 1, code,
		).Error; err != nil {
			t.Fatalf("建 %s 的用户失败：%v", code, err)
		}
	}

	acme := WithContext(context.Background(), "acme")
	var rows []struct {
		Id       string
		TenantId string `gorm:"column:tenant_id"`
	}
	if err := DB(acme).Table("sys_user").Where("username = ?", "dupe").Find(&rows).Error; err != nil {
		t.Fatalf("按租户查失败：%v", err)
	}
	if len(rows) != 1 || rows[0].TenantId != "acme" {
		t.Fatalf("acme 看到了 %d 行（%v）：跨租户读发生了", len(rows), rows)
	}

	// 同一个用户名在另一个租户里也查得到，但拿到的是另一个 id——不是「查不到」，
	// 而是「查到的是自己那份」。这一条才是隔离的正确形态。
	globex := WithContext(context.Background(), "globex")
	if err := DB(globex).Table("sys_user").Where("username = ?", "dupe").Find(&rows).Error; err != nil {
		t.Fatalf("按租户查失败：%v", err)
	}
	if len(rows) != 1 || rows[0].TenantId != "globex" {
		t.Fatalf("globex 看到了 %d 行（%v）", len(rows), rows)
	}

	// 没有租户的 ctx 必须直接失败，不回落主库
	noTenant := DB(context.Background())
	if err := noTenant.Table("sys_user").Where("username = ?", "dupe").Find(&rows).Error; err == nil {
		t.Fatal("没有租户的 ctx 也查到了数据：回落主库就是越权")
	}
}
