package routers

import (
	"io/ioutil"
	"strings"

	"github.com/x-thooh/thooh-admin/app/admin"
	"github.com/x-thooh/thooh-admin/app/core/utils"
	error2 "github.com/x-thooh/thooh-admin/app/core/utils/error"
	"github.com/x-thooh/thooh-admin/app/core/utils/jwt"
	"github.com/x-thooh/thooh-admin/app/html"
	"github.com/x-thooh/thooh-admin/common/config"
	_ "github.com/x-thooh/thooh-admin/docs"
	"github.com/x-thooh/thooh-admin/pkg/logs"
	"github.com/x-thooh/thooh-admin/pkg/tenant"

	"github.com/gin-contrib/multitemplate"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Init 初始化
func Init() *gin.Engine {
	gin.SetMode(config.Server.RunMode)
	r := gin.New()

	// 如果URL的路径是固定的，那么重定向到配置的固定路径
	r.RedirectFixedPath = true

	r.Use(logs.Logger())
	r.Use(gin.Recovery())
	/*自定义错误*/
	r.Use(error2.Recover)

	// 设置信任网络 []string
	// nil 为不计算，避免性能消耗，上线应当设置
	_ = r.SetTrustedProxies(nil)

	r.Use(utils.Core())
	// 租户归属必须早于鉴权门：/login 是免鉴权路径，登录查询也要有租户可查。
	r.Use(tenant.Resolve())
	// 全局鉴权门：默认要 token，登录前需要可达的面在 gate.go 里显式列出。
	// 放在这里（而不是每个模块自己挂）是刻意的——新增模块不会自动变成免鉴权。
	r.Use(jwt.Gate())
	// 权限门必须紧跟 Gate：它读 Gate 放进上下文的 userId。只管高危写接口，
	// 覆盖面与取舍见 perm.go 与看板 T-43。
	r.Use(permGate())
	// 配额门挂在最后：前面的门已经把「没租户 / 没身份 / 没权限」挡掉了，
	// 到这里还没被拒的请求才该被计入用量。
	r.Use(quotaGate())
	r.HTMLRender = createRender()

	r.Static("/profile", "./static/images")
	r.Static("/admin", "./web/admin")
	r.Static("/static", "./web/mobile/static")
	r.Static("/favicon.ico", "./web/admin/favicon.ico")

	if config.Server.EnabledSwagger {
		r.GET("/swagger/*any", func(context *gin.Context) {
			ginSwagger.DisablingWrapHandler(swaggerFiles.Handler, "SWAGGER")(context)
		})
	}

	// 关键点【解决页面刷新404的问题】
	// 404 NotFound
	r.NoRoute(func(context *gin.Context) {
		accept := context.Request.Header.Get("Accept")
		flag := strings.Contains(accept, "text/html")
		if flag {
			content, err := ioutil.ReadFile("web/admin/index.html")
			if (err) != nil {
				context.Writer.WriteHeader(404)
				context.Writer.WriteString("Not Found")
				return
			}
			context.Writer.WriteHeader(200)
			context.Writer.Header().Add("Accept", "text/html")
			context.Writer.Write((content))
			context.Writer.Flush()
		}
	})

	// 加载多个APP的路由配置
	html.Routers(r)
	admin.Routers(r)

	return r
}

// 不同模板设置
func createRender() multitemplate.Renderer {
	p := multitemplate.NewRenderer()
	p.AddFromFiles("admin", "web/admin/index.html")
	p.AddFromFiles("mobile", "web/mobile/index.html")
	//p.AddFromFiles("mobile_old", "web/mobile_old/index.html")
	p.AddFromFiles("protocol", "web/template/protocol.tmpl")
	return p
}
