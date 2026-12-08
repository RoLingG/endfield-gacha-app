package metadata

import (
	"mime"
	"net/http"
	"path"
	"strings"
)

// HTTPPrefix 为元数据静态资源在 Wails AssetServer 中挂载的 URL 路径前缀。
const HTTPPrefix = "/metadata/"

// NewHTTPHandler 返回用于挂载到 Wails AssetServer.Handler 的 http.Handler，
// 从分层存储（本地目录优先、embed.FS 回退）对外提供 /metadata/<relPath> 资源。
//
// 安全与缓存约定：
//   - 仅允许 GET/HEAD 请求，路径统一经 SanitizeRelPath 清洗以阻断路径穿越攻击；
//   - 基于内容 SHA-256 摘要生成强 ETag，支持 If-None-Match 协商返回 304 Not Modified；
//   - 配合前端 ?v=<hash> 缓存破坏参数，设置 24 小时可缓存响应头以减少重复读取。
func (m *Manager) NewHTTPHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !strings.HasPrefix(r.URL.Path, HTTPPrefix) {
			http.NotFound(w, r)
			return
		}

		rel := strings.TrimPrefix(r.URL.Path, HTTPPrefix)
		clean, err := SanitizeRelPath(rel)
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}

		data, etag, err := m.ReadFile(clean)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		quotedETag := `"` + etag + `"`
		if inm := r.Header.Get("If-None-Match"); inm != "" && inm == quotedETag {
			w.WriteHeader(http.StatusNotModified)
			return
		}

		ct := detectContentType(clean, data)
		w.Header().Set("Content-Type", ct)
		w.Header().Set("ETag", quotedETag)
		// 前端通过 ?v=<hash> 实现版本更新后的缓存破坏，此处允许 WebView 缓存 24 小时。
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	})
}

// detectContentType 按常见扩展名优先判定 MIME 类型，避免 Windows 注册表缺失 .webp/.svg 映射
// 或 http.DetectContentType 误判 JSON/SVG 内容。
func detectContentType(cleanPath string, data []byte) string {
	ext := strings.ToLower(path.Ext(cleanPath))
	switch ext {
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	}
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct
	}
	return http.DetectContentType(data)
}
