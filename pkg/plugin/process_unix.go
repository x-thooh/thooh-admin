//go:build !windows

package plugin

import (
	"os/exec"
	"syscall"
)

// sysProcAttr 让插件在独立进程组里跑：停的时候 kill 整组，
// 否则插件自己起的子进程会留下来（那种进程没人认领，也没人杀得掉）。
func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}

func terminate(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	// 负 PID = 整个进程组
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
}
