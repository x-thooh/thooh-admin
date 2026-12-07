package monitor

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/x-thooh/thooh-admin/app/admin/model/monitor"
	"github.com/x-thooh/thooh-admin/app/core/utils"
)

var (
	SysOperLog = serviceSysOperLog{}
)

type serviceSysOperLog struct{}

func (s serviceSysOperLog) AddSysOperLog(ctx context.Context, context *gin.Context, data string) {
	var operLog = monitor.SysOperLog{
		Title:      "错误日志",
		JsonResult: string(data),
		Status:     "0",
	}
	operLog.OperationLogAdd(ctx, monitor.RequestMeta{
		UserId: userIdOf(context),
		Ip:     utils.GetRemoteClientIp(context.Request),
		Method: context.Request.Method,
		Path:   context.Request.URL.Path,
	})
}

// userIdOf 把 gin 上下文里的登录用户取出来；没有就是 nil（未登录也能落日志）。
func userIdOf(context *gin.Context) interface{} {
	userId, ok := context.Get("userId")
	if !ok {
		return nil
	}
	return userId
}
