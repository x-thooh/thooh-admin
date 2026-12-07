package plugin

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

// 这个测试二进制既是宿主也是「仓外插件」：PLUGIN_HELPER=1 时它只做一件事——
// 在 PORT 上起一个 /healthz 返回 200，然后一直挂着。这样健康检查测的是真的 HTTP，
// 而不是一个被打桩的函数。
func TestMain(m *testing.M) {
	if os.Getenv("PLUGIN_HELPER") == "1" {
		helperProcess()
		return
	}
	os.Exit(m.Run())
}

func helperProcess() {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	srv := &http.Server{Addr: "127.0.0.1:" + os.Getenv("PORT"), Handler: mux}
	_ = srv.ListenAndServe() // 进程被 SIGTERM 杀掉时这里返回
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("占端口失败：%v", err)
	}
	port := fmt.Sprint(ln.Addr().(*net.TCPAddr).Port)
	ln.Close()
	return port
}

func spec(t *testing.T, port string) ProcessSpec {
	t.Helper()
	return ProcessSpec{
		Name:           "probe",
		Command:        []string{os.Args[0], "-test.run=TestMain"},
		Env:            map[string]string{"PLUGIN_HELPER": "1", "PORT": port},
		HealthURL:      "http://127.0.0.1:" + port + "/healthz",
		StartupTimeout: 5 * time.Second,
		StopTimeout:    3 * time.Second,
		MaxRetries:     1,
		Backoff:        50 * time.Millisecond,
	}
}

// 起 → 健康 → 停：三段都要能被状态与指标看见。
func TestProcessStartHealthStop(t *testing.T) {
	log := logrus.New()
	log.SetOutput(&discard{})
	m := NewProcessManager(log)
	port := freePort(t)
	s := spec(t, port)

	if err := m.Start(context.Background(), s); err != nil {
		t.Fatalf("起不来：%v", err)
	}
	defer func() { _ = m.Stop(context.Background(), "probe") }()

	states := m.States()
	if len(states) != 1 {
		t.Fatalf("状态里有 %d 个进程", len(states))
	}
	st := states[0]
	if !st.Running || st.Pid == 0 {
		t.Fatalf("状态不对：%+v", st)
	}
	if !st.Healthy {
		t.Fatalf("健康检查没通过：%+v", st)
	}

	if err := m.Stop(context.Background(), "probe"); err != nil {
		t.Fatalf("停不下来：%v", err)
	}
	if len(m.States()) != 0 {
		t.Fatal("停完状态里还有进程")
	}
	// 进程真的没了：再 healthz 一次应该连不上
	if _, err := http.Get(s.HealthURL); err == nil {
		t.Fatal("停完还能连上：进程没被杀掉")
	}

	metrics := m.Metrics()
	if metrics["process.probe.start"] != 1 || metrics["process.probe.stop"] != 1 {
		t.Fatalf("指标不对：%v", metrics)
	}
}

// 起来之后立刻崩：Start 是成功的（进程确实起来了），崩由 supervise 兜——
// 按 MaxRetries 重启，重试用尽就留一条错误状态。这条与「起不来」是两回事：
// 起不来是 exec 失败或健康检查不通过，崩是进程自己退。
func TestProcessCrashAndRestart(t *testing.T) {
	log := logrus.New()
	log.SetOutput(&discard{})
	m := NewProcessManager(log)

	s := ProcessSpec{
		Name:           "boom",
		Command:        []string{"sh", "-c", "exit 3"},
		StartupTimeout: 200 * time.Millisecond,
		StopTimeout:    200 * time.Millisecond,
		MaxRetries:     1,
		Backoff:        20 * time.Millisecond,
	}
	if err := m.Start(context.Background(), s); err != nil {
		t.Fatalf("进程确实起来了，不该报起不来：%v", err)
	}

	// 等它崩、重启、再崩、放弃
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		states := m.States()
		if len(states) == 1 && !states[0].Running && states[0].LastError != "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	states := m.States()
	if len(states) != 1 {
		t.Fatalf("状态里有 %d 个进程：%+v", len(states), states)
	}
	if states[0].Running {
		t.Fatalf("进程还在跑：%+v", states[0])
	}
	if states[0].LastError == "" {
		t.Fatalf("崩了却没留错误：%+v", states[0])
	}
	metrics := m.Metrics()
	if metrics["process.boom.crash"] == 0 {
		t.Fatalf("崩溃计数是 0：%v", metrics)
	}
	if metrics["process.boom.restart"] == 0 {
		t.Fatalf("重启计数是 0：%v", metrics)
	}
}

// 健康检查超时：进程活着但不响应 /healthz，必须在 StartupTimeout 之后报失败并清理。
func TestProcessHealthTimeout(t *testing.T) {
	log := logrus.New()
	log.SetOutput(&discard{})
	m := NewProcessManager(log)
	s := ProcessSpec{
		Name:           "sleepy",
		Command:        []string{"sh", "-c", "sleep 30"},
		HealthURL:      "http://127.0.0.1:" + freePort(t) + "/healthz",
		StartupTimeout: 300 * time.Millisecond,
		StopTimeout:    500 * time.Millisecond,
		MaxRetries:     0,
	}
	start := time.Now()
	err := m.Start(context.Background(), s)
	if err == nil {
		t.Fatal("没人监听的端口被当成健康了")
	}
	if el := time.Since(start); el > 3*time.Second {
		t.Fatalf("健康检查等了 %s 才放弃，超时没有生效", el)
	}
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
