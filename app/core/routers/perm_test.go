package routers

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 这道门的价值全在「什么该拦、什么不该拦」这张表上，所以逐类钉住：
// 拦错方向任一边都出事——漏拦是越权（T-43），错拦是普通用户连头像都换不了。
//
// T-47 之后规则在数据侧（`sys_api_rule`），所以这里分两层：
//  1. 匹配算法：给定规则集，method + 路径段怎么对上；
//  2. 种子数据：`cmd/migrate/sql/*.up.sql` 里那 75 行**真的**守住了下面这些路径。
//
// 只测第 1 层会漏掉「SQL 里少了一行」，那种漏是静默的。
func TestMatchRule(t *testing.T) {
	rules := []permRule{
		{http.MethodPost, "/sys/user", "system:user:edit"},
		{http.MethodPut, "/sys/user", "system:user:edit"},
		{http.MethodDelete, "/sys/user/:ids", "system:user:remove"},
		{http.MethodPut, "/system/user/resetPwd", "system:user:password"},
		{http.MethodDelete, "/system/dept/:deptId", "system:dept:remove"},
	}
	cases := []struct {
		name, method, path string
		wantPerm           string
		wantGuarded        bool
	}{
		{"新增用户按 edit 收口（dump 无 :add）", http.MethodPost, "/sys/user", "system:user:edit", true},
		{"删用户按 remove", http.MethodDelete, "/sys/user/u1", "system:user:remove", true},
		{"逗号分隔的批量删也吃同一个模式", http.MethodDelete, "/sys/user/u1,u2", "system:user:remove", true},
		{"旧命名空间的组织映射到 dept", http.MethodDelete, "/system/dept/1", "system:dept:remove", true},
		{"点名覆盖：重置口令", http.MethodPut, "/system/user/resetPwd", "system:user:password", true},

		{"读接口不管", http.MethodGet, "/sys/user", "", false},
		{"方法对不上不管（PUT 删用户不存在）", http.MethodPut, "/sys/user/u1", "", false},
		{"段数不同不吃邻近规则：/system/user 只有 edit", http.MethodPut, "/system/user/changeStatus", "", false},
		{"自助改资料不管", http.MethodPut, "/system/userprofile", "", false},
		{"换头像不管", http.MethodPost, "/system/userprofile/avatar", "", false},
		{"表外命名空间不管", http.MethodDelete, "/monitor/job/1", "", false},
		{"表外资源不管", http.MethodPut, "/sys/tool/x", "", false},
		{"路径段不足", http.MethodPost, "/sys", "", false},
		{"尾斜杠与不带等价", http.MethodPost, "/sys/user/", "system:user:edit", true},
	}
	for _, c := range cases {
		perm, guarded := matchRule(rules, c.method, c.path)
		if guarded != c.wantGuarded || perm != c.wantPerm {
			t.Errorf("%s：matchRule(%s, %s) = (%q, %v)，要 (%q, %v)",
				c.name, c.method, c.path, perm, guarded, c.wantPerm, c.wantGuarded)
		}
	}
}

// TestSeedRulesCoverTheMatrix 直接读迁移脚本里的种子行，确认下面这些路径真的被守住。
//
// 为什么读文件而不是查库：单测不该依赖一个起着的 MySQL；而「SQL 与代码的期望对不上」
// 正是最容易漂的地方——迁移脚本少一行，门就少守一条路由，而没有任何测试会红。
func TestSeedRulesCoverTheMatrix(t *testing.T) {
	rules := seedRules(t)
	if len(rules) == 0 {
		t.Fatal("迁移脚本里一条规则都没解析到：正则失效与「种子空了」长得一样")
	}
	must := []struct{ method, path, perm string }{
		{http.MethodPost, "/sys/user", "system:user:edit"},
		{http.MethodPut, "/sys/user", "system:user:edit"},
		{http.MethodDelete, "/sys/user/u1", "system:user:remove"},
		{http.MethodPost, "/sys/role", "system:role:edit"},
		{http.MethodDelete, "/sys/role/r1", "system:role:remove"},
		{http.MethodDelete, "/sys/org/o1", "system:dept:remove"},
		{http.MethodPut, "/sys/group", "system:group:edit"},
		{http.MethodDelete, "/sys/groupc/g1", "system:groupc:remove"},
		{http.MethodDelete, "/sys/menu/m1", "system:menu:remove"},
		{http.MethodDelete, "/sys/api/a1", "system:api:remove"},
		{http.MethodPut, "/sys/config", "system:config:edit"},
		{http.MethodDelete, "/sys/notice/n1", "system:notice:remove"},
		{http.MethodDelete, "/sys/post/p1", "system:post:remove"},
		{http.MethodDelete, "/system/user/1", "system:user:remove"},
		{http.MethodPut, "/system/user/resetPwd", "system:user:password"},
		{http.MethodDelete, "/system/dept/1", "system:dept:remove"},
		{http.MethodDelete, "/system/dict/data/d1", "system:dict:remove"},
	}
	for _, c := range must {
		perm, guarded := matchRule(rules, c.method, c.path)
		if !guarded || perm != c.perm {
			t.Errorf("种子规则漏了 %s %s：期望 %s，实得 (%q, %v)", c.method, c.path, c.perm, perm, guarded)
		}
	}
}

// seedRules 解析 `sys_api_rule` 的 up.sql，把 apiid 换成 perm（perm 从 dump 的 sys_api 行里读）。
func seedRules(t *testing.T) []permRule {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	up, err := filepath.Glob(filepath.Join(root, "cmd", "migrate", "sql", "*sys_api_rule.up.sql"))
	if err != nil || len(up) != 1 {
		t.Fatalf("找不到唯一的 sys_api_rule up.sql：%v（%d 个）", err, len(up))
	}
	dump, err := os.ReadFile(filepath.Join(root, "thooh-go.sql"))
	if err != nil {
		t.Fatalf("读不了 dump：%v", err)
	}
	permByID := map[int64]string{}
	for _, m := range regexp.MustCompile("INSERT INTO `sys_api` VALUES \\((\\d+),[^)]*?'([a-z]+:[a-z]+:[a-z]+)'").FindAllStringSubmatch(string(dump), -1) {
		id, _ := strconv.ParseInt(m[1], 10, 64)
		permByID[id] = m[2]
	}
	if len(permByID) == 0 {
		t.Fatal("dump 里没解析到任何 system:* 权限行：正则失效")
	}

	body, err := os.ReadFile(up[0])
	if err != nil {
		t.Fatalf("读不了 %s：%v", up[0], err)
	}
	rowRe := regexp.MustCompile(`INSERT INTO ` + "`sys_api_rule`" + ` VALUES \(\d+, (\d+), '(\w+)', '([^']+)'`)
	var rules []permRule
	for _, m := range rowRe.FindAllStringSubmatch(string(body), -1) {
		id, _ := strconv.ParseInt(m[1], 10, 64)
		perm, ok := permByID[id]
		if !ok {
			t.Fatalf("规则指向 apiid=%d，dump 里没有这条 sys_api：配错了", id)
		}
		rules = append(rules, permRule{Method: strings.ToUpper(m[2]), Path: m[3], Perm: perm})
	}
	return rules
}

// 通配必须认 *:*:*：admin 的权限是 GetMenuPermission 给的这一条，
// 不认它等于 admin 被自己的门锁在门外（T-43 的取舍点）。
func TestHasPerm(t *testing.T) {
	if !hasPerm([]string{"*:*:*"}, "system:user:edit") {
		t.Error("字面通配 *:*:* 必须放行任意权限")
	}
	if !hasPerm([]string{"system:user:edit", "system:role:edit"}, "system:user:edit") {
		t.Error("具名权限必须放行")
	}
	if hasPerm([]string{"system:user:query"}, "system:user:remove") {
		t.Error("只有 query 不能放行 remove")
	}
	if hasPerm(nil, "system:user:edit") {
		t.Error("空权限列表必须拒绝")
	}
}
