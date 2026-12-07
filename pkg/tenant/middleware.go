package tenant

import "github.com/gin-gonic/gin"

// ContextKey 是放进 gin.Context 的键，给日志与排查用；数据层读的是 request 的 ctx，
// 不是这个键——两者分开是为了不让 gin 穿透到 model 层（矩阵 A2 的 LAY001）。
const ContextKey = "tenantId"

// Resolve 把请求所属的租户写进 request 的 ctx。
//
// 必须挂在 jwt.Gate **之前**：/login 是免鉴权路径，登录查询也要有租户可查，
// 否则「按租户查用户名」那条 SQL 永远拿不到 tid。
//
// 解析不出租户时落 Default（'default'），不是报错：存量数据全在默认租户里，
// 不带租户头的老客户端行为必须不变。归属错了由 T-56 的「token 租户 == 解析租户」
// 比对兜住，而不是在中间件里把请求打回去。
func Resolve() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := FromRequest(c)
		c.Request = c.Request.WithContext(WithContext(c.Request.Context(), id))
		c.Set(ContextKey, id)
		c.Next()
	}
}
