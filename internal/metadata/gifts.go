package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	GiftMetadataRelPath = "endfield/data/gifts.json"
	GiftImageDirRel     = "endfield/images/gift"
	GiftSchemaVersion   = 1
)

// GiftIconSourceDef describes a remote icon CDN template for Endfield gift item PNG/WebP assets.
type GiftIconSourceDef struct {
	ID          string
	Name        string
	URLTemplate string // e.g. "https://endfieldtools.dev/assets/images/endfield/itemiconbig/%s.png"
	Ext         string // ".png" | ".webp"
}

// DefaultGiftDataSources returns automated upstream GameData table mirrors for Endfield gift resolution.
// Primary channel follows DuskXi/ArkRecord-Web (555me/beyondGameData), with rmxlinux/EndfieldData as fallback.
func DefaultGiftDataSources() []SourceDef {
	return []SourceDef{
		{
			ID:      "beyondgamedata-jsdelivr",
			Name:    "beyondGameData (jsDelivr)",
			BaseURL: "https://cdn.jsdelivr.net/gh/555me/beyondGameData@main/tableCfg",
		},
		{
			ID:      "beyondgamedata-github",
			Name:    "beyondGameData (GitHub)",
			BaseURL: "https://raw.githubusercontent.com/555me/beyondGameData/main/tableCfg",
		},
		{
			ID:      "endfielddata-jsdelivr",
			Name:    "EndfieldData (jsDelivr)",
			BaseURL: "https://cdn.jsdelivr.net/gh/rmxlinux/EndfieldData@main/TableCfg",
		},
		{
			ID:      "endfielddata-github",
			Name:    "EndfieldData (GitHub)",
			BaseURL: "https://raw.githubusercontent.com/rmxlinux/EndfieldData/main/TableCfg",
		},
	}
}

// UpstreamGiftIconSources returns upstream CDN sources keyed by ItemTable.iconId
// (used by CI / CLI sync tools to populate metadata/endfield/images/gift/).
func UpstreamGiftIconSources() []GiftIconSourceDef {
	return []GiftIconSourceDef{
		{
			ID:          "endfieldtools-png",
			Name:        "endfieldtools.dev (PNG)",
			URLTemplate: "https://endfieldtools.dev/assets/images/endfield/itemiconbig/%s.png",
			Ext:         ".png",
		},
		{
			ID:          "dotgg-webp",
			Name:        "static.dotgg.gg (WebP)",
			URLTemplate: "https://static.dotgg.gg/endfield/item/%s.webp",
			Ext:         ".webp",
		},
	}
}

// DefaultGiftIconSources returns runtime item icon sources keyed by ItemTable.iconId,
// appending RoLingG/endfield-gacha-app (jsDelivr + GitHub Raw) as high-availability fallbacks.
func DefaultGiftIconSources() []GiftIconSourceDef {
	sources := UpstreamGiftIconSources()
	sources = append(sources,
		GiftIconSourceDef{
			ID:          "self-mirror-gift-jsdelivr",
			Name:        "EndField App Mirror Gift (jsDelivr)",
			URLTemplate: "https://cdn.jsdelivr.net/gh/RoLingG/endfield-gacha-app@main/metadata/endfield/images/gift/%s.png",
			Ext:         ".png",
		},
		GiftIconSourceDef{
			ID:          "self-mirror-gift-github",
			Name:        "EndField App Mirror Gift (GitHub)",
			URLTemplate: "https://raw.githubusercontent.com/RoLingG/endfield-gacha-app/main/metadata/endfield/images/gift/%s.png",
			Ext:         ".png",
		},
	)
	return sources
}

// GiftIndex maps Endfield gacha gift records (gift_intel_book, gift_operator_token,
// gift_weapon_box, gift_weapon) to local /metadata/ asset paths or ArkMetaData weapon IDs.
type GiftIndex struct {
	SchemaVersion          int               `json:"schemaVersion"`
	GeneratedAt            string            `json:"generatedAt,omitempty"`
	Source                 string            `json:"source,omitempty"`
	IntelBookIcon          string            `json:"intelBookIcon,omitempty"`
	JointTokenBoxIcon      string            `json:"jointTokenBoxIcon,omitempty"`
	DefaultWeaponBoxIcon   string            `json:"defaultWeaponBoxIcon,omitempty"`
	CharPoolIntelBookIcons map[string]string `json:"charPoolIntelBookIcons,omitempty"`
	CharPoolTokenIcons     map[string]string `json:"charPoolTokenIcons,omitempty"`
	CharTokenIcons         map[string]string `json:"charTokenIcons,omitempty"`
	WeaponPoolBoxIcons     map[string]string `json:"weaponPoolBoxIcons,omitempty"`
	WeaponPoolGiftWeapons  map[string]string `json:"weaponPoolGiftWeapons,omitempty"`
	IconHashes             map[string]string `json:"iconHashes,omitempty"`
}

// GiftSyncOptions configures SyncEndFieldGifts.
type GiftSyncOptions struct {
	TargetDir   string
	DataSources []SourceDef
	IconSources []GiftIconSourceDef
	BundledFS   fs.FS  // Optional: already-bundled embed.FS to avoid redundant downloads at runtime
	BundledRoot string // Optional prefix inside BundledFS, e.g. "metadata"
	Concurrency int
	DryRun      bool
	PruneUnused bool
	Timeout     time.Duration
	OnProgress  func(SyncProgress)
}

// GiftSyncResult summarizes a supplemental EndField gift metadata sync run.
type GiftSyncResult struct {
	SourceName string `json:"sourceName"`
	TotalIcons int    `json:"totalIcons"`
	Downloaded int    `json:"downloaded"`
	Skipped    int    `json:"skipped"`
	Removed    int    `json:"removed"`
	Updated    bool   `json:"updated"`
	DryRun     bool   `json:"dryRun"`
}

type rawGachaCharPoolTableEntry struct {
	ID                      string   `json:"id"`
	TestimonialRewardItemID string   `json:"testimonialRewardItemId"`
	IntervalAutoRewardIds   []string `json:"intervalAutoRewardIds"`
	UpCharIds               []string `json:"upCharIds"`
}

type rawGachaWeaponPoolTableEntry struct {
	ID                    string   `json:"id"`
	IntervalAutoRewardIds []string `json:"intervalAutoRewardIds"`
	UpWeaponIds           []string `json:"upWeaponIds"`
}

type rawItemTableEntry struct {
	IconID string `json:"iconId"`
}

// HasAllGiftIconsAvailable checks whether every icon referenced by the active
// GiftIndex (local or bundled) already exists on disk or in bundledFS.
func HasAllGiftIconsAvailable(targetDir string, bundledFS fs.FS, bundledRoot string) bool {
	idx := readExistingGiftIndex(targetDir, bundledFS, bundledRoot)
	iconIDs := collectGiftIconIDs(idx)
	if len(iconIDs) == 0 {
		return false
	}
	for _, iconID := range iconIDs {
		if _, _, found := findExistingGiftIcon(targetDir, bundledFS, bundledRoot, iconID); !found {
			return false
		}
	}
	return true
}

// SyncGiftIconsFromExistingIndex downloads missing gift icons referenced by the
// existing local or bundled gifts.json directly from IconSources (including the
// RoLingG/endfield-gacha-app mirror) without fetching the 3 MB upstream ItemTable.json.
func SyncGiftIconsFromExistingIndex(ctx context.Context, opts GiftSyncOptions) (*GiftSyncResult, error) {
	if opts.TargetDir == "" {
		return nil, fmt.Errorf("target directory is required")
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = 6
	}
	iconSources := opts.IconSources
	if len(iconSources) == 0 {
		iconSources = DefaultGiftIconSources()
	}

	idx := readExistingGiftIndex(opts.TargetDir, opts.BundledFS, opts.BundledRoot)
	iconIDs := collectGiftIconIDs(idx)
	if len(iconIDs) == 0 {
		return nil, fmt.Errorf("no existing gifts index available")
	}

	emit := func(p SyncProgress) {
		if opts.OnProgress != nil {
			opts.OnProgress(p)
		}
	}

	result := &GiftSyncResult{
		SourceName: "Bundled Gift Index",
		TotalIcons: len(iconIDs),
		DryRun:     opts.DryRun,
	}

	var toDownload []string
	for _, iconID := range iconIDs {
		if _, _, found := findExistingGiftIcon(opts.TargetDir, opts.BundledFS, opts.BundledRoot, iconID); found {
			result.Skipped++
			continue
		}
		toDownload = append(toDownload, iconID)
	}

	if len(toDownload) == 0 || opts.DryRun {
		if opts.DryRun {
			result.Downloaded = len(toDownload)
			result.Updated = len(toDownload) > 0
		}
		return result, nil
	}

	client := newSyncHTTPClient(opts.Timeout)
	sem := make(chan struct{}, opts.Concurrency)
	var wg sync.WaitGroup
	var completed atomic.Int32
	var downloadedCount atomic.Int32

	for _, id := range toDownload {
		wg.Add(1)
		go func(iconID string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}

			data, ext, dlErr := downloadGiftIcon(ctx, client, iconID, iconSources)
			if dlErr != nil {
				return
			}
			rel := path.Join(GiftImageDirRel, iconID+ext)
			destPath := filepath.Join(opts.TargetDir, filepath.FromSlash(rel))
			if wErr := atomicWriteFile(destPath, data); wErr != nil {
				return
			}

			downloadedCount.Add(1)
			done := int(completed.Add(1))
			emit(SyncProgress{
				Stage:      "downloading",
				SourceName: result.SourceName,
				Completed:  done,
				Total:      len(toDownload),
				Skipped:    result.Skipped,
				Current:    rel,
				Message:    fmt.Sprintf("正在同步赠礼图标 (%d/%d): %s", done, len(toDownload), iconID+ext),
			})
		}(id)
	}
	wg.Wait()

	result.Downloaded = int(downloadedCount.Load())
	result.Updated = result.Downloaded > 0
	return result, nil
}

// SyncEndFieldGifts fetches automated Endfield gacha tables (GachaCharPoolTable,
// GachaWeaponPoolTable, ItemTable), resolves every pool's gift item iconId, downloads
// missing gift icons into TargetDir/endfield/images/gift/, and writes endfield/data/gifts.json.
func SyncEndFieldGifts(ctx context.Context, opts GiftSyncOptions) (*GiftSyncResult, error) {
	if opts.TargetDir == "" {
		return nil, fmt.Errorf("target directory is required")
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = 6
	}
	dataSources := opts.DataSources
	if len(dataSources) == 0 {
		dataSources = DefaultGiftDataSources()
	}
	iconSources := opts.IconSources
	if len(iconSources) == 0 {
		iconSources = DefaultGiftIconSources()
	}

	emit := func(p SyncProgress) {
		if opts.OnProgress != nil {
			opts.OnProgress(p)
		}
	}

	client := newSyncHTTPClient(opts.Timeout)
	emit(SyncProgress{
		Stage:   "manifest",
		Message: "正在检查终末地赠礼素材表...",
	})

	charPools, weaponPools, items, chosenSrc, err := fetchGiftTables(ctx, client, dataSources)
	if err != nil {
		return nil, err
	}

	// 1. Resolve logical iconID mappings from game tables.
	charPoolIntelIcons := make(map[string]string)
	charPoolTokenIcons := make(map[string]string)
	charTokenIcons := make(map[string]string)
	weaponPoolBoxIcons := make(map[string]string)
	weaponPoolGiftWeapons := make(map[string]string)
	requiredIconIDs := make(map[string]struct{})

	intelBookIconID := ""
	jointTokenBoxIconID := ""
	defaultWeaponBoxIconID := ""

	for poolID, pool := range charPools {
		if poolID == "" {
			poolID = pool.ID
		}
		if poolID == "" {
			continue
		}
		if itemID := strings.TrimSpace(pool.TestimonialRewardItemID); itemID != "" {
			if iconID := strings.TrimSpace(items[itemID].IconID); iconID != "" {
				charPoolIntelIcons[poolID] = iconID
				requiredIconIDs[iconID] = struct{}{}
				if intelBookIconID == "" {
					intelBookIconID = iconID
				}
			}
		}
		for _, rewardID := range pool.IntervalAutoRewardIds {
			itemID, iconID := resolveRewardItemIcon(rewardID, items)
			if iconID == "" {
				continue
			}
			charPoolTokenIcons[poolID] = iconID
			requiredIconIDs[iconID] = struct{}{}

			if strings.HasPrefix(itemID, "item_charpotentialup_") {
				charID := strings.TrimPrefix(itemID, "item_charpotentialup_")
				if charID != "" {
					charTokenIcons[charID] = iconID
				}
			} else if strings.Contains(strings.ToLower(iconID), "joint") || strings.HasPrefix(poolID, "joint_") {
				if jointTokenBoxIconID == "" {
					jointTokenBoxIconID = iconID
				}
			}
		}
	}

	weaponBoxIDsSorted := make([]string, 0)
	for poolID, pool := range weaponPools {
		if poolID == "" {
			poolID = pool.ID
		}
		if poolID == "" {
			continue
		}
		for _, rewardID := range pool.IntervalAutoRewardIds {
			// Direct weapon reward (gift_weapon): reward_payshop_wpn_* -> reuses ArkMetaData weapon icon.
			if wpnID := extractGiftWeaponID(rewardID); wpnID != "" {
				weaponPoolGiftWeapons[poolID] = wpnID
				continue
			}
			_, iconID := resolveRewardItemIcon(rewardID, items)
			if iconID == "" {
				continue
			}
			weaponPoolBoxIcons[poolID] = iconID
			requiredIconIDs[iconID] = struct{}{}
			weaponBoxIDsSorted = append(weaponBoxIDsSorted, iconID)
		}
		if _, ok := weaponPoolGiftWeapons[poolID]; !ok && len(pool.UpWeaponIds) > 0 && pool.UpWeaponIds[0] != "" {
			weaponPoolGiftWeapons[poolID] = pool.UpWeaponIds[0]
		}
	}

	if intelBookIconID == "" {
		if entry, ok := items["item_gacha_introletter_1_0_1"]; ok && entry.IconID != "" {
			intelBookIconID = entry.IconID
			requiredIconIDs[intelBookIconID] = struct{}{}
		}
	}
	sort.Strings(weaponBoxIDsSorted)
	for _, candidate := range weaponBoxIDsSorted {
		if candidate == "item_case_wpn_selfselect_gahca_0_1" {
			defaultWeaponBoxIconID = candidate
			break
		}
	}
	if defaultWeaponBoxIconID == "" && len(weaponBoxIDsSorted) > 0 {
		defaultWeaponBoxIconID = weaponBoxIDsSorted[0]
	}

	// 2. Determine which icons already exist locally or in bundled embed.FS vs need downloading.
	sortedIconIDs := make([]string, 0, len(requiredIconIDs))
	for iconID := range requiredIconIDs {
		sortedIconIDs = append(sortedIconIDs, iconID)
	}
	sort.Strings(sortedIconIDs)

	iconRelPath := make(map[string]string, len(sortedIconIDs))
	iconHashes := make(map[string]string, len(sortedIconIDs))
	var toDownload []string

	result := &GiftSyncResult{
		SourceName: chosenSrc.Name,
		TotalIcons: len(sortedIconIDs),
		DryRun:     opts.DryRun,
	}

	for _, iconID := range sortedIconIDs {
		if existingRel, hash, found := findExistingGiftIcon(opts.TargetDir, opts.BundledFS, opts.BundledRoot, iconID); found {
			iconRelPath[iconID] = existingRel
			if hash != "" {
				iconHashes[existingRel] = hash
			}
			result.Skipped++
			continue
		}
		toDownload = append(toDownload, iconID)
	}

	// 3. Download missing icons concurrently.
	if len(toDownload) > 0 && !opts.DryRun {
		sem := make(chan struct{}, opts.Concurrency)
		var wg sync.WaitGroup
		var mu sync.Mutex
		var completed atomic.Int32
		var downloadedCount atomic.Int32

		for _, id := range toDownload {
			wg.Add(1)
			go func(iconID string) {
				defer wg.Done()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					return
				}

				data, ext, dlErr := downloadGiftIcon(ctx, client, iconID, iconSources)
				if dlErr != nil {
					return
				}
				rel := path.Join(GiftImageDirRel, iconID+ext)
				destPath := filepath.Join(opts.TargetDir, filepath.FromSlash(rel))
				if wErr := atomicWriteFile(destPath, data); wErr != nil {
					return
				}
				hash := ComputeBytesSHA256(data)
				if len(hash) > 8 {
					hash = hash[:8]
				}

				mu.Lock()
				iconRelPath[iconID] = rel
				iconHashes[rel] = hash
				mu.Unlock()

				downloadedCount.Add(1)
				done := int(completed.Add(1))
				emit(SyncProgress{
					Stage:      "downloading",
					SourceName: chosenSrc.Name,
					Completed:  done,
					Total:      len(toDownload),
					Skipped:    result.Skipped,
					Current:    rel,
					Message:    fmt.Sprintf("正在同步赠礼图标 (%d/%d): %s", done, len(toDownload), iconID+ext),
				})
			}(id)
		}
		wg.Wait()
		result.Downloaded = int(downloadedCount.Load())
	} else if opts.DryRun {
		result.Downloaded = len(toDownload)
		for _, iconID := range toDownload {
			iconRelPath[iconID] = path.Join(GiftImageDirRel, iconID+".png")
		}
	}

	// 4. Construct normalized GiftIndex with /metadata/-relative paths.
	giftIdx := &GiftIndex{
		SchemaVersion:          GiftSchemaVersion,
		GeneratedAt:            time.Now().UTC().Format(time.RFC3339),
		Source:                 chosenSrc.Name,
		IntelBookIcon:          iconRelPath[intelBookIconID],
		JointTokenBoxIcon:      iconRelPath[jointTokenBoxIconID],
		DefaultWeaponBoxIcon:   iconRelPath[defaultWeaponBoxIconID],
		CharPoolIntelBookIcons: mapIconIDsToPaths(charPoolIntelIcons, iconRelPath),
		CharPoolTokenIcons:     mapIconIDsToPaths(charPoolTokenIcons, iconRelPath),
		CharTokenIcons:         mapIconIDsToPaths(charTokenIcons, iconRelPath),
		WeaponPoolBoxIcons:     mapIconIDsToPaths(weaponPoolBoxIcons, iconRelPath),
		WeaponPoolGiftWeapons:  weaponPoolGiftWeapons,
		IconHashes:             iconHashes,
	}

	// Compare against active existing gifts.json (local or bundled) ignoring GeneratedAt.
	prevIdx := readExistingGiftIndex(opts.TargetDir, opts.BundledFS, opts.BundledRoot)
	indexChanged := !giftIndexEquivalent(prevIdx, giftIdx)

	// 5. Prune obsolete files under TargetDir/endfield/images/gift/ if requested.
	var toRemove []string
	if opts.PruneUnused {
		giftDir := filepath.Join(opts.TargetDir, filepath.FromSlash(GiftImageDirRel))
		if entries, err := os.ReadDir(giftDir); err == nil {
			keep := make(map[string]bool, len(iconRelPath))
			for _, rel := range iconRelPath {
				keep[path.Base(rel)] = true
			}
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				if !keep[e.Name()] {
					toRemove = append(toRemove, filepath.Join(giftDir, e.Name()))
				}
			}
		}
	}

	if opts.DryRun {
		result.Removed = len(toRemove)
		result.Updated = result.Downloaded > 0 || result.Removed > 0 || indexChanged
		return result, nil
	}

	for _, fullPath := range toRemove {
		if err := os.Remove(fullPath); err == nil {
			result.Removed++
		}
	}

	if indexChanged || result.Downloaded > 0 || result.Removed > 0 {
		data, err := json.MarshalIndent(giftIdx, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("marshal gifts index: %w", err)
		}
		destPath := filepath.Join(opts.TargetDir, filepath.FromSlash(GiftMetadataRelPath))
		if err := atomicWriteFile(destPath, data); err != nil {
			return nil, fmt.Errorf("write gifts index: %w", err)
		}
		result.Updated = true
	}

	return result, nil
}

func collectGiftIconIDs(idx *GiftIndex) []string {
	if idx == nil {
		return nil
	}
	seen := make(map[string]struct{})
	addRel := func(rel string) {
		rel = strings.TrimSpace(strings.TrimPrefix(rel, "/"))
		if rel == "" {
			return
		}
		base := path.Base(rel)
		ext := path.Ext(base)
		id := strings.TrimSuffix(base, ext)
		if id != "" {
			seen[id] = struct{}{}
		}
	}

	addRel(idx.IntelBookIcon)
	addRel(idx.JointTokenBoxIcon)
	addRel(idx.DefaultWeaponBoxIcon)
	for _, rel := range idx.CharPoolIntelBookIcons {
		addRel(rel)
	}
	for _, rel := range idx.CharPoolTokenIcons {
		addRel(rel)
	}
	for _, rel := range idx.CharTokenIcons {
		addRel(rel)
	}
	for _, rel := range idx.WeaponPoolBoxIcons {
		addRel(rel)
	}
	for rel := range idx.IconHashes {
		addRel(rel)
	}

	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func fetchGiftTables(
	ctx context.Context,
	client *http.Client,
	sources []SourceDef,
) (
	map[string]rawGachaCharPoolTableEntry,
	map[string]rawGachaWeaponPoolTableEntry,
	map[string]rawItemTableEntry,
	SourceDef,
	error,
) {
	var lastErr error
	for _, src := range sources {
		base := NormalizeBaseURL(src.BaseURL)
		if base == "" {
			continue
		}
		charRaw, err := downloadWithRetry(ctx, client, base+"/GachaCharPoolTable.json", 2)
		if err != nil {
			lastErr = fmt.Errorf("%s GachaCharPoolTable: %w", src.Name, err)
			continue
		}
		wpnRaw, err := downloadWithRetry(ctx, client, base+"/GachaWeaponPoolTable.json", 2)
		if err != nil {
			lastErr = fmt.Errorf("%s GachaWeaponPoolTable: %w", src.Name, err)
			continue
		}
		itemRaw, err := downloadWithRetry(ctx, client, base+"/ItemTable.json", 2)
		if err != nil {
			lastErr = fmt.Errorf("%s ItemTable: %w", src.Name, err)
			continue
		}

		var charPools map[string]rawGachaCharPoolTableEntry
		if err := json.Unmarshal(charRaw, &charPools); err != nil || len(charPools) == 0 {
			lastErr = fmt.Errorf("%s parse GachaCharPoolTable: %v", src.Name, err)
			continue
		}
		var weaponPools map[string]rawGachaWeaponPoolTableEntry
		if err := json.Unmarshal(wpnRaw, &weaponPools); err != nil || len(weaponPools) == 0 {
			lastErr = fmt.Errorf("%s parse GachaWeaponPoolTable: %v", src.Name, err)
			continue
		}
		var items map[string]rawItemTableEntry
		if err := json.Unmarshal(itemRaw, &items); err != nil || len(items) == 0 {
			lastErr = fmt.Errorf("%s parse ItemTable: %v", src.Name, err)
			continue
		}

		src.BaseURL = base
		return charPools, weaponPools, items, src, nil
	}
	if lastErr == nil {
		return nil, nil, nil, SourceDef{}, fmt.Errorf("no valid gift data sources configured")
	}
	return nil, nil, nil, SourceDef{}, fmt.Errorf("all gift data sources failed, last error: %w", lastErr)
}

func resolveRewardItemIcon(rewardID string, items map[string]rawItemTableEntry) (string, string) {
	rid := strings.TrimSpace(rewardID)
	if rid == "" {
		return "", ""
	}
	var candidates []string
	if strings.HasPrefix(rid, "reward_payshop_") {
		s := strings.TrimPrefix(rid, "reward_payshop_")
		candidates = append(candidates, s, "item_"+s)
	}
	if strings.HasPrefix(rid, "reward_") {
		s := strings.TrimPrefix(rid, "reward_")
		candidates = append(candidates, s, "item_"+s)
	}
	candidates = append(candidates, rid)

	for _, c := range candidates {
		if entry, ok := items[c]; ok && strings.TrimSpace(entry.IconID) != "" {
			return c, strings.TrimSpace(entry.IconID)
		}
	}
	return "", ""
}

func extractGiftWeaponID(rewardID string) string {
	rid := strings.TrimSpace(rewardID)
	for _, prefix := range []string{"reward_payshop_", "reward_"} {
		if strings.HasPrefix(rid, prefix) {
			rest := strings.TrimPrefix(rid, prefix)
			if strings.HasPrefix(rest, "wpn_") {
				return rest
			}
		}
	}
	if strings.HasPrefix(rid, "wpn_") {
		return rid
	}
	return ""
}

func findExistingGiftIcon(targetDir string, bundledFS fs.FS, bundledRoot, iconID string) (string, string, bool) {
	for _, ext := range []string{".png", ".webp"} {
		rel := path.Join(GiftImageDirRel, iconID+ext)
		if targetDir != "" {
			diskPath := filepath.Join(targetDir, filepath.FromSlash(rel))
			if info, err := os.Stat(diskPath); err == nil && info.Size() > 0 {
				if h, err := ComputeFileSHA256(diskPath); err == nil && len(h) >= 8 {
					return rel, h[:8], true
				}
				return rel, "", true
			}
		}
		if bundledFS != nil {
			fsPath := rel
			if bundledRoot != "" {
				fsPath = strings.Trim(bundledRoot, "/") + "/" + rel
			}
			if data, err := fs.ReadFile(bundledFS, fsPath); err == nil && len(data) > 0 {
				h := ComputeBytesSHA256(data)
				if len(h) >= 8 {
					h = h[:8]
				}
				return rel, h, true
			}
		}
	}
	return "", "", false
}

func downloadGiftIcon(ctx context.Context, client *http.Client, iconID string, sources []GiftIconSourceDef) ([]byte, string, error) {
	var lastErr error
	for _, src := range sources {
		u := fmt.Sprintf(src.URLTemplate, iconID)
		data, err := downloadWithRetry(ctx, client, u, 2)
		if err != nil {
			lastErr = fmt.Errorf("%s (%s): %w", src.Name, u, err)
			continue
		}
		if len(data) < 64 {
			lastErr = fmt.Errorf("%s returned invalid small payload (%d bytes)", src.Name, len(data))
			continue
		}
		ext := src.Ext
		if ext == "" {
			ext = ".png"
		}
		return data, ext, nil
	}
	if lastErr == nil {
		return nil, "", fmt.Errorf("no gift icon sources configured")
	}
	return nil, "", lastErr
}

func mapIconIDsToPaths(idMap map[string]string, iconRelPath map[string]string) map[string]string {
	if len(idMap) == 0 {
		return nil
	}
	out := make(map[string]string, len(idMap))
	for k, iconID := range idMap {
		if rel, ok := iconRelPath[iconID]; ok && rel != "" {
			out[k] = rel
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func readExistingGiftIndex(targetDir string, bundledFS fs.FS, bundledRoot string) *GiftIndex {
	if targetDir != "" {
		diskPath := filepath.Join(targetDir, filepath.FromSlash(GiftMetadataRelPath))
		if raw, err := os.ReadFile(diskPath); err == nil {
			var g GiftIndex
			if json.Unmarshal(raw, &g) == nil {
				return &g
			}
		}
	}
	if bundledFS != nil {
		fsPath := GiftMetadataRelPath
		if bundledRoot != "" {
			fsPath = strings.Trim(bundledRoot, "/") + "/" + GiftMetadataRelPath
		}
		if raw, err := fs.ReadFile(bundledFS, fsPath); err == nil {
			var g GiftIndex
			if json.Unmarshal(raw, &g) == nil {
				return &g
			}
		}
	}
	return nil
}

func giftIndexEquivalent(a, b *GiftIndex) bool {
	if a == nil || b == nil {
		return false
	}
	ac := *a
	bc := *b
	ac.GeneratedAt = ""
	bc.GeneratedAt = ""
	ac.Source = ""
	bc.Source = ""
	return reflect.DeepEqual(ac, bc)
}
