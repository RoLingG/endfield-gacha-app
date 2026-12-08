//go:build !windows
// +build !windows

package auth

import "os/exec"

// applyNoWindowAttr 在非 Windows 平台上为空实现；隐藏子进程控制台窗口仅 Windows 平台需要。
func applyNoWindowAttr(cmd *exec.Cmd) {
}
