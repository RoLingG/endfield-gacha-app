package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// SyncProgress 向 CLI 工具或 Wails 前端汇报元数据增量同步的阶段性进度。
type SyncProgress struct {
	Stage      string `json:"stage"` // "manifest" | "downloading" | "verifying" | "done"
	SourceName string `json:"sourceName"`
	Completed  int    `json:"completed"`
	Total      int    `json:"total"`
	Skipped    int    `json:"skipped"`
	Current    string `json:"current"`
	Message    string `json:"message"`
}

// SyncResult 汇总单次元数据增量同步的命中源、版本及文件变更统计。
type SyncResult struct {
	SourceName     string `json:"sourceName"`
	SourceBaseURL  string `json:"sourceBaseUrl"`
	PackageVersion string `json:"packageVersion"`
	TotalFiles     int    `json:"totalFiles"`
	Downloaded     int    `json:"downloaded"`
	Skipped        int    `json:"skipped"`
	Removed        int    `json:"removed"`
	Updated        bool   `json:"updated"`
	DryRun         bool   `json:"dryRun"`
}

// SyncOptions 配置 SyncToDir 的同步范围、镜像列表、去重策略与并发参数。
type SyncOptions struct {
	Scope         string
	TargetDir     string
	Sources       []SourceDef
	BundledHashes map[string]string // 可选：embed.FS 中实际存在的文件 SHA-256 映射，用于二级去重跳过未变更内嵌文件
	Concurrency   int
	DryRun        bool
	PruneUnused   bool // 同步完成后清理 TargetDir 中已从新过滤清单移除的过期文件
	Timeout       time.Duration
	OnProgress    func(SyncProgress)
}

func newSyncHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			MaxIdleConns:        16,
			MaxIdleConnsPerHost: 8,
			IdleConnTimeout:     60 * time.Second,
		},
	}
}

// FetchRemoteManifest 按 sources 顺序依次请求远程 manifest.json，直到拿到非空有效清单或全部镜像失败。
// 若 sources 为空，自动回退至 DefaultSources()。
func FetchRemoteManifest(ctx context.Context, client *http.Client, sources []SourceDef) (*Manifest, SourceDef, error) {
	if len(sources) == 0 {
		sources = DefaultSources()
	}
	var lastErr error
	for _, src := range sources {
		baseURL := NormalizeBaseURL(src.BaseURL)
		if baseURL == "" {
			continue
		}
		manifestURL := baseURL + "/" + ManifestFileName
		data, err := httpGetBytes(ctx, client, manifestURL)
		if err != nil {
			lastErr = fmt.Errorf("%s (%s): %w", src.Name, manifestURL, err)
			continue
		}
		var m Manifest
		if err := json.Unmarshal(data, &m); err != nil {
			lastErr = fmt.Errorf("%s parse manifest: %w", src.Name, err)
			continue
		}
		if len(m.Files) == 0 {
			lastErr = fmt.Errorf("%s returned empty manifest", src.Name)
			continue
		}
		src.BaseURL = baseURL
		return &m, src, nil
	}
	if lastErr == nil {
		return nil, SourceDef{}, fmt.Errorf("no valid metadata sources configured")
	}
	return nil, SourceDef{}, fmt.Errorf("all metadata sources failed, last error: %w", lastErr)
}

// SyncToDir 增量下载变更的核心元数据文件到目标目录。
//
// 核心设计约束：
//   - 两级 SHA-256 去重：依次比对 TargetDir 磁盘实际文件与 opts.BundledHashes（embed.FS 内嵌文件），
//     避免重复下载已有资源或将未变更的内嵌 JSON 冗余落盘到用户目录；
//   - Fail-Fast 熔断：并发下载中任一文件重试失败、SHA-256 校验不匹配或写盘失败，立即取消其余任务并返回错误，
//     且不更新本地 manifest.json，防止清单超前于磁盘实际内容；
//   - 原子落盘：所有资源文件与 manifest.json 均通过临时文件 + os.Rename 原子替换，防止中途异常留下半截损坏文件。
func SyncToDir(ctx context.Context, opts SyncOptions) (*SyncResult, error) {
	if opts.Scope == "" {
		opts.Scope = ScopeEndfield
	}
	if opts.TargetDir == "" {
		return nil, fmt.Errorf("target directory is required")
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = 6
	}
	sources := opts.Sources
	if len(sources) == 0 {
		sources = DefaultSources()
	}

	emit := func(p SyncProgress) {
		if opts.OnProgress != nil {
			opts.OnProgress(p)
		}
	}

	client := newSyncHTTPClient(opts.Timeout)
	emit(SyncProgress{
		Stage:   "manifest",
		Message: "正在检查远程 Metadata 清单...",
	})

	remoteRaw, chosenSrc, err := FetchRemoteManifest(ctx, client, sources)
	if err != nil {
		return nil, err
	}

	filtered := FilterCoreManifest(remoteRaw, opts.Scope, chosenSrc.BaseURL)
	result := &SyncResult{
		SourceName:     chosenSrc.Name,
		SourceBaseURL:  chosenSrc.BaseURL,
		PackageVersion: filtered.PackageVersion,
		TotalFiles:     len(filtered.Files),
		DryRun:         opts.DryRun,
	}

	// 读取旧本地清单用于计算过期文件差集及判断 PackageVersion 是否变化。
	var prevLocalManifest *Manifest
	prevManifestPath := filepath.Join(opts.TargetDir, ManifestFileName)
	if rawPrev, err := os.ReadFile(prevManifestPath); err == nil {
		var pm Manifest
		if json.Unmarshal(rawPrev, &pm) == nil {
			prevLocalManifest = &pm
		}
	}

	// 两级 SHA-256 去重：筛选出真正缺失或哈希变化的文件进入下载队列。
	var toDownload []ManifestFile
	for _, f := range filtered.Files {
		expected := strings.ToUpper(strings.TrimSpace(f.SHA256))
		diskPath := filepath.Join(opts.TargetDir, filepath.FromSlash(f.Path))

		// 一级去重：校验 TargetDir 本地磁盘实际文件 SHA-256，防止仅凭旧清单误判已损坏的磁盘文件。
		if _, err := os.Stat(diskPath); err == nil {
			if actual, hashErr := ComputeFileSHA256(diskPath); hashErr == nil && actual == expected {
				result.Skipped++
				continue
			}
		}

		// 二级去重：命中 embed.FS 中已静态嵌入且哈希一致的文件时直接跳过，避免在用户目录重复写盘。
		if opts.BundledHashes != nil {
			if bundledSHA, ok := opts.BundledHashes[f.Path]; ok && strings.EqualFold(bundledSHA, expected) {
				result.Skipped++
				continue
			}
		}

		toDownload = append(toDownload, f)
	}

	// 计算同 Scope 下需清理的过期文件（存在于旧本地清单、但已不在新过滤清单中）。
	var toRemove []string
	if opts.PruneUnused && prevLocalManifest != nil {
		newSet := filtered.BuildFileHashMap()
		for _, oldFile := range prevLocalManifest.Files {
			if oldFile.Scope != opts.Scope {
				continue
			}
			if _, exists := newSet[oldFile.Path]; !exists {
				toRemove = append(toRemove, oldFile.Path)
			}
		}
	}

	if opts.DryRun {
		result.Downloaded = len(toDownload)
		result.Removed = len(toRemove)
		result.Updated = len(toDownload) > 0 || len(toRemove) > 0 ||
			(prevLocalManifest == nil || prevLocalManifest.PackageVersion != filtered.PackageVersion)
		return result, nil
	}

	if err := os.MkdirAll(opts.TargetDir, 0755); err != nil {
		return nil, fmt.Errorf("create target dir: %w", err)
	}

	// 信号量限流并发下载 + Fail-Fast 熔断：任一任务出错即通过 cancel() 中止其余并发请求。
	if len(toDownload) > 0 {
		sem := make(chan struct{}, opts.Concurrency)
		var wg sync.WaitGroup
		var completed atomic.Int32
		var firstErr error
		var errOnce sync.Once

		ctxCancel, cancel := context.WithCancel(ctx)
		defer cancel()

		for _, entry := range toDownload {
			wg.Add(1)
			go func(f ManifestFile) {
				defer wg.Done()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctxCancel.Done():
					return
				}

				fileURL := chosenSrc.BaseURL + "/" + f.Path
				data, dlErr := downloadWithRetry(ctxCancel, client, fileURL, 3)
				if dlErr != nil {
					errOnce.Do(func() {
						firstErr = fmt.Errorf("download %s: %w", f.Path, dlErr)
						cancel()
					})
					return
				}

				expected := strings.ToUpper(strings.TrimSpace(f.SHA256))
				if expected != "" {
					actual := ComputeBytesSHA256(data)
					if actual != expected {
						errOnce.Do(func() {
							firstErr = fmt.Errorf("sha256 mismatch for %s: got %s, want %s", f.Path, actual, expected)
							cancel()
						})
						return
					}
				}

				destPath := filepath.Join(opts.TargetDir, filepath.FromSlash(f.Path))
				if wErr := atomicWriteFile(destPath, data); wErr != nil {
					errOnce.Do(func() {
						firstErr = fmt.Errorf("write %s: %w", f.Path, wErr)
						cancel()
					})
					return
				}

				done := int(completed.Add(1))
				emit(SyncProgress{
					Stage:      "downloading",
					SourceName: chosenSrc.Name,
					Completed:  done,
					Total:      len(toDownload),
					Skipped:    result.Skipped,
					Current:    f.Path,
					Message:    fmt.Sprintf("正在同步素材 (%d/%d): %s", done, len(toDownload), filepath.Base(f.Path)),
				})
			}(entry)
		}
		wg.Wait()
		if firstErr != nil {
			return nil, firstErr
		}
	}

	result.Downloaded = len(toDownload)

	// 仅在全部下载校验通过后执行过期文件清理，并再次经 SanitizeRelPath 防护防止旧清单被篡改导致越界删除。
	for _, rel := range toRemove {
		clean, err := SanitizeRelPath(rel)
		if err != nil {
			continue
		}
		p := filepath.Join(opts.TargetDir, filepath.FromSlash(clean))
		if err := os.Remove(p); err == nil {
			result.Removed++
		}
	}

	// 仅在文件发生变更、首次落盘或版本号变化时原子更新本地 manifest.json，避免无变更同步触发多余写盘。
	manifestChanged := result.Downloaded > 0 || result.Removed > 0 ||
		prevLocalManifest == nil || prevLocalManifest.PackageVersion != filtered.PackageVersion
	if manifestChanged {
		manifestBytes, err := json.MarshalIndent(filtered, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("marshal manifest: %w", err)
		}
		if err := atomicWriteFile(prevManifestPath, manifestBytes); err != nil {
			return nil, fmt.Errorf("write manifest: %w", err)
		}
	}
	result.Updated = manifestChanged

	emit(SyncProgress{
		Stage:      "done",
		SourceName: chosenSrc.Name,
		Completed:  result.Downloaded,
		Total:      result.Downloaded,
		Skipped:    result.Skipped,
		Message:    fmt.Sprintf("Metadata 同步完成（版本 %s，更新 %d 个文件）", filtered.PackageVersion, result.Downloaded),
	})

	return result, nil
}

// downloadWithRetry 对单文件下载执行线性退避重试（间隔 (i+1)*400ms），并在退避期间响应 ctx 取消以配合 Fail-Fast 熔断。
func downloadWithRetry(ctx context.Context, client *http.Client, targetURL string, attempts int) ([]byte, error) {
	var lastErr error
	for i := range attempts {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		data, err := httpGetBytes(ctx, client, targetURL)
		if err == nil {
			return data, nil
		}
		lastErr = err
		if i+1 < attempts {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(i+1) * 400 * time.Millisecond):
			}
		}
	}
	return nil, lastErr
}

func httpGetBytes(ctx context.Context, client *http.Client, targetURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "EndField-Gacha-MetadataSync/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// atomicWriteFile 先写入同目录 .tmp 临时文件再通过 os.Rename 原子覆盖目标路径，
// 避免并发读取或中途异常退出时留下半截损坏文件；重命名失败时主动清理临时文件。
func atomicWriteFile(destPath string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}
	tmpPath := destPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}
