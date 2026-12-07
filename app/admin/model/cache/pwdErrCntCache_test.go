package cache

import (
	"strings"
	"testing"
)

// 密码错误计数的键必须带租户。原来只有 username，A 租户连错 5 次会把
// B 租户的同名用户一起锁掉——跨租户的 DoS。
func TestPwdErrKeyIsTenantScoped(t *testing.T) {
	acme := pwdErrKey("acme", "admin")
	globex := pwdErrKey("globex", "admin")
	if acme == globex {
		t.Fatalf("两个租户的同名用户共用了同一个键：%q", acme)
	}
	if again := pwdErrKey("acme", "admin"); again != acme {
		t.Fatalf("同一个输入产生了不同的键：%q 与 %q", acme, again)
	}
	for _, part := range []string{"acme", "admin"} {
		if !strings.Contains(acme, part) {
			t.Fatalf("键 %q 里看不到 %q，排查时对不上人", acme, part)
		}
	}
	// 租户码经 pkg/tenant.normalize 只允许 [a-z0-9-]，不含冒号，
	// 所以 "a:b" + "c" 与 "a" + "b:c" 这类拼接歧义不可能由请求构造出来。
	if !strings.Contains(acme, "acme:") {
		t.Fatalf("键 %q 里租户与用户名之间没有分隔符", acme)
	}
}
