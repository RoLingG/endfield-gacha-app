//go:build linux
// +build linux

package auth

import _ "embed"

// loginHelperBinary 内嵌 Linux 平台登录辅助程序二进制内容，运行时释放到磁盘执行。
//
//go:embed login_helper
var loginHelperBinary []byte

// helperName 为 Linux 平台释放后的登录辅助程序文件名。
const helperName = "login_helper"
