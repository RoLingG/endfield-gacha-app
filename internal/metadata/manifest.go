package metadata

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

const (
	ScopeEndfield = "endfield"
	// ScopeArknights reserved for Phase 2 Arknights merge.
	ScopeArknights = "arknights"

	ManifestFileName = "manifest.json"
)

// SourceDef describes a remote metadata mirror source.
type SourceDef struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseUrl"`
}

// UpstreamSources returns primary upstream mirrors (bhaoo/ArkMetaData) used by
// CI / CLI sync tools (cmd/sync-metadata) so the repository never circularly syncs from itself.
func UpstreamSources() []SourceDef {
	return []SourceDef{
		{
			ID:      "arkmetadata-gitee",
			Name:    "ArkMetaData (Gitee)",
			BaseURL: "https://raw.giteeusercontent.com/Bhao/ArkMetaData/raw/main",
		},
		{
			ID:      "arkmetadata-github",
			Name:    "ArkMetaData (GitHub)",
			BaseURL: "https://raw.githubusercontent.com/bhaoo/ArkMetaData/refs/heads/main",
		},
	}
}

// DefaultSources returns runtime metadata mirrors ordered for reliability:
//  1. bhaoo/ArkMetaData (Gitee — fast CN access, GitHub Raw fallback)
//  2. RoLingG/endfield-gacha-app self-hosted mirror (jsDelivr CDN, GitHub Raw fallback)
func DefaultSources() []SourceDef {
	sources := UpstreamSources()
	sources = append(sources,
		SourceDef{
			ID:      "self-mirror-jsdelivr",
			Name:    "EndField App Mirror (jsDelivr)",
			BaseURL: "https://cdn.jsdelivr.net/gh/RoLingG/endfield-gacha-app@main/metadata",
		},
		SourceDef{
			ID:      "self-mirror-github",
			Name:    "EndField App Mirror (GitHub)",
			BaseURL: "https://raw.githubusercontent.com/RoLingG/endfield-gacha-app/main/metadata",
		},
	)
	return sources
}

// Manifest matches bhaoo/ArkMetaData schemaVersion 2 manifest.json.
type Manifest struct {
	SchemaVersion    int                     `json:"schemaVersion"`
	PackageVersion   string                  `json:"packageVersion"`
	GeneratedAt      string                  `json:"generatedAt"`
	MetadataChecksum string                  `json:"metadataChecksum,omitempty"`
	UpstreamSource   string                  `json:"upstreamSource,omitempty"`
	Scopes           map[string]ScopeSummary `json:"scopes,omitempty"`
	Files            []ManifestFile          `json:"files"`
}

// ScopeSummary holds per-scope file statistics.
type ScopeSummary struct {
	DataChecksum string `json:"dataChecksum,omitempty"`
	DataCount    int    `json:"dataCount"`
	ImageCount   int    `json:"imageCount"`
}

// ManifestFile describes a single file entry inside manifest.json.
type ManifestFile struct {
	Scope       string `json:"scope"`
	Kind        string `json:"kind"`
	Module      string `json:"module"`
	Path        string `json:"path"`
	MimeType    string `json:"mimeType,omitempty"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	RecordCount int    `json:"recordCount,omitempty"`
}

// coreEndfieldDataModules defines the JSON data files required for gacha tracking.
var coreEndfieldDataModules = map[string]bool{
	"characters":      true,
	"weapons":         true,
	"character_pools": true,
	"weapon_pools":    true,
}

// coreEndfieldImagePrefixes defines the image directories required for gacha UI
// (character/weapon icons + char/weapon pool banners, ~16.5 MB total).
var coreEndfieldImagePrefixes = []string{
	"endfield/images/character/icon/",
	"endfield/images/character/pools/",
	"endfield/images/weapon/icon/",
	"endfield/images/weapon/pools/",
}

// IsCoreFile checks whether a manifest entry belongs to the core gacha subset for the given scope.
func IsCoreFile(f ManifestFile, scope string) bool {
	if scope != "" && f.Scope != scope {
		return false
	}
	cleanPath, err := SanitizeRelPath(f.Path)
	if err != nil {
		return false
	}

	switch f.Scope {
	case ScopeEndfield:
		if f.Kind == "data" {
			return coreEndfieldDataModules[f.Module]
		}
		if f.Kind == "image" {
			for _, prefix := range coreEndfieldImagePrefixes {
				if strings.HasPrefix(cleanPath, prefix) {
					return true
				}
			}
		}
		return false
	default:
		return false
	}
}

// FilterCoreManifest returns a trimmed manifest containing only core files for the specified scope.
func FilterCoreManifest(src *Manifest, scope string, upstream string) *Manifest {
	out := &Manifest{
		SchemaVersion:    src.SchemaVersion,
		PackageVersion:   src.PackageVersion,
		GeneratedAt:      src.GeneratedAt,
		MetadataChecksum: src.MetadataChecksum,
		UpstreamSource:   upstream,
		Scopes:           make(map[string]ScopeSummary),
		Files:            make([]ManifestFile, 0, 200),
	}

	for _, f := range src.Files {
		if !IsCoreFile(f, scope) {
			continue
		}
		cleanPath, err := SanitizeRelPath(f.Path)
		if err != nil {
			continue
		}
		f.Path = cleanPath
		f.SHA256 = strings.ToUpper(strings.TrimSpace(f.SHA256))
		out.Files = append(out.Files, f)

		sum := out.Scopes[f.Scope]
		if f.Kind == "data" {
			sum.DataCount++
		} else if f.Kind == "image" {
			sum.ImageCount++
		}
		if orig, ok := src.Scopes[f.Scope]; ok {
			sum.DataChecksum = orig.DataChecksum
		}
		out.Scopes[f.Scope] = sum
	}
	return out
}

// BuildFileHashMap creates a relPath -> uppercased SHA256 lookup table.
func (m *Manifest) BuildFileHashMap() map[string]string {
	if m == nil {
		return map[string]string{}
	}
	res := make(map[string]string, len(m.Files))
	for _, f := range m.Files {
		res[f.Path] = strings.ToUpper(strings.TrimSpace(f.SHA256))
	}
	return res
}

// SanitizeRelPath normalizes a POSIX relative asset path and blocks path traversal.
func SanitizeRelPath(rel string) (string, error) {
	rel = strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" {
		return "", fmt.Errorf("empty relative path")
	}
	cleaned := path.Clean(rel)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("invalid relative path: %q", rel)
	}
	return cleaned, nil
}

// ComputeBytesSHA256 returns the upper-case hex SHA-256 digest of data.
func ComputeBytesSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// ComputeFileSHA256 computes the upper-case hex SHA-256 digest of a file on disk.
func ComputeFileSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return strings.ToUpper(hex.EncodeToString(h.Sum(nil))), nil
}

// NormalizeBaseURL trims trailing slashes and optional /manifest.json suffix.
func NormalizeBaseURL(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimRight(s, "/")
	if strings.HasSuffix(strings.ToLower(s), "/manifest.json") {
		s = s[:len(s)-len("/manifest.json")]
		s = strings.TrimRight(s, "/")
	}
	return s
}
