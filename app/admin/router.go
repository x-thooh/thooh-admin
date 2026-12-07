package admin

import (
	_ "github.com/x-thooh/thooh-admin/admin/demo/single/cate"
	_ "github.com/x-thooh/thooh-admin/admin/demo/single/main"
	api "github.com/x-thooh/thooh-admin/app/admin/api/system"
	"github.com/x-thooh/thooh-admin/app/admin/router/monitor"
	"github.com/x-thooh/thooh-admin/app/admin/router/system"
	"github.com/x-thooh/thooh-admin/app/admin/router/tools"
	_ "github.com/x-thooh/thooh-admin/app/admin/service/tesk" // 定时任务 handler 在这里 init() 注册
	"github.com/x-thooh/thooh-admin/common/utils"
	auth "github.com/x-thooh/thooh-admin/modules/auth"
	_ "github.com/x-thooh/thooh-admin/modules/mon/login"
	_ "github.com/x-thooh/thooh-admin/modules/mon/oper"
	_ "github.com/x-thooh/thooh-admin/modules/pub"
	_ "github.com/x-thooh/thooh-admin/modules/sys/api"
	_ "github.com/x-thooh/thooh-admin/modules/sys/config"
	_ "github.com/x-thooh/thooh-admin/modules/sys/group"
	_ "github.com/x-thooh/thooh-admin/modules/sys/groupc"
	_ "github.com/x-thooh/thooh-admin/modules/sys/menu"
	_ "github.com/x-thooh/thooh-admin/modules/sys/notice"
	_ "github.com/x-thooh/thooh-admin/modules/sys/org"
	_ "github.com/x-thooh/thooh-admin/modules/sys/post"
	_ "github.com/x-thooh/thooh-admin/modules/sys/role"
	_ "github.com/x-thooh/thooh-admin/modules/sys/user"
	_ "github.com/x-thooh/thooh-admin/modules/tenant"
	_ "github.com/x-thooh/thooh-admin/modules/tool/dict/data"
	_ "github.com/x-thooh/thooh-admin/modules/tool/dict/main"
	_ "github.com/x-thooh/thooh-admin/modules/tool/form"
	_ "github.com/x-thooh/thooh-admin/modules/tool/num"
	"github.com/x-thooh/thooh-admin/pkg/plugin"
	// codegen:imports begin —— make module-new 往这一段里加 import，别手改这一段
	_ "github.com/x-thooh/thooh-admin/modules/meta"
	_ "github.com/x-thooh/thooh-admin/modules/ui"
	// codegen:imports end

	"github.com/gin-gonic/gin"
)

func Routers(e *gin.Engine) {

	e.GET("/index", api.IndexHandler)
	// 登录三件套改挂 modules（dump 口径：sys_user.id 是 varchar(36)）。
	// 旧那套的 LoginHandler 先留着不删，等 T-20e 按目录退役时一起清。
	e.GET("/captchaImage", auth.Code)
	e.POST("/login", auth.Login)
	e.POST("/logout", auth.Logout)
	// getInfo / getRouters 的鉴权交给全局门（app/core/utils/jwt/gate.go），不再按组挂一次。
	// 这两条原来还套了一层按 URI 缓存 2 秒的中间件：响应是「这个人是谁、能进哪些页」，
	// 键里却不分用户，同窗口内第二个登录的人会拿到第一个人的身份。改挂 modules 时不带上它。
	e.GET("/getInfo", auth.GetInfo)
	e.GET("/getRouters", auth.GetRouters)
	/*system*/
	system.InitProfile(e)
	system.InitDict(e)
	system.InitUser(e)
	system.InitMenu(e)
	system.InitPost(e)
	system.InitNotice(e)
	system.InitRole(e)
	system.InitConfig(e)
	system.InitDept(e)

	/*monitor*/
	monitor.InitCache(e)
	monitor.InitLogininfor(e)
	monitor.InitJob(e)
	monitor.InitJobLog(e)
	monitor.InitOnLine(e)
	monitor.InitOperlog(e)
	monitor.InitServer(e)

	/*tools*/
	tools.InitCommon(e)
	tools.InitGen(e)

	/*文件管理*/
	//file.InitFile(e)

	/*business业务路由*/
	utils.InitIdGenerator()
	// 模块注册表：各模块的 plugin.go 在 init() 里登记自己，这里按 Deps 拓扑排序后统一挂载。
	// 新增模块不再需要改这个文件里的调用列表——只有 import 一行（Go 的 init 需要包被引用）。
	// codegen:modules begin —— make module-new 往这一段里加 import 与 plugin.go，别手改这一段
	// codegen:modules end
	if err := plugin.InitAll(e); err != nil {
		panic(err)
	}

	/*sys*/

	/*tool*/

	/*mon*/

	/*admin*/

}
