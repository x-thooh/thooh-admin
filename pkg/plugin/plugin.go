// Package plugin 是模块与定时任务的**唯一注册表**。
//
// 为什么要有它：模块的注册原来是「建目录 + 手改 app/admin/router.go」，漏一处就
// 静默不存在、编译照过；定时任务的 handler 是 cron.go 里一个 3 条硬编码的 map，
// 任务表里的真实任务名几乎必然不在里面。两件事本质相同——**按名字找一段可执行代码**
// ——所以用同一份注册表，而不是两套。
//
// 三层加载器（build/process/meta，D-36）共用这个 Manifest；本包只实现 build 层：
// 编译期注册，启动时按 Deps 拓扑排序后依次 Init。
package plugin

import (
	"fmt"
	"sort"
	"sync"

	"github.com/gin-gonic/gin"
)

// Kind 是加载器的种类。process 与 meta 两层在 T-59/T-60 落地。
type Kind string

const (
	KindBuild   Kind = "build"   // 仓内编译期模块
	KindProcess Kind = "process" // 仓外独立进程
	KindMeta    Kind = "meta"    // 元数据驱动
)

// Manifest 是插件对宿主说的话。字段只增不删——第三方靠它对接。
type Manifest struct {
	Name string   `json:"name"` // 必须与目录名一致（PLG001 判）
	Kind Kind     `json:"kind"`
	Deps []string `json:"deps,omitempty"`
	// Init 是路由挂载点。process/meta 两层没有它（它们不走进程内路由）。
	Init func(*gin.Engine)
	// Migrate 是本插件要跑的 SQL 文件名前缀（cmd/migrate/sql 下成对的 up/down）。
	// 显式写 nil 表示「没有自己的表」，PLG002 判的是「有没有想过这件事」。
	Migrate []string `json:"migrate,omitempty"`
}

var (
	mu       sync.RWMutex
	registry = map[string]Manifest{}
	jobs     = map[string]any{}
)

// Register 由各模块的 init() 调用。同名重复注册直接 panic：
// 两个模块抢一个名字时，路由挂到谁身上取决于初始化顺序，那比启动失败难查得多。
func Register(m Manifest) {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := registry[m.Name]; ok {
		panic(fmt.Sprintf("插件 %q 被注册了两次", m.Name))
	}
	registry[m.Name] = m
}

// All 返回按名字排序的清单，给断言与 /ctl 接口看。
func All() []Manifest {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Manifest, 0, len(registry))
	for _, m := range registry {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// InitAll 按 Deps 拓扑排序后依次挂路由。依赖环直接报错，不猜顺序。
func InitAll(e *gin.Engine) error {
	order, err := resolve()
	if err != nil {
		return err
	}
	for _, name := range order {
		m := registry[name]
		if m.Init != nil {
			m.Init(e)
		}
	}
	return nil
}

func resolve() ([]string, error) {
	mu.RLock()
	defer mu.RUnlock()
	done := map[string]bool{}
	var order []string
	visiting := map[string]bool{}
	var visit func(string) error
	visit = func(name string) error {
		if done[name] {
			return nil
		}
		if visiting[name] {
			return fmt.Errorf("插件依赖成环：%s", name)
		}
		m, ok := registry[name]
		if !ok {
			return fmt.Errorf("插件 %q 依赖了一个没注册的插件", name)
		}
		visiting[name] = true
		for _, dep := range m.Deps {
			if err := visit(dep); err != nil {
				return err
			}
		}
		delete(visiting, name)
		done[name] = true
		order = append(order, name)
		return nil
	}
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return order, nil
}

// RegisterJob 把定时任务 handler 放进同一张表。
//
// 名字就是 mon_job.code 里的 invokeTarget。重复注册同样 panic——
// 两个 handler 抢一个名字时，跑起来的是谁取决于初始化顺序。
func RegisterJob(name string, fn any) {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := jobs[name]; ok {
		panic(fmt.Sprintf("定时任务 handler %q 被注册了两次", name))
	}
	jobs[name] = fn
}

// Job 按名字取 handler。取不到时第二个返回值为 false——调用方要记日志，
// 不能像原来那样把 error 丢掉、让任务「跑过但什么都没做」。
func Job(name string) (any, bool) {
	mu.RLock()
	defer mu.RUnlock()
	fn, ok := jobs[name]
	return fn, ok
}

// Jobs 返回已注册的任务名，给断言与排查用。
func Jobs() []string {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]string, 0, len(jobs))
	for name := range jobs {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
