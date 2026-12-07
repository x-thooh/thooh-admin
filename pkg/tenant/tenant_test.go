package tenant

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// req 造一个只带 Host 与可选租户头的上下文。
func req(t *testing.T, host, header string) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/auth/login", nil)
	c.Request.Host = host
	if header != "" {
		c.Request.Header.Set(Header, header)
	}
	return c
}

func TestFromRequest(t *testing.T) {
	cases := []struct {
		name   string
		host   string
		header string
		want   string
	}{
		{"请求头优先于子域", "acme.example.com", "globex", "globex"},
		{"只有请求头", "127.0.0.1:8080", "acme", "acme"},
		{"三段主机名取首段", "acme.example.com", "", "acme"},
		{"www 跳过", "www.example.com", "", Default},
		{"两段主机名不取首段", "example.com", "", Default},
		{"IP 不认", "10.0.0.7", "", Default},
		{"localhost 不认", "localhost", "", Default},
		{"带端口的主机名照常解析", "acme.example.com:8080", "", "acme"},
		{"尾部点号不影响", "acme.example.com.", "", "acme"},
		{"全大写收成小写", "ACME.example.com", "", "acme"},
		{"非法请求头退回子域", "acme.example.com", "bad_tenant!", "acme"},
		{"超长请求头非法", "example.com", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Default},
		{"空请求头与空主机名", "", "", Default},
		{"下划线非法（列宽内）", "example.com", "a_b", Default},
		{"数字与连字符合法", "example.com", "t-01", "t-01"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := FromRequest(req(t, c.host, c.header)); got != c.want {
				t.Fatalf("FromRequest(host=%q, header=%q) = %q，期望 %q", c.host, c.header, got, c.want)
			}
		})
	}
}

// 系统租户与默认租户必须是两个不同的码：合成一个的话「定时任务」与
// 「没带租户头的老客户端」就分不开了。
func TestConstants(t *testing.T) {
	if Default == System {
		t.Fatalf("Default 与 System 不能是同一个值（都是 %q）", Default)
	}
	if len(Default) > MaxLen || len(System) > MaxLen {
		t.Fatalf("常量长度超过列宽 %d", MaxLen)
	}
}
