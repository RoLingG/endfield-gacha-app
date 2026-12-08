// Command login_helper 是独立的官网登录辅助子进程，由主程序内嵌并按需释放运行。
//
// 进程在独立 OS 线程中启动内置 WebView 打开鹰角通行证登录页，通过拦截 XMLHttpRequest
// 登录响应捕获短 Token，并在退出前将其原样写入 stdout 供主进程读取。
// 基于该 IPC 约定，本程序不得向 stdout 输出任何额外内容。
package main

import (
	"fmt"
	"runtime"

	"github.com/webview/webview_go"
)

func main() {
	// WebView 消息循环要求固定绑定到同一个 OS 线程。
	runtime.LockOSThread()

	w := webview.New(false)
	defer w.Destroy()

	w.SetTitle("Hypergryph Login")
	w.SetSize(500, 700, webview.HintFixed)

	tokenChan := make(chan string, 1)

	script := `
	(function() {
		const originalOpen = XMLHttpRequest.prototype.open;
		const originalSend = XMLHttpRequest.prototype.send;

		XMLHttpRequest.prototype.open = function(method, url, ...rest) {
			this._url = url;
			return originalOpen.apply(this, [method, url, ...rest]);
		};

		XMLHttpRequest.prototype.send = function(...args) {
			this.addEventListener('load', function() {
				// 监听 密码登录 和 验证码登录 接口
				if (this._url && (this._url.includes('token_by_phone_password') || this._url.includes('token_by_phone_code'))) {
					try {
						const data = JSON.parse(this.responseText);
						if (data && data.data && data.data.token) {
							// 发送给 Go
							window.sendTokenToApp(data.data.token);
						}
					} catch (err) {}
				}
			});
			return originalSend.apply(this, args);
		};
	})();
	`

	// 仅接收首个有效 Token，写入缓冲通道后立即终止 WebView 事件循环。
	w.Bind("sendTokenToApp", func(token string) {
		select {
		case tokenChan <- token:
			w.Terminate()
		default:
		}
	})
	w.Init(script)
	w.Navigate("https://user.hypergryph.com/login")
	w.Run()

	// IPC 约定：仅将捕获到的短 Token 原样输出至 stdout。
	select {
	case token := <-tokenChan:
		fmt.Print(token)
	default:
	}
}
