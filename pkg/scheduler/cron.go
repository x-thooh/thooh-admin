package scheduler

import (
	"context"

	"github.com/x-thooh/thooh-admin/app/admin/model/monitor"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	"github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/pkg/plugin"
	"github.com/x-thooh/thooh-admin/pkg/tenant"

	"github.com/robfig/cron"
	"github.com/sirupsen/logrus"
)

var c *cron.Cron

// 初始化 定时
func InitCron() {
	c = cron.New()
	c.Start()
	RunSqlCron()
}

func AddCronFunc(sepc string, cmd func()) {
	err := c.AddFunc(sepc, cmd)
	if err != nil {
		logrus.Error(err)
	}
}

// RunCronFunc 按 mon_job.code 里的 invokeTarget 找 handler。
//
// handler 走插件注册表（pkg/plugin），与模块共用一份名字空间——原来这里是一个
// 3 条硬编码的 map，任务表里的真实任务名几乎必然找不到，而找不到时错误还被丢掉，
// 任务「跑过但什么都没做」且日志里看不见。
func RunCronFunc(sepc string, invokeTarget string) {
	AddCronFunc(sepc, func() {
		run(invokeTarget)
	})
}

// run 取 handler 并执行；取不到就记一条，不静默。
func run(invokeTarget string) {
	fn, ok := plugin.Job(invokeTarget)
	if !ok {
		logrus.Errorf("定时任务 %q 没有注册 handler：已注册的是 %v", invokeTarget, plugin.Jobs())
		return
	}
	if _, err := utils.Call(map[string]interface{}{invokeTarget: fn}, invokeTarget); err != nil {
		logrus.Errorf("定时任务 %q 执行失败：%v", invokeTarget, err)
	}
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
				run(invokeTarget)
			}
		}
	}
}
