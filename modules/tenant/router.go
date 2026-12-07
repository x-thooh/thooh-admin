package tenant

import (
	"github.com/gin-gonic/gin"
)

// Init 挂控制面路由。开户是平台运营的动作，租户自己看不到这张表——
// 真正的边界在 T-68（平台运营身份独立），这里先把入口留出来。
func Init(e *gin.Engine) {
	g := e.Group("ctl/tenant")
	{
		g.GET("", List)
		g.POST("", Create)
		// 平台运营登录：免鉴权路径，在 gate.go 的 publicExact 里
		g.POST("platform/login", PlatformLogin)
	}
}
