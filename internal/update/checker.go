package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"Go_Arknights_Gacha_App/internal/logger"

	"go.uber.org/zap"
)

const (
	repoSlug = "RoLingG/endfield-gacha-app"

	releaseAPIURL  = "https://api.github.com/repos/" + repoSlug + "/releases/latest"
	releasePageURL = "https://github.com/" + repoSlug + "/releases/latest"
)

// Result 表示 GitHub Release 版本更新检测的结果。
type Result struct {
	LatestVersion string
	ReleaseURL    string
	HasUpdate     bool
}

// checkClient 为版本更新检测专用的 HTTP 客户端，设置较短超时以避免启动检测长时间阻塞。
var checkClient = &http.Client{Timeout: 8 * time.Second}

// Check 检测 GitHub 仓库是否存在高于 current 的新版本。
// 优先通过 GitHub Releases API 查询，失败时降级为读取 /releases/latest 的 302 重定向；
// 任意阶段失败均静默返回零值 Result（HasUpdate=false），避免打扰用户。
func Check(current string) Result {
	latest, url, err := fetchViaAPI()
	if err != nil {
		logger.Log.Debug("Release API unavailable, falling back to redirect", zap.Error(err))
		latest, url, err = fetchViaRedirect()
		if err != nil {
			logger.Log.Debug("Update check failed", zap.Error(err))
			return Result{}
		}
	}
	if latest == "" {
		return Result{}
	}
	return Result{
		LatestVersion: latest,
		ReleaseURL:    url,
		HasUpdate:     IsNewer(latest, current),
	}
}

// fetchViaAPI 通过 GitHub Releases API 获取最新版本号与发布页地址，响应最快且可直接返回元信息。
func fetchViaAPI() (string, string, error) {
	req, err := http.NewRequest("GET", releaseAPIURL, nil)
	if err != nil {
		return "", "", err
	}
	// GitHub API 要求请求必须携带 User-Agent 头
	req.Header.Set("User-Agent", "EndfieldGacha-App")
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := checkClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("API status: %d", resp.StatusCode)
	}

	var payload struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	// 限制响应体最大读取 1 MiB，防止异常响应占用过多内存
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return "", "", err
	}
	if payload.TagName == "" {
		return "", "", fmt.Errorf("empty tag_name")
	}
	return payload.TagName, payload.HTMLURL, nil
}

// fetchViaRedirect 通过读取 /releases/latest 的 302 Location 头提取最新 tag。
// 作为 API 不可用或触发匿名速率限制时的兜底路径。
func fetchViaRedirect() (string, string, error) {
	// 禁用自动跟随重定向，以便直接从 302 响应的 Location 头解析目标 tag
	client := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest("GET", releasePageURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "EndfieldGacha-App")

	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", "", fmt.Errorf("no Location header, status: %d", resp.StatusCode)
	}
	// Location 格式形如 https://github.com/.../releases/tag/v1.8.0
	idx := strings.LastIndex(loc, "/tag/")
	if idx < 0 {
		return "", "", fmt.Errorf("unexpected Location: %s", loc)
	}
	return loc[idx+len("/tag/"):], loc, nil
}
