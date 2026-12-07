package scheduler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/x-thooh/thooh-admin/common/config"
	"github.com/x-thooh/thooh-admin/pkg/plugin"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

func loadTestDB(t *testing.T) {
	t.Helper()
	port := os.Getenv("THOOH_TEST_MYSQL")
	pw := os.Getenv("THOOH_TEST_MYSQL_PW")
	if port == "" || pw == "" {
		t.Skip("没有 THOOH_TEST_MYSQL / THOOH_TEST_MYSQL_PW：这条用例没跑，不是通过")
	}
	file := filepath.Join(t.TempDir(), "config.yaml")
	text := "database:\n  primary:\n    host: 127.0.0.1\n    port: \"" + port + "\"\n" +
		"    username: root\n    password: " + pw + "\n    dbname: thooh-go\n" +
		"  secondary:\n    enabled: false\n  max_idle_conn: 2\n  max_open_conn: 4\n"
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatalf("写测试配置失败：%v", err)
	}
	config.InitAppConfig(file)
}

func clearLog(t *testing.T, name string) {
	t.Helper()
	if err := apptenant.Platform().Exec("delete from mon_job_log where name = ?", name).Error; err != nil {
		t.Fatalf("清理日志失败：%v", err)
	}
}

func logOf(t *testing.T, name string) (string, int) {
	t.Helper()
	var rows []struct{ Msg string }
	if err := apptenant.Platform().Raw("select msg from mon_job_log where name = ?", name).Scan(&rows).Error; err != nil {
		t.Fatalf("读日志失败：%v", err)
	}
	if len(rows) == 0 {
		return "", 0
	}
	return rows[0].Msg, len(rows)
}

// 一个 panic 的 handler 不能让进程退出，而且要在 mon_job_log 里留下 job 名与堆栈。
func TestPanicIsRecoveredAndLogged(t *testing.T) {
	loadTestDB(t)
	clearLog(t, "t69-panic")
	t.Cleanup(func() { clearLog(t, "t69-panic") })

	plugin.RegisterJob("t69-panic", func() { panic("故意崩一个") })

	// run 在 cron 的 goroutine 里被调用；这里同步调，panic 若没被拦住测试进程会直接挂
	run("t69-panic")

	msg, n := logOf(t, "t69-panic")
	if n != 1 {
		t.Fatalf("mon_job_log 里有 %d 行，期望 1 行", n)
	}
	if !strings.Contains(msg, "panic") {
		t.Fatalf("日志里没有 panic：%q", msg)
	}
	if !strings.Contains(msg, "goroutine") && !strings.Contains(msg, ".go:") {
		t.Fatalf("日志里没有堆栈：%q", msg[:min(200, len(msg))])
	}
}

// 没注册的 invokeTarget 必须在 mon_job_log 里可见——原来错误被丢掉，
// 任务「跑过但什么都没做」且日志里看不见。
func TestUnknownInvokeTargetIsLogged(t *testing.T) {
	loadTestDB(t)
	clearLog(t, "t69-unknown")
	t.Cleanup(func() { clearLog(t, "t69-unknown") })

	run("t69-unknown")

	msg, n := logOf(t, "t69-unknown")
	if n != 1 {
		t.Fatalf("mon_job_log 里有 %d 行，期望 1 行", n)
	}
	if !strings.Contains(msg, "没有注册") {
		t.Fatalf("日志没说清原因：%q", msg)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
