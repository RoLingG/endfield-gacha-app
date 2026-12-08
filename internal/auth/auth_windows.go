//go:build windows
// +build windows

package auth

import (
	"os/exec"
	"syscall"
)

// applyNoWindowAttr 为子进程设置 CREATE_NO_WINDOW 标志，避免在 Windows 上启动登录辅助程序时弹出控制台窗口。
func applyNoWindowAttr(cmd *exec.Cmd) {
	const CreateNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: CreateNoWindow,
	}
}
