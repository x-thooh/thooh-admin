package tesk

import "github.com/x-thooh/thooh-admin/pkg/plugin"

// 无参数
func NoParamsMethod() {
	println("无参数方法")
}

// 单个参数
func ParamsMethod(data string) {
	println(data)
}

// 多个参数 -一般参数为固定，模式
func MultipleParamsMethod(param1 string, param2 bool, param3 string, param4 string) {
	println(param1)
	println(param2)
	println(param3)
	println(param4)
}

// 任务 handler 注册到插件注册表：名字就是 mon_job.code 里的 invokeTarget。
// 与模块共用一份名字空间——两套注册表迟早对不齐（D-41）。
func init() {
	plugin.RegisterJob("ryTask.ryNoParams", NoParamsMethod)
	plugin.RegisterJob("ryTask.ryParams", ParamsMethod)
	plugin.RegisterJob("ryTask.ryMultipleParams", MultipleParamsMethod)
}
