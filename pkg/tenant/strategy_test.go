package tenant

import (
	"context"
	"os"
	"testing"
)

// 三种隔离策略各 CRUD 一遍（T-57 的停机条件）。
//
// 前置（环境准备，不在用例里做）：库里已有 default（row）以及两个额外的库——
// schema 策略的库名就是租户码（s57），db 策略用 thooh_d57。两个库由用例自己建，
// 只复制它需要的那张表——不依赖「有人提前建好库」，那种依赖换台机器就会变成「未知数据库」。
// 没有 THOOH_TEST_MYSQL 就 Skip，跳过的不是通过。loadTestDB 与 resolver_test.go 共用。
func TestThreeIsolationStrategies(t *testing.T) {
	loadTestDB(t)
	ctx := context.Background()
	base := Platform()

	// 三个租户：default 在种子里（row）；另两个由用例自建自清。
	// 用 s57/d57 而不是 acme/globex：策略缓存（metas，30s TTL）按租户码缓存，
	// 同进程里的另一个用例用过 acme，会把 row 的那份缓存下来。
	if err := base.Exec("delete from ctl_tenant where code in ('s57','d57')").Error; err != nil {
		t.Fatalf("清理租户失败：%v", err)
	}
	t.Cleanup(func() {
		_ = Platform().Exec("delete from ctl_tenant where code in ('s57','d57')").Error
	})
	if err := base.Exec(
		"insert into ctl_tenant (code,name,isolation,status,crtim) values ('s57','schema 探针','schema','active',NOW(6))").Error; err != nil {
		t.Fatalf("建 schema 探针租户失败：%v", err)
	}
	dsn := "root:" + os.Getenv("THOOH_TEST_MYSQL_PW") + "@tcp(127.0.0.1:" + os.Getenv("THOOH_TEST_MYSQL") +
		")/thooh_d57?charset=utf8mb4&parseTime=True&loc=Local"
	if err := base.Exec(
		"insert into ctl_tenant (code,name,isolation,status,dsn,crtim) values ('d57','db 探针','db','active',?,NOW(6))",
		dsn).Error; err != nil {
		t.Fatalf("建 db 探针租户失败：%v", err)
	}

	// 两个额外的库由用例自己建：依赖「有人提前建好库」的测试，在换一台机器时
	// 会以「未知数据库」的样子失败，看起来像代码坏了。
	for _, db := range []string{"s57", "thooh_d57"} {
		_ = base.Exec("create database if not exists `" + db + "`").Error
		_ = base.Exec("create table if not exists `" + db + "`.sys_user like `thooh-go`.sys_user").Error
	}
	t.Cleanup(func() {
		for _, db := range []string{"s57", "thooh_d57"} {
			_ = Platform().Exec("drop database if exists `" + db + "`").Error
		}
	})

	cases := []struct {
		code  string
		want  string // SELECT DATABASE() 期望值
		label string
	}{
		{"default", "thooh-go", "row 共享库加 tenant_id"},
		{"s57", "s57", "schema 同实例换库名"},
		{"d57", "thooh_d57", "db 独立库"},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			db, err := ForTenant(ctx, c.code)
			if err != nil {
				t.Fatalf("拿池失败：%v", err)
			}
			var got string
			if err := db.Raw("select database()").Scan(&got).Error; err != nil {
				t.Fatalf("连不上：%v", err)
			}
			if got != c.want {
				t.Fatalf("池指向 %q，期望 %q", got, c.want)
			}

			id := "u-t57-" + c.code
			if err := db.Exec("delete from sys_user where id = ?", id).Error; err != nil {
				t.Fatalf("清场失败：%v", err)
			}
			// tenant_id 显式给：row 策略靠它隔离，schema/db 靠库名隔离，两套都要正确
			if err := db.Exec(
				"insert into sys_user (id,username,name,avtag,tenant_id) values (?,?,?,?,?)",
				id, "probe-"+c.code, "探针", 1, c.code).Error; err != nil {
				t.Fatalf("写入失败：%v", err)
			}
			var n int64
			if err := db.Table("sys_user").Where("id = ?", id).Count(&n).Error; err != nil || n != 1 {
				t.Fatalf("读回 %d 行（err=%v）", n, err)
			}
			if err := db.Exec("delete from sys_user where id = ?", id).Error; err != nil {
				t.Fatalf("删除失败：%v", err)
			}
		})
	}
}
