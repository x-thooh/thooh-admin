package R

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// FailErr 是 api 层错误出站的**唯一出口**：裸错误只进服务端日志，客户端拿到的永远是稳定文案。
//
// 为什么不再把 err.Error() 塞进响应：那串东西是给人调试看的（`sql: no rows in result set`、
// `dial tcp 10.0.3.7:6379: connect: connection refused`、`json: cannot unmarshal ...`），
// 客户端既判不了类型也稳不住文案，而且把内网地址、SQL 片段、表名一起端给了外部。文案一变，
// 靠字符串匹配的前端提示就静默失效。
//
// 代价写清楚：调用方从此拿不到具体原因，排查必须去看服务端日志——所以这里**必须**把那句话
// 原样打出来（一条 error 级别的日志，带 method 与 path，不带请求体，避免把凭据打进日志）。
func FailErr(ctx *gin.Context, err error) {
	logAt(ctx, err)
	ctx.JSON(http.StatusOK, ReturnFailMsg("系统繁忙，请稍后重试"))
}

// FailParam 是请求本身不合法（绑定失败、必填缺失、类型不对）时的出口：文案指向「改请求」，
// 与 FailErr 的「过一会儿再试」分开——同一句话盖住两种原因，用户不知道该改自己还是改环境。
func FailParam(ctx *gin.Context, err error) {
	logAt(ctx, err)
	ctx.JSON(http.StatusOK, ReturnFailMsg("请求参数不合法，请检查后重试"))
}

// FailResult 是 panic 路径的收口：`panic(R.Result)` 由核心 Recover 接住并直接回给客户端，
// 所以那条路径同样不能带裸错误串。日志在这里打，响应由 Recover 统一写出。
func FailResult(err error) Result {
	logAt(nil, err)
	return ReturnFailMsg("系统繁忙，请稍后重试")
}

func logAt(ctx *gin.Context, err error) {
	if err == nil {
		return
	}
	if ctx != nil && ctx.Request != nil {
		log.Printf("请求失败 %s %s：%v", ctx.Request.Method, ctx.Request.URL.Path, err)
		return
	}
	log.Printf("请求失败：%v", err)
}
