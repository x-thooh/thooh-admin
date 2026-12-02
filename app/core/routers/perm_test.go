package routers

import (
	"net/http"
	"testing"
)

// 这道门的价值全在「什么该拦、什么不该拦」这张表上，所以逐类钉住：
// 拦错方向任一边都出事——漏拦是越权（T-43），错拦是普通用户连头像都换不了。
func TestRequiredPerm(t *testing.T) {
	cases := []struct {
		name, method, path string
		wantPerm           string
		wantGuarded        bool
	}{
		{"新增用户按 edit 收口（dump 无 :add）", http.MethodPost, "/sys/user", "system:user:edit", true},
		{"改角色", http.MethodPut, "/sys/role", "system:role:edit", true},
		{"删用户按 remove", http.MethodDelete, "/sys/user/u1", "system:user:remove", true},
		{"旧命名空间的删用户", http.MethodDelete, "/system/user/1", "system:user:remove", true},
		{"旧命名空间的组织映射到 dept", http.MethodDelete, "/system/dept/1", "system:dept:remove", true},
		{"点名覆盖：重置口令", http.MethodPut, "/system/user/resetPwd", "system:user:password", true},

		{"读接口不管", http.MethodGet, "/sys/user", "", false},
		{"自助改资料不管", http.MethodPut, "/system/user/profile", "", false},
		{"换头像不管", http.MethodPost, "/system/user/profile/avatar", "", false},
		{"表外命名空间不管", http.MethodDelete, "/monitor/job/1", "", false},
		{"表外资源不管", http.MethodPut, "/sys/tool/x", "", false},
		{"路径段不足", http.MethodPost, "/sys", "", false},
	}
	for _, c := range cases {
		perm, guarded := requiredPerm(c.method, c.path)
		if guarded != c.wantGuarded || perm != c.wantPerm {
			t.Errorf("%s：requiredPerm(%s, %s) = (%q, %v)，要 (%q, %v)",
				c.name, c.method, c.path, perm, guarded, c.wantPerm, c.wantGuarded)
		}
	}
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
