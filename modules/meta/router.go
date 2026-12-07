package meta

import "github.com/gin-gonic/gin"

// 一个路由前缀服务所有元数据资源：`/meta/<resource>` 里的 resource 就是 tool_form 的 name。
//
// 走的是全局那条链（tenant.Resolve → jwt.Gate → permGate），没有自己的旁路——
// 元数据资源与手写模块在鉴权与租户隔离上没有任何区别。
func Init(e *gin.Engine) {
	g := e.Group("meta")
	{
		g.GET(":resource", List)
		g.POST(":resource", Create)
		g.GET(":resource/:id", Get)
		g.PUT(":resource/:id", Update)
		g.DELETE(":resource/:id", Delete)
	}
}
