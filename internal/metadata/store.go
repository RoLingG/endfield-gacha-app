// Package metadata 提供终末地游戏元数据的分层存储、增量同步、索引构建与 HTTP 静态资源服务。
//
// 存储架构采用两层回退查找顺序：
//  1. 用户可写目录（{userdata}/metadata）：运行时增量同步落盘的清单、JSON 与核心图片，优先级最高；
//  2. 二进制内嵌 embed.FS（metadata/）：编译期静态打包的 manifest.json、endfield/data/*.json 及 3 张赠礼官图，
//     保证离线首启可用，同时避免将大体积角色/武器/卡池图片打入安装包。
package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// UserMetadataDirName 为用户数据目录下存放运行时元数据缓存的子目录名称。
const UserMetadataDirName = "metadata"

// MetadataStatus 向前端汇报当前生效的元数据版本、数据来源及可用镜像列表。
type MetadataStatus struct {
	PackageVersion string      `json:"packageVersion"`
	GeneratedAt    string      `json:"generatedAt"`
	Source         string      `json:"source"` // "local" | "bundled" | "none"
	LocalDir       string      `json:"localDir"`
	FileCount      int         `json:"fileCount"`
	HasLocalCache  bool        `json:"hasLocalCache"`
	Sources        []SourceDef `json:"sources"`
}

// Manager 管理元数据的分层只读访问与增量同步调度，查找顺序严格为：
//  1. 本地用户目录（{userdata}/metadata），覆盖内嵌资源以支持运行时热更新；
//  2. 编译期静态嵌入的 embed.FS（包含 JSON 索引与 3 张赠礼官图），作为离线兜底。
type Manager struct {
	mu          sync.RWMutex
	userDir     string
	bundledFS   fs.FS
	bundledRoot string // bundledFS 内的根路径前缀，例如 "metadata"
}

// NewManager 创建分层元数据管理器。
// bundledFS 允许传入 nil（例如单元测试或无内嵌资源的 CLI 工具场景）。
func NewManager(userMetadataDir string, bundledFS fs.FS, bundledRoot string) *Manager {
	return &Manager{
		userDir:     userMetadataDir,
		bundledFS:   bundledFS,
		bundledRoot: strings.Trim(bundledRoot, "/"),
	}
}

// UserDir 返回本地可写元数据缓存目录路径。
func (m *Manager) UserDir() string {
	return m.userDir
}

func (m *Manager) bundledPath(rel string) string {
	if m.bundledRoot != "" {
		return m.bundledRoot + "/" + rel
	}
	return rel
}

// ReadFile 按“本地用户目录优先、内嵌 embed.FS 回退”的分层顺序读取元数据文件。
// 路径会先经 SanitizeRelPath 防路径穿越校验；返回值依次为文件字节内容、16 位大写 SHA-256 摘要（用作 HTTP ETag）与错误。
func (m *Manager) ReadFile(relPath string) ([]byte, string, error) {
	clean, err := SanitizeRelPath(relPath)
	if err != nil {
		return nil, "", err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// 优先读取本地覆盖目录，使增量同步的新资源无需重启即可覆盖内嵌版本。
	if m.userDir != "" {
		diskPath := filepath.Join(m.userDir, filepath.FromSlash(clean))
		if data, readErr := os.ReadFile(diskPath); readErr == nil {
			etag := ComputeBytesSHA256(data)[:16]
			return data, etag, nil
		}
	}

	// 本地未命中时回退至编译期内嵌的 embed.FS。
	if m.bundledFS != nil {
		if data, readErr := fs.ReadFile(m.bundledFS, m.bundledPath(clean)); readErr == nil {
			etag := ComputeBytesSHA256(data)[:16]
			return data, etag, nil
		}
	}

	return nil, "", os.ErrNotExist
}

// ReadManifest 加载当前生效的 manifest.json 及其来源标识（"local" | "bundled" | "none"）。
// 优先读取本地用户目录清单；若本地清单不存在、损坏或 Files 为空，则自动回退到内嵌清单。
func (m *Manager) ReadManifest() (*Manifest, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.userDir != "" {
		localPath := filepath.Join(m.userDir, ManifestFileName)
		if data, err := os.ReadFile(localPath); err == nil {
			var mf Manifest
			if json.Unmarshal(data, &mf) == nil && len(mf.Files) > 0 {
				return &mf, "local", nil
			}
		}
	}

	if m.bundledFS != nil {
		if data, err := fs.ReadFile(m.bundledFS, m.bundledPath(ManifestFileName)); err == nil {
			var mf Manifest
			if json.Unmarshal(data, &mf) == nil && len(mf.Files) > 0 {
				return &mf, "bundled", nil
			}
		}
	}

	return nil, "none", os.ErrNotExist
}

// ReadBundledManifest 仅从内嵌 embed.FS 读取静态清单，不查询本地用户目录；不可用时返回 nil。
func (m *Manager) ReadBundledManifest() *Manifest {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.bundledFS == nil {
		return nil
	}
	data, err := fs.ReadFile(m.bundledFS, m.bundledPath(ManifestFileName))
	if err != nil {
		return nil
	}
	var mf Manifest
	if json.Unmarshal(data, &mf) != nil {
		return nil
	}
	return &mf
}

// BundledFileHashes 返回仅包含“实际存在于 embed.FS 且非空”文件的“相对路径 -> 大写 SHA-256”映射。
// 之所以必须逐个 Stat 验证，是因为内嵌的 manifest.json 仍记录了所有核心图片条目，但二进制仅嵌入了 JSON 数据；
// 过滤掉未实际内嵌的图片后，SyncToDir 的二级去重才会正确跳过未变更的 JSON 并下载缺失的核心图片。
func (m *Manager) BundledFileHashes() map[string]string {
	bm := m.ReadBundledManifest()
	if bm == nil || m.bundledFS == nil {
		return nil
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	res := make(map[string]string, len(bm.Files))
	for _, f := range bm.Files {
		clean, err := SanitizeRelPath(f.Path)
		if err != nil {
			continue
		}
		if info, statErr := fs.Stat(m.bundledFS, m.bundledPath(clean)); statErr == nil && !info.IsDir() && info.Size() > 0 {
			res[clean] = strings.ToUpper(strings.TrimSpace(f.SHA256))
		}
	}
	return res
}

// HasAllCoreImagesOnDisk 检查当前生效清单中的所有核心图片是否均已在本地目录或内嵌 FS 中就绪。
// 用于启动期自动同步区分“首次冷启动补图”与“日常增量检查”两种超时预算。
func (m *Manager) HasAllCoreImagesOnDisk() bool {
	mf, _, err := m.ReadManifest()
	if err != nil || mf == nil {
		return false
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	imageCount := 0
	for _, f := range mf.Files {
		if f.Kind != "image" {
			continue
		}
		clean, err := SanitizeRelPath(f.Path)
		if err != nil {
			continue
		}
		imageCount++
		found := false
		if m.userDir != "" {
			diskPath := filepath.Join(m.userDir, filepath.FromSlash(clean))
			if info, statErr := os.Stat(diskPath); statErr == nil && !info.IsDir() && info.Size() > 0 {
				found = true
			}
		}
		if !found && m.bundledFS != nil {
			if info, statErr := fs.Stat(m.bundledFS, m.bundledPath(clean)); statErr == nil && !info.IsDir() && info.Size() > 0 {
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return imageCount > 0
}

// GetStatus 汇总当前生效的元数据版本、来源、本地缓存存在状态及默认镜像列表。
func (m *Manager) GetStatus() MetadataStatus {
	status := MetadataStatus{
		Source:   "none",
		LocalDir: m.userDir,
		Sources:  DefaultSources(),
	}
	if m.userDir != "" {
		if _, err := os.Stat(filepath.Join(m.userDir, ManifestFileName)); err == nil {
			status.HasLocalCache = true
		}
	}
	mf, src, err := m.ReadManifest()
	if err == nil && mf != nil {
		status.PackageVersion = mf.PackageVersion
		status.GeneratedAt = mf.GeneratedAt
		status.Source = src
		status.FileCount = len(mf.Files)
	}
	return status
}

// SyncEndField 执行手动增量同步，将变更的核心元数据更新至 userdata/metadata。
// 若传入 customBaseURL，会将其置为最高优先级镜像源，其后依次回退 ArkMetaData 上游源与自建镜像。
func (m *Manager) SyncEndField(ctx context.Context, customBaseURL string, onProgress func(SyncProgress)) (*SyncResult, error) {
	if m.userDir == "" {
		return nil, fmt.Errorf("user metadata directory not initialized")
	}

	sources := make([]SourceDef, 0, len(DefaultSources())+1)
	if cleanCustom := NormalizeBaseURL(customBaseURL); cleanCustom != "" {
		sources = append(sources, SourceDef{
			ID:      "custom",
			Name:    "Custom Mirror",
			BaseURL: cleanCustom,
		})
	}
	sources = append(sources, DefaultSources()...)

	return SyncToDir(ctx, SyncOptions{
		Scope:         ScopeEndfield,
		TargetDir:     m.userDir,
		Sources:       sources,
		BundledHashes: m.BundledFileHashes(),
		Concurrency:   8,
		PruneUnused:   true,
		Timeout:       25 * time.Second,
		OnProgress:    onProgress,
	})
}

// SyncEndFieldAuto 面向启动 Loading 界面执行有超时边界的增量同步：
//   - 首次启动（核心图片尚未落地）：放宽总预算至 60s（单请求 12s），并发补齐缺失图片至 userdata/metadata/；
//   - 后续启动（核心图片已就绪且清单无变更）：收敛总预算为 12s（单请求 8s），常规网络下约 150-300ms 零下载完成；
//   - 离线或超时时由 Fail-Fast 与原子写盘保证不破坏已有本地缓存。
func (m *Manager) SyncEndFieldAuto(ctx context.Context, onProgress func(SyncProgress)) (*SyncResult, error) {
	return m.syncEndFieldAutoWithSources(ctx, DefaultSources(), onProgress)
}

func (m *Manager) syncEndFieldAutoWithSources(
	ctx context.Context,
	sources []SourceDef,
	onProgress func(SyncProgress),
) (*SyncResult, error) {
	if m.userDir == "" {
		return nil, fmt.Errorf("user metadata directory not initialized")
	}

	needsInitialImages := !m.HasAllCoreImagesOnDisk()
	overallTimeout := 12 * time.Second
	reqTimeout := 8 * time.Second
	if needsInitialImages {
		overallTimeout = 60 * time.Second
		reqTimeout = 12 * time.Second
	}

	// 尊重调用方外部已设置的 Deadline，避免覆盖更严格的取消时限。
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, overallTimeout)
		defer cancel()
	}

	return SyncToDir(ctx, SyncOptions{
		Scope:         ScopeEndfield,
		TargetDir:     m.userDir,
		Sources:       sources,
		BundledHashes: m.BundledFileHashes(),
		Concurrency:   8,
		PruneUnused:   true,
		Timeout:       reqTimeout,
		OnProgress:    onProgress,
	})
}
