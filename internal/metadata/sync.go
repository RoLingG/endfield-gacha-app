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

// SyncProgress reports incremental download progress to CLI or Wails frontend.
type SyncProgress struct {
	Stage      string `json:"stage"` // "manifest" | "downloading" | "verifying" | "done"
	SourceName string `json:"sourceName"`
	Completed  int    `json:"completed"`
	Total      int    `json:"total"`
	Skipped    int    `json:"skipped"`
	Current    string `json:"current"`
	Message    string `json:"message"`
}

// SyncResult summarizes an incremental metadata sync run.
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

// SyncOptions configures SyncToDir behavior.
type SyncOptions struct {
	Scope             string
	TargetDir         string
	Sources           []SourceDef
	BundledHashes     map[string]string // Optional: files already satisfied by embed.FS with matching SHA256
	Concurrency       int
	DryRun            bool
	PruneUnused       bool // Remove stale files in TargetDir that are no longer in filtered manifest
	Timeout           time.Duration
	OnProgress        func(SyncProgress)
	SkipDiskHashCheck bool // Only compare manifest hashes (false = verify actual disk SHA256)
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

// FetchRemoteManifest fetches manifest.json by trying sources in order until one succeeds.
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

// SyncToDir incrementally downloads changed core metadata files into TargetDir.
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

	// Read previous local manifest if available to detect stale files and version delta.
	var prevLocalManifest *Manifest
	prevManifestPath := filepath.Join(opts.TargetDir, ManifestFileName)
	if rawPrev, err := os.ReadFile(prevManifestPath); err == nil {
		var pm Manifest
		if json.Unmarshal(rawPrev, &pm) == nil {
			prevLocalManifest = &pm
		}
	}

	// Determine which files need downloading.
	var toDownload []ManifestFile
	for _, f := range filtered.Files {
		expected := strings.ToUpper(strings.TrimSpace(f.SHA256))
		diskPath := filepath.Join(opts.TargetDir, filepath.FromSlash(f.Path))

		// 1) Already on disk in TargetDir with matching SHA-256?
		if _, err := os.Stat(diskPath); err == nil {
			if actual, hashErr := ComputeFileSHA256(diskPath); hashErr == nil && actual == expected {
				result.Skipped++
				continue
			}
		}

		// 2) For runtime client sync: already present in bundled embed.FS with identical SHA-256?
		//    Skip downloading redundant unchanged assets to userdata/metadata/.
		if opts.BundledHashes != nil {
			if bundledSHA, ok := opts.BundledHashes[f.Path]; ok && strings.EqualFold(bundledSHA, expected) {
				result.Skipped++
				continue
			}
		}

		toDownload = append(toDownload, f)
	}

	// Compute stale files (present in previous local manifest but absent from new filtered manifest).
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

	// Concurrent download with semaphore.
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

	// Remove stale files if requested.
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

	// Write filtered manifest atomically if anything changed or manifest doesn't exist yet.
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

func downloadWithRetry(ctx context.Context, client *http.Client, targetURL string, attempts int) ([]byte, error) {
	var lastErr error
	for i := 0; i < attempts; i++ {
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
