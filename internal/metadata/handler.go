package metadata

import (
	"mime"
	"net/http"
	"path"
	"strings"
)

const HTTPPrefix = "/metadata/"

// NewHTTPHandler returns an http.Handler suitable for Wails AssetServer.Handler
// that serves `/metadata/<relPath>` from layered local/bundled metadata storage.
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
		// Assets are cache-busted by ?v=<hash> query param from frontend.
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	})
}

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
