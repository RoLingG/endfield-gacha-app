package api

import (
	"net/http"
	"time"
)

// httpClient 为包内全局复用的 HTTP 客户端，设置超时以防止请求无限期挂起。
var httpClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 5, // 提高单 Host 空闲连接上限（标准库默认为 2），以复用并发抓取时的 TCP 连接
		IdleConnTimeout:     90 * time.Second,
	},
}
