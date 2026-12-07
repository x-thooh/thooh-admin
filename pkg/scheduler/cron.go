package scheduler

import (
	"context"

	"github.com/x-thooh/thooh-admin/app/admin/model/monitor"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	"github.com/x-thooh/thooh-admin/app/admin/service/tesk"
	"github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/pkg/tenant"

	"github.com/robfig/cron"
	"github.com/sirupsen/logrus"
)

var c *cron.Cron

// 初始化 定时
func InitCron() {
	c = cron.New()
	c.Start()
	openMethod()
	RunSqlCron()
}

func AddCronFunc(sepc string, cmd func()) {
	err := c.AddFunc(sepc, cmd)
	if err != nil {
		logrus.Error(err)
	}
}

func RunCronFunc(sepc string, invokeTarget string) {
	AddCronFunc(sepc, func() {
		utils.Call(m, invokeTarget)
	})
}

var m map[string]interface{}

func openMethod() {
	m = make(map[string]interface{})
	m["ryTask.ryNoParams"] = tesk.NoParamsMethod
	m["ryTask.ryParams"] = tesk.ParamsMethod
	m["ryTask.ryMultipleParams"] = tesk.MultipleParamsMethod
}

func RunSqlCron() {

	// 定时任务跑在请求之外，身份是系统租户（D-40）：查询不带租户限定，
	// 越权面由此收敛成一个可枚举的入口。
	sysCtx := tenant.WithContext(context.Background(), tenant.System)
	taskList, _ := monitor.SelectJobList(sysCtx, tools.SearchTableDataParam{
		Other: monitor.SysJob{},
	}, false)
	if len(taskList) == 0 {
		return
	}

	for _, item := range taskList {
		var policy = item.MisfirePolicy

		concurrent := item.Concurrent
		invokeTarget := item.InvokeTarget
		expression := item.CronExpression
		// 获取参数
		if concurrent == 0 {
			if policy == 1 {
				RunCronFunc(expression, invokeTarget)
			} else if policy == 2 {
				utils.Call(m, invokeTarget)
			}
		}
	}
}
