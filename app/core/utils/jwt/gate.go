package jwt

import (
	"net/http"
	"strings"

	"github.com/x-thooh/thooh-admin/app/admin/model/constants"
	config2 "github.com/x-thooh/thooh-admin/common/config"
	"github.com/x-thooh/thooh-admin/pkg/cache/redisCache"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

// publicExact 是登录前必须可达的确切路径：登录三件套与前端预检。
// /index 是 web/admin 登录前打的（实测 4 处引用），挡住它就等于白屏。
var publicExact = []string{"/", "/old", "/protocol.html", "/index", "/login", "/logout", "/captchaImage",
	"/ctl/tenant/platform/login"}

// publicPrefix 是静态资源与免鉴权前缀。边界靠末尾的 "/" 或整段匹配把
// /staticx 这类误放行挡住。
var publicPrefix = []string{"/admin/", "/static/", "/profile/", "/favicon.ico", "/swagger/"}

// isPlatformPath 认控制面的路径前缀。平台运营只能打这些，租户 token 打不进来；
// 反过来平台 token 也打不进租户接口（见 Gate 里的分流）。
//
// 认的是整个 `/ctl/`，不是 `/ctl/tenant/platform/`——控制面的 List/Create 挂在
// `/ctl/tenant` 上，只认 platform 子路径时它们落进「租户接口」分支：租户用户的 token
// 能通过，而 List 用的是不按租户限定的句柄，于是任何一个租户用户都能列出全部租户、开户。
// 登录入口不必在这里排除：它在 publicExact 里，Gate 读到 isPublic 就放行了。
func isPlatformPath(path string) bool {
	return strings.HasPrefix(path, "/ctl/")
}

func isPublic(path string) bool {
	for _, p := range publicExact {
		if path == p {
			return true
		}
	}
	for _, p := range publicPrefix {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	// /admin、/static 这两个挂载点自身（不带斜杠）也要放行，否则前端拿不到入口页
	return path == "/admin" || path == "/static" || path == "/profile"
}

// isPageNavigation 认的是「浏览器地址栏刷新」这一类请求：GET + Accept: text/html +
// 没有命中任何注册路由（gin 的 FullPath() 为空），这种请求最终走 r.NoRoute 的 SPA 回落拿 index.html。
// 只看 Accept 是不够的——伪造一句 `Accept: text/html` 打已注册的 /sys/user 也算导航的话，
// 门就白装了；所以「没注册」这个条件必须一起成立。
func isPageNavigation(ctx *gin.Context) bool {
	if ctx.Request.Method != http.MethodGet {
		return false
	}
	if !strings.Contains(ctx.Request.Header.Get("Accept"), "text/html") {
		return false
	}
	return ctx.FullPath() == ""
}

// Gate 是全局鉴权门：默认要 token，公开面显式列出来。
// 反过来写（默认放开、逐个组挂鉴权）就是看板 T-27 的成因——新加一个模块自动不需要 token。
func Gate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if isPublic(ctx.Request.URL.Path) || isPageNavigation(ctx) {
			ctx.Next()
			return
		}
		tokenStr := ctx.Request.Header.Get(config2.HeaderSignToken)
		if len(tokenStr) < 1 {
			ctx.JSON(http.StatusOK, gin.H{
				"msg":  "令牌不能为空",
				"code": http.StatusUnauthorized,
			})
			ctx.Abort()
			return
		}
		token, err := VerifyToken(tokenStr)
		if err != nil {
			ctx.JSON(http.StatusOK, gin.H{
				"msg":  "认证失败",
				"code": http.StatusUnauthorized,
			})
			ctx.Abort()
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ctx.JSON(http.StatusOK, gin.H{"msg": "认证失败", "code": http.StatusUnauthorized})
			ctx.Abort()
			return
		}
		// 身份分类（T-68）：平台运营与租户用户是两类凭据，按路径前缀分流。
		// 缺 kind 的老 token 按租户处理——它们在 T-56 之后本来就已失效，这里只是兜底。
		kind, _ := claims["kind"].(string)
		if kind == "" {
			kind = KindTenant
		}
		if isPlatformPath(ctx.Request.URL.Path) {
			if kind != KindPlatform {
				ctx.JSON(http.StatusOK, gin.H{"msg": "认证失败", "code": http.StatusUnauthorized})
				ctx.Abort()
				return
			}
		} else {
			if kind != KindTenant {
				// 平台 token 打租户接口：它不需要、也不应该看到任何租户的业务数据
				ctx.JSON(http.StatusOK, gin.H{"msg": "认证失败", "code": http.StatusUnauthorized})
				ctx.Abort()
				return
			}
			// 租户比对（TEN009 / D-40 的裁决 B）：token 里的租户必须与请求解析出的一致。
			// 不一致按「无效凭证」处理而不是 403——跨租户的 token 本来就不该存在，
			// 提示「你属于别的租户」等于告诉攻击者这个 token 有效。
			claimTenant, _ := claims["tenant_id"].(string)
			reqTenant, okTenant := apptenant.FromContext(ctx.Request.Context())
			if !okTenant || claimTenant == "" || claimTenant != reqTenant {
				ctx.JSON(http.StatusOK, gin.H{"msg": "认证失败", "code": http.StatusUnauthorized})
				ctx.Abort()
				return
			}
		}
		uuid, _ := claims["uuid"].(string)
		loginUser, err := redisCache.NewRedisCache().Get(constants.LoginCacheKey + uuid)
		if len(loginUser) <= 0 || err != nil {
			ctx.JSON(http.StatusOK, gin.H{
				"msg":  "认证失败",
				"code": http.StatusUnauthorized,
			})
			ctx.Abort()
			return
		}
		// 此处已经通过了, 可以把Claims中的有效信息拿出来放入上下文使用
		ctx.Set("userId", claims["user_id"])
		ctx.Set("deptId", claims["dept_id"])
		ctx.Set("userName", claims["user_name"])
		ctx.Next()
	}
}
