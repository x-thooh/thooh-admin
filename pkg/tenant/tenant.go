// Package tenant 解析「这个请求属于哪个租户」。
//
// 这一层只回答归属问题，不做隔离：真正的隔离策略（row / schema / db）与
// resolver 在 T-56。先把归属做对，是因为登录查询（按用户名找用户）必须先有它，
// 否则两个租户各有一个 admin 时，First() 拿到谁取决于主键顺序。
//
// 租户用**字符串码**而不是自增数字，理由是存量数据：sys_user 加列时默认值必须
// 让现有用户继续能登录。数字 0 会与「系统租户」（D-40，不可登录）撞车，而
// 'default' 这一档天然承接存量行与不带租户头的老客户端。
package tenant

import (
	"net"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	// Default 是没带租户信息时的归属。存量数据全部落在这里。
	Default = "default"
	// System 是平台自己的身份（定时任务等），不可登录、不可建用户。见 decisions D-40。
	System = "system"
	// Header 是显式指定租户的请求头。
	Header = "X-Tenant"
	// MaxLen 与 sys_user.tenant_id 的列宽一致，超长直接判非法。
	MaxLen = 32
)

// FromRequest 按固定优先级解析租户：请求头 → 子域 → Default。
//
// 非法值不报错，退回下一级：登录页不该因为一个坏头就 400。归属错了才是真问题，
// 而那一层由 Gate 的「token 租户 == 解析租户」比对兜住（T-56）。
func FromRequest(c *gin.Context) string {
	if c == nil {
		return Default
	}
	if id, ok := normalize(c.GetHeader(Header)); ok {
		return id
	}
	if id, ok := subdomain(c.Request.Host); ok {
		return id
	}
	return Default
}

// subdomain 只认三段以上的主机名：acme.example.com → acme。
//
// 两段的主机名（example.com）不取首段——否则「域名本身」会被当成租户码，
// 而那种部署恰恰是单租户。www 前缀同理跳过。IP 与 localhost 一律不认。
func subdomain(host string) (string, bool) {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" || net.ParseIP(host) != nil || host == "localhost" {
		return "", false
	}
	parts := strings.Split(host, ".")
	if len(parts) < 3 || parts[0] == "www" {
		return "", false
	}
	return normalize(parts[0])
}

// normalize 把候选值收成合法的租户码：小写、去空白、只允许 [a-z0-9-]。
func normalize(v string) (string, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" || len(v) > MaxLen {
		return "", false
	}
	for _, r := range v {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
		default:
			return "", false
		}
	}
	return v, true
}
