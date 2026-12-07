package scheduler

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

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

// run 取 handler 并执行。失败有三种，都要留痕：
// 没注册、执行返回错误、handler 自己 panic。
//
// panic 必须在这里拦住：robfig/cron 的回调跑在自己的 goroutine 里，没有 recover——
// 一个 handler panic 就是整个进程退出。单租户下那是「任务失败」，多租户下是
// 「一个租户的任务把所有租户带走」。
func run(invokeTarget string) {
	defer func() {
		if r := recover(); r != nil {
			msg := fmt.Sprintf("panic: %v\n%s", r, debug.Stack())
			logrus.WithFields(logrus.Fields{"job": invokeTarget, "panic": fmt.Sprint(r)}).Error(msg)
			insertJobLog(invokeTarget, msg, failed)
		}
	}()
	fn, ok := plugin.Job(invokeTarget)
	if !ok {
		msg := fmt.Sprintf("没有注册这个 handler；已注册的是 %v", plugin.Jobs())
		logrus.WithField("job", invokeTarget).Error(msg)
		insertJobLog(invokeTarget, msg, failed)
		return
	}
	if _, err := utils.Call(map[string]interface{}{invokeTarget: fn}, invokeTarget); err != nil {
		msg := "执行失败：" + err.Error()
		logrus.WithFields(logrus.Fields{"job": invokeTarget, "err": err.Error()}).Error(msg)
		insertJobLog(invokeTarget, msg, failed)
	}
}

const (
	ok     = "0"
	failed = "1"
)

// insertJobLog 把一次失败写进 mon_job_log。写失败只记日志，不再抛——
// 记日志本身失败时还能做的只有打一条到 stdout。
func insertJobLog(name, msg, ret string) {
	now := time.Now().Format("2006-01-02 15:04:05")
	ctx := tenant.WithContext(context.Background(), tenant.System)
	err := tenant.DB(ctx).Exec(
		"insert into mon_job_log (id,name,sttim,entim,msg,ret,tenant_id) values (?,?,?,?,?,?,?)",
		time.Now().UnixNano(), truncate(name, 32), now, now, truncate(msg, 5000), ret, tenant.System,
	).Error
	if err != nil {
		logrus.WithField("job", name).Error("写 mon_job_log 失败：" + err.Error())
	}
}

// truncate 按字节截断到列宽，不切坏 UTF-8：panic 堆栈有几 KB，
// 而 mon_job_log.msg 是 varchar(5000)、name 是 varchar(32)。
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut]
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
