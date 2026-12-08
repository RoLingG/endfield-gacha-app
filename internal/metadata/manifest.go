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
	// ScopeEndfield 标识终末地元数据作用域。
	ScopeEndfield = "endfield"
	// ScopeArknights 标识明日方舟元数据作用域，预留用于后续双端合并。
	ScopeArknights = "arknights"

	// ManifestFileName 为元数据根目录下的清单文件名。
	ManifestFileName = "manifest.json"
)

// SourceDef 描述一个远程元数据镜像源配置。
type SourceDef struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseUrl"`
}

// UpstreamSources 返回上游主源列表（bhaoo/ArkMetaData），专供 CI/CLI 同步工具（cmd/sync-metadata）使用。
// 与 DefaultSources 拆分的目的是避免本仓库同步脚本把自建镜像作为上游，产生循环自同步。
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

// DefaultSources 返回桌面端运行时使用的元数据镜像源列表，按可达性与可靠性排序：
//  1. bhaoo/ArkMetaData 上游源（优先 Gitee 以优化国内访问，其次 GitHub Raw）；
//  2. RoLingG/endfield-gacha-app 自建兜底镜像（优先 jsDelivr CDN，其次 GitHub Raw）。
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

// Manifest 对应 bhaoo/ArkMetaData schemaVersion 2 规范的 manifest.json 清单结构。
type Manifest struct {
	SchemaVersion    int                     `json:"schemaVersion"`
	PackageVersion   string                  `json:"packageVersion"`
	GeneratedAt      string                  `json:"generatedAt"`
	MetadataChecksum string                  `json:"metadataChecksum,omitempty"`
	UpstreamSource   string                  `json:"upstreamSource,omitempty"`
	Scopes           map[string]ScopeSummary `json:"scopes,omitempty"`
	Files            []ManifestFile          `json:"files"`
}

// ScopeSummary 记录单个作用域下的数据与图片文件统计信息。
type ScopeSummary struct {
	DataChecksum string `json:"dataChecksum,omitempty"`
	DataCount    int    `json:"dataCount"`
	ImageCount   int    `json:"imageCount"`
}

// ManifestFile 描述 manifest.json 中的单个元数据文件条目及其 SHA-256 校验摘要。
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

// coreEndfieldDataModules 定义抽卡统计必需的核心 JSON 模块白名单，
// 用于过滤掉装备、剧情等与寻访分析无关的数据文件。
var coreEndfieldDataModules = map[string]bool{
	"characters":      true,
	"weapons":         true,
	"character_pools": true,
	"weapon_pools":    true,
}

// coreEndfieldImagePrefixes 定义抽卡界面必需的图片目录前缀白名单
// （角色/武器头像及卡池横幅，总计约 16.5 MB），避免同步大体积立绘与封面资源。
var coreEndfieldImagePrefixes = []string{
	"endfield/images/character/icon/",
	"endfield/images/character/pools/",
	"endfield/images/weapon/icon/",
	"endfield/images/weapon/pools/",
}

// IsCoreFile 判断清单条目是否属于指定作用域的核心抽卡资源子集，并校验其相对路径合法性。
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

// FilterCoreManifest 从完整上游清单中裁剪出指定作用域的核心文件，
// 统一归一化相对路径与大写 SHA-256，并重新统计各作用域文件数量。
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

// BuildFileHashMap 将清单中的文件列表构建为“相对路径 -> 大写 SHA-256”查找表。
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

// SanitizeRelPath 将元数据相对路径规范化为 POSIX 风格并阻断路径穿越。
// 会将 Windows 反斜杠转为 "/"、剥离前导 "/"，并拒绝清洗后仍为空、"."、".." 或以 "../" 开头的非法路径。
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

// ComputeBytesSHA256 计算字节切片的大写十六进制 SHA-256 摘要，与 ArkMetaData 清单格式保持一致。
func ComputeBytesSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// ComputeFileSHA256 流式计算磁盘文件的大写十六进制 SHA-256 摘要，避免大文件整块读入内存。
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

// NormalizeBaseURL 规范化镜像源基础地址，移除末尾斜杠及用户可能误填的 /manifest.json 后缀。
func NormalizeBaseURL(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimRight(s, "/")
	if strings.HasSuffix(strings.ToLower(s), "/manifest.json") {
		s = s[:len(s)-len("/manifest.json")]
		s = strings.TrimRight(s, "/")
	}
	return s
}
