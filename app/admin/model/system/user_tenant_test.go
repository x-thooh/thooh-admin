package system

import (
	"os"
	"strings"
	"testing"
)

// 用户查询必须带租户限定。判据是源码文本而不是真库：仓库里没有 sqlite/sqlmock，
// 也没有 CI 可用的 MySQL，而这条缺陷的形态是「某处 SQL 忘了 tenant_id」——文本能判。
// 先例：app/core/routers/perm_test.go 也是直接读迁移脚本判权限映射。
func TestUserLookupsAreTenantScoped(t *testing.T) {
	src, err := os.ReadFile("sysUser.go")
	if err != nil {
		t.Fatalf("读不到 sysUser.go：%v", err)
	}
	body := string(src)

	// 这些列在单租户下唯一，在多租户下必然撞：查询里出现它们就必须先限定租户。
	for _, col := range []string{"username", "monum", "email"} {
		bare := `Where("` + col + ` = ?`
		if strings.Contains(body, bare) {
			t.Errorf("发现未限定租户的查询 %s：两个租户各自的同名用户会互相命中", bare)
		}
		scoped := `tenant_id = ? AND ` + col + ` = ?`
		if !strings.Contains(body, scoped) {
			t.Errorf("找不到限定租户的查询 %q：这一列要么没改，要么改成了别的形状", scoped)
		}
	}
}
