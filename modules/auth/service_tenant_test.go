package auth

import (
	"os"
	"strings"
	"testing"
)

// 登录与刷新令牌的两条查询必须带租户限定。判据是源码文本而不是真库：
// 仓库里没有 sqlite/sqlmock，也没有 CI 可用的 MySQL，而缺陷形态是
// 「某处 SQL 忘了 tenant_id」——文本能判，且改回去会立刻红。
func TestLoginLookupsAreTenantScoped(t *testing.T) {
	src, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("读不到 service.go：%v", err)
	}
	body := string(src)

	for _, col := range []string{"username", "id"} {
		bare := `Where("` + col + ` = ?`
		if strings.Contains(body, bare) {
			t.Errorf("发现未限定租户的查询 %s：跨租户会互相命中", bare)
		}
	}
	// findUser 按用户名、findUserById 按主键，两条都要有 tenant_id
	if got := strings.Count(body, "tenant_id = ?"); got != 2 {
		t.Fatalf("带租户限定的查询有 %d 条，期望 2 条（findUser / findUserById）", got)
	}
}
