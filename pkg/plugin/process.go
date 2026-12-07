package plugin

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// process 层（D-36）：仓外插件是一个独立进程，宿主只与它的 HTTP 契约打交道。
//
// 为什么不用 Go 的 plugin 包：它要求插件与宿主**完全相同的工具链与依赖构建**、不支持
// Windows、且**无法卸载**。三条里任何一条都足以让它做不了「租户级开关」，而那是本层
// 存在的理由。
//
// 一个进程的生命周期只有四件事：起、健康、停、崩了怎么办。四件事都在这里，
// 而且都要能被指标与日志看见——看不见的进程比没有进程更坏。

// ProcessSpec 是宿主启动一个仓外进程要知道的全部。
type ProcessSpec struct {
	Name           string            // 与注册名一致
	Command        []string          // argv；第一个是二进制
	Env            map[string]string // 额外环境变量（TENANT_ID / DB_DSN / PORT 由宿主填）
	HealthURL      string            // 空表示不做健康检查（只用于没有 HTTP 面的插件）
	StartupTimeout time.Duration     // 等健康检查通过的上限
	StopTimeout    time.Duration     // SIGTERM 之后等多久再 SIGKILL
	MaxRetries     int               // 起不来时重试几次；0 表示不重试
	Backoff        time.Duration     // 每次重试前的等待
}

func (s ProcessSpec) withDefaults() ProcessSpec {
	if s.StartupTimeout <= 0 {
		s.StartupTimeout = 5 * time.Second
	}
	if s.StopTimeout <= 0 {
		s.StopTimeout = 5 * time.Second
	}
	if s.Backoff <= 0 {
		s.Backoff = 500 * time.Millisecond
	}
	return s
}

// ProcessState 是某一刻的事实，给状态接口与日志用。
type ProcessState struct {
	Name      string    `json:"name"`
	Running   bool      `json:"running"`
	Pid       int       `json:"pid"`
	Restarts  int       `json:"restarts"`
	LastError string    `json:"lastError,omitempty"`
	StartedAt time.Time `json:"startedAt,omitempty"`
	Healthy   bool      `json:"healthy"`
}

type running struct {
	spec   ProcessSpec
	cmd    *exec.Cmd
	state  ProcessState
	cancel context.CancelFunc
	done   chan struct{}
}

// ProcessManager 管所有仓外进程。并发安全：进程起停是控制面动作，
// 但状态查询来自请求，两者必须能同时发生。
type ProcessManager struct {
	mu       sync.RWMutex
	procs    map[string]*running
	counters map[string]int64 // 指标：process.<name>.<metric>
	log      *logrus.Logger
}

// Processes 是宿主的进程管理器。仓外插件在 init() 里用 RegisterProcessSpec 登记，
// 控制面开关它时（ctl_tenant_plugin）由这里起停。
var Processes = NewProcessManager(nil)

var (
	specMu sync.RWMutex
	specs  = map[string]ProcessSpec{}
)

// RegisterProcessSpec 登记一个仓外进程的启动参数。Name 必须与它自己的 manifest 一致。
func RegisterProcessSpec(spec ProcessSpec) {
	specMu.Lock()
	defer specMu.Unlock()
	if _, ok := specs[spec.Name]; ok {
		panic("进程插件 " + spec.Name + " 被登记了两次")
	}
	specs[spec.Name] = spec
}

// ProcessSpecOf 取登记过的启动参数。
func ProcessSpecOf(name string) (ProcessSpec, bool) {
	specMu.RLock()
	defer specMu.RUnlock()
	spec, ok := specs[name]
	return spec, ok
}

func NewProcessManager(log *logrus.Logger) *ProcessManager {
	if log == nil {
		log = logrus.StandardLogger()
	}
	return &ProcessManager{procs: map[string]*running{}, counters: map[string]int64{}, log: log}
}

func (m *ProcessManager) inc(key string) {
	m.mu.Lock()
	m.counters[key]++
	m.mu.Unlock()
}

// Metrics 导出计数器。没有引 Prometheus：一个仓外进程的四个指标用一张 map 就够，
// 引一个依赖换来的格式与运维面，这里买不到东西。
func (m *ProcessManager) Metrics() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]int64, len(m.counters))
	for k, v := range m.counters {
		out[k] = v
	}
	return out
}

// Start 起一个进程并等它健康。失败时按 MaxRetries 重试，每次失败都记日志与指标。
func (m *ProcessManager) Start(ctx context.Context, spec ProcessSpec) error {
	spec = spec.withDefaults()
	if len(spec.Command) == 0 {
		return fmt.Errorf("进程插件 %q 没有 Command", spec.Name)
	}
	m.mu.Lock()
	if _, ok := m.procs[spec.Name]; ok {
		m.mu.Unlock()
		return fmt.Errorf("进程插件 %q 已经在跑", spec.Name)
	}
	m.mu.Unlock()

	var lastErr error
	for attempt := 0; attempt <= spec.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(spec.Backoff)
		}
		err := m.startOnce(ctx, spec)
		if err == nil {
			return nil
		}
		lastErr = err
		m.inc("process." + spec.Name + ".failure")
		m.log.WithFields(logrus.Fields{
			"plugin": spec.Name, "attempt": attempt + 1, "max": spec.MaxRetries + 1, "err": err.Error(),
		}).Error("仓外插件启动失败")
	}
	return fmt.Errorf("进程插件 %q 起不来（试了 %d 次）：%w", spec.Name, spec.MaxRetries+1, lastErr)
}

func (m *ProcessManager) startOnce(parent context.Context, spec ProcessSpec) error {
	ctx, cancel := context.WithCancel(parent)
	cmd := exec.CommandContext(ctx, spec.Command[0], spec.Command[1:]...)
	cmd.Env = cmd.Environ()
	for k, v := range spec.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	// 独立进程组：停的时候连子进程一起收，否则插件自己 fork 的东西会留下来
	cmd.SysProcAttr = sysProcAttr()
	if err := cmd.Start(); err != nil {
		cancel()
		return fmt.Errorf("起不来：%w", err)
	}

	p := &running{spec: spec, cmd: cmd, cancel: cancel, done: make(chan struct{}),
		state: ProcessState{Name: spec.Name, Running: true, Pid: cmd.Process.Pid, StartedAt: time.Now()}}
	m.mu.Lock()
	m.procs[spec.Name] = p
	m.mu.Unlock()
	m.inc("process." + spec.Name + ".start")
	m.log.WithFields(logrus.Fields{"plugin": spec.Name, "pid": cmd.Process.Pid}).Info("仓外插件已启动")

	go m.supervise(p)

	if spec.HealthURL == "" {
		return nil
	}
	if err := waitHealthy(ctx, spec.HealthURL, spec.StartupTimeout); err != nil {
		_ = m.Stop(context.Background(), spec.Name)
		return err
	}
	m.mu.Lock()
	p.state.Healthy = true
	m.mu.Unlock()
	return nil
}

// supervise 等进程退出。非正常退出时按 MaxRetries 重启；重试用尽就留一条错误状态。
func (m *ProcessManager) supervise(p *running) {
	err := p.cmd.Wait()
	close(p.done)
	m.mu.Lock()
	p.state.Running = false
	p.state.Healthy = false
	if err != nil {
		p.state.LastError = err.Error()
	}
	restarts := p.state.Restarts
	spec := p.spec
	m.mu.Unlock()

	if err == nil {
		m.log.WithField("plugin", spec.Name).Info("仓外插件已退出（正常）")
		return
	}
	m.inc("process." + spec.Name + ".crash")
	m.log.WithFields(logrus.Fields{"plugin": spec.Name, "err": err.Error(), "restarts": restarts}).
		Error("仓外插件异常退出")

	if restarts >= spec.MaxRetries {
		m.log.WithField("plugin", spec.Name).Error("重试次数用尽，不再拉起")
		return
	}
	m.mu.Lock()
	if cur, ok := m.procs[spec.Name]; ok {
		cur.state.Restarts = restarts + 1
	}
	m.mu.Unlock()
	m.inc("process." + spec.Name + ".restart")
	time.Sleep(spec.Backoff)
	if restartErr := m.startOnce(context.Background(), spec); restartErr != nil {
		m.log.WithFields(logrus.Fields{"plugin": spec.Name, "err": restartErr.Error()}).
			Error("重启失败，放弃")
	}
}

// Stop 先 SIGTERM 等 StopTimeout，再 SIGKILL。超时不留情面：
// 「等它自己退」在插件卡死时会变成永远等下去。
func (m *ProcessManager) Stop(ctx context.Context, name string) error {
	m.mu.RLock()
	p, ok := m.procs[name]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("进程插件 %q 没在跑", name)
	}
	_ = terminate(p.cmd)
	select {
	case <-p.done:
	case <-time.After(p.spec.StopTimeout):
		m.log.WithField("plugin", name).Warn("SIGTERM 之后没退，强杀")
		_ = p.cmd.Process.Kill()
		<-p.done
	}
	p.cancel()
	m.mu.Lock()
	delete(m.procs, name)
	m.mu.Unlock()
	m.inc("process." + name + ".stop")
	m.log.WithField("plugin", name).Info("仓外插件已停止")
	return nil
}

// States 给状态接口用。
func (m *ProcessManager) States() []ProcessState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]ProcessState, 0, len(m.procs))
	for _, p := range m.procs {
		out = append(out, p.state)
	}
	return out
}

func waitHealthy(ctx context.Context, url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: time.Second}
	var last error
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return fmt.Errorf("健康检查地址 %q 不可用：%w", url, err)
		}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			last = fmt.Errorf("健康检查返回 %d", resp.StatusCode)
		} else {
			last = err
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("等了 %s 还没健康（%s）：%v", timeout, url, last)
}
