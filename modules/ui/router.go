package ui

import "github.com/gin-gonic/gin"

// 契约接口走全局中间件链：租户解析 → 鉴权 → 权限门。
// 前端源码不在本仓（矩阵 B1），所以本仓能给的只有「形状」——这正是 D-37 的边界。
func Init(e *gin.Engine) {
	g := e.Group("api/ui")
	{
		g.GET("schema", ListResources)
		g.GET("schema/:resource", GetSchema)
	}
}
