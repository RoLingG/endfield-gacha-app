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

const UserMetadataDirName = "metadata"

// MetadataStatus reports current active metadata state to the frontend.
type MetadataStatus struct {
	PackageVersion string      `json:"packageVersion"`
	GeneratedAt    string      `json:"generatedAt"`
	Source         string      `json:"source"` // "local" | "bundled" | "none"
	LocalDir       string      `json:"localDir"`
	FileCount      int         `json:"fileCount"`
	HasLocalCache  bool        `json:"hasLocalCache"`
	Sources        []SourceDef `json:"sources"`
}

// Manager provides layered access to metadata assets:
//  1. User local directory ({userdata}/metadata) — populated by runtime incremental sync
//  2. Embedded fallback FS (bundled metadata/) — built into the binary (JSON indexes only)
type Manager struct {
	mu          sync.RWMutex
	userDir     string
	bundledFS   fs.FS
	bundledRoot string // prefix inside bundledFS, e.g. "metadata"
}

// NewManager creates a layered metadata manager.
// bundledFS may be nil in unit tests or headless tools.
func NewManager(userMetadataDir string, bundledFS fs.FS, bundledRoot string) *Manager {
	return &Manager{
		userDir:     userMetadataDir,
		bundledFS:   bundledFS,
		bundledRoot: strings.Trim(bundledRoot, "/"),
	}
}

// UserDir returns the local writable metadata directory path.
func (m *Manager) UserDir() string {
	return m.userDir
}

func (m *Manager) bundledPath(rel string) string {
	if m.bundledRoot != "" {
		return m.bundledRoot + "/" + rel
	}
	return rel
}

// ReadFile reads a metadata file with layered lookup (local userDir first, bundledFS fallback).
// Returns file bytes, an ETag token (short SHA256 or mtime-size), and error.
func (m *Manager) ReadFile(relPath string) ([]byte, string, error) {
	clean, err := SanitizeRelPath(relPath)
	if err != nil {
		return nil, "", err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// 1. Check user local override directory first.
	if m.userDir != "" {
		diskPath := filepath.Join(m.userDir, filepath.FromSlash(clean))
		if data, readErr := os.ReadFile(diskPath); readErr == nil {
			etag := ComputeBytesSHA256(data)[:16]
			return data, etag, nil
		}
	}

	// 2. Fallback to embedded bundled FS.
	if m.bundledFS != nil {
		if data, readErr := fs.ReadFile(m.bundledFS, m.bundledPath(clean)); readErr == nil {
			etag := ComputeBytesSHA256(data)[:16]
			return data, etag, nil
		}
	}

	return nil, "", os.ErrNotExist
}

// ReadManifest loads the active manifest (prefers userDir/manifest.json if present,
// otherwise falls back to bundledFS/manifest.json).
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

// ReadBundledManifest loads only the embedded manifest.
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

// BundledFileHashes returns relPath -> SHA256 ONLY for files that actually exist inside bundledFS.
// When the binary embeds only JSON metadata (manifest.json + endfield/data/*.json), image files
// listed in manifest.json are excluded so SyncToDir downloads them to userdata/metadata/.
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

// HasAllCoreImagesOnDisk checks whether every image listed in the active manifest
// already exists on local disk (or in bundledFS).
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

// HasAllGiftIconsOnDisk checks whether every gift icon referenced by the active
// GiftIndex exists on local disk (or in bundledFS).
func (m *Manager) HasAllGiftIconsOnDisk() bool {
	m.mu.RLock()
	userDir := m.userDir
	bundledFS := m.bundledFS
	bundledRoot := m.bundledRoot
	m.mu.RUnlock()

	return HasAllGiftIconsAvailable(userDir, bundledFS, bundledRoot)
}

// GetStatus returns current metadata version and source status.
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

// SyncEndField incrementally updates userdata/metadata from remote mirrors (manual sync).
// Primary source is bhaoo/ArkMetaData with RoLingG/endfield-gacha-app as fallback mirror;
// supplemental EndField gift assets are synced afterwards with index-based fallback.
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

	res, err := SyncToDir(ctx, SyncOptions{
		Scope:         ScopeEndfield,
		TargetDir:     m.userDir,
		Sources:       sources,
		BundledHashes: m.BundledFileHashes(),
		Concurrency:   8,
		PruneUnused:   true,
		Timeout:       25 * time.Second,
		OnProgress:    onProgress,
	})
	if err != nil {
		return nil, err
	}

	// Supplemental automated gift metadata sync; if GameData tables fail, fall back
	// to syncing missing icons listed in the existing/bundled gifts.json.
	giftOpts := GiftSyncOptions{
		TargetDir:   m.userDir,
		BundledFS:   m.bundledFS,
		BundledRoot: m.bundledRoot,
		Concurrency: 8,
		PruneUnused: true,
		Timeout:     20 * time.Second,
		OnProgress:  onProgress,
	}
	giftRes, giftErr := SyncEndFieldGifts(ctx, giftOpts)
	if giftErr != nil {
		giftRes, _ = SyncGiftIconsFromExistingIndex(ctx, giftOpts)
	}
	mergeGiftSyncResult(res, giftRes)

	return res, nil
}

// SyncEndFieldAuto runs a fast, bounded incremental sync designed for the Loading screen:
//   - On first launch (when images are not yet cached on disk), downloads missing core & gift
//     images concurrently into userdata/metadata/ with a 60s overall budget.
//   - On subsequent launches (all images already on disk & manifest unchanged), skips the 3 MB
//     ItemTable.json check so Loading finishes in ~150-300ms.
//   - Never panics or corrupts local files if offline or timed out.
func (m *Manager) SyncEndFieldAuto(ctx context.Context, onProgress func(SyncProgress)) (*SyncResult, error) {
	return m.syncEndFieldAutoWithSources(ctx, DefaultSources(), DefaultGiftDataSources(), DefaultGiftIconSources(), onProgress)
}

func (m *Manager) syncEndFieldAutoWithSources(
	ctx context.Context,
	sources []SourceDef,
	giftDataSources []SourceDef,
	giftIconSources []GiftIconSourceDef,
	onProgress func(SyncProgress),
) (*SyncResult, error) {
	if m.userDir == "" {
		return nil, fmt.Errorf("user metadata directory not initialized")
	}

	needsInitialImages := !m.HasAllCoreImagesOnDisk() || !m.HasAllGiftIconsOnDisk()
	overallTimeout := 12 * time.Second
	reqTimeout := 8 * time.Second
	if needsInitialImages {
		overallTimeout = 60 * time.Second
		reqTimeout = 12 * time.Second
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, overallTimeout)
		defer cancel()
	}

	bundledVersion := ""
	if bm := m.ReadBundledManifest(); bm != nil {
		bundledVersion = bm.PackageVersion
	}

	res, err := SyncToDir(ctx, SyncOptions{
		Scope:         ScopeEndfield,
		TargetDir:     m.userDir,
		Sources:       sources,
		BundledHashes: m.BundledFileHashes(),
		Concurrency:   8,
		PruneUnused:   true,
		Timeout:       reqTimeout,
		OnProgress:    onProgress,
	})
	if err != nil {
		return nil, err
	}

	allGiftsPresent := m.HasAllGiftIconsOnDisk()
	versionMatchesBundled := bundledVersion != "" && res.PackageVersion == bundledVersion

	// Fast-path: core manifest unchanged AND all gift icons already on disk -> skip 3 MB ItemTable.json.
	if !res.Updated && res.Downloaded == 0 && allGiftsPresent {
		return res, nil
	}

	giftOpts := GiftSyncOptions{
		TargetDir:   m.userDir,
		DataSources: giftDataSources,
		IconSources: giftIconSources,
		BundledFS:   m.bundledFS,
		BundledRoot: m.bundledRoot,
		Concurrency: 8,
		PruneUnused: true,
		Timeout:     reqTimeout,
		OnProgress:  onProgress,
	}

	var giftRes *GiftSyncResult
	if versionMatchesBundled {
		// Bundled gifts.json already matches this upstream release — just download missing gift PNGs
		// directly (skips the 3 MB ItemTable.json for a much faster first launch).
		if !allGiftsPresent {
			giftRes, _ = SyncGiftIconsFromExistingIndex(ctx, giftOpts)
		}
	} else {
		// Remote manifest is newer than the binary's bundled release -> sync full gift tables,
		// falling back to existing index icons if GameData channels are temporarily unreachable.
		var giftErr error
		giftRes, giftErr = SyncEndFieldGifts(ctx, giftOpts)
		if giftErr != nil {
			giftRes, _ = SyncGiftIconsFromExistingIndex(ctx, giftOpts)
		}
	}
	mergeGiftSyncResult(res, giftRes)

	return res, nil
}

func mergeGiftSyncResult(res *SyncResult, giftRes *GiftSyncResult) {
	if res == nil || giftRes == nil {
		return
	}
	res.TotalFiles += giftRes.TotalIcons
	res.Downloaded += giftRes.Downloaded
	res.Skipped += giftRes.Skipped
	res.Removed += giftRes.Removed
	if giftRes.Updated {
		res.Updated = true
	}
}
