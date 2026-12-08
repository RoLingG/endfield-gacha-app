package metadata

import "strings"

const (
	// GiftIntelBookRelPath 为情报书官方图标在 /metadata/ 下的相对路径（通过 embed.FS 静态嵌入）。
	GiftIntelBookRelPath = "endfield/images/gift/item_gacha_introletter.png"
	// GiftTokenRelPath 为寻访凭证/干员信物官方图标在 /metadata/ 下的相对路径（通过 embed.FS 静态嵌入）。
	GiftTokenRelPath = "endfield/images/gift/item_charpotentialup.png"
	// GiftWeaponBoxRelPath 为自选武器箱官方图标在 /metadata/ 下的相对路径（通过 embed.FS 静态嵌入）。
	GiftWeaponBoxRelPath = "endfield/images/gift/item_case_wpn_selfselect_gahca.png"
	// GiftSchemaVersion 标识 GiftIndex 结构版本号（v2 起移除 gifts.json 与第三方赠礼图床，改为静态嵌入 3 张官图）。
	GiftSchemaVersion = 2
)

// GiftIndex 将终末地赠礼道具图标映射为 /metadata/ 相对路径及短哈希。
// 情报书、信物、武器箱 3 张官图通过 embed.FS 静态嵌入在 metadata/endfield/images/gift/ 下，
// 赠礼武器图标则直接复用 ArkMetaData 武器元数据，不再依赖 gifts.json 或第三方图床。
type GiftIndex struct {
	SchemaVersion     int               `json:"schemaVersion"`
	IntelBookIcon     string            `json:"intelBookIcon,omitempty"`
	OperatorTokenIcon string            `json:"operatorTokenIcon,omitempty"`
	WeaponBoxIcon     string            `json:"weaponBoxIcon,omitempty"`
	IconHashes        map[string]string `json:"iconHashes,omitempty"`
}

// BuildStaticGiftIndex 从分层元数据存储（优先本地用户目录，回退内嵌 embed.FS）检索 3 张内置赠礼官图，
// 生成带 8 位短 SHA-256 哈希的 GiftIndex 供前端拼接 ?v=<hash> 防缓存；若 3 张图均不存在则返回 nil。
func (m *Manager) BuildStaticGiftIndex() *GiftIndex {
	idx := &GiftIndex{
		SchemaVersion: GiftSchemaVersion,
		IconHashes:    make(map[string]string, 3),
	}

	resolve := func(relPath string) string {
		data, etag, err := m.ReadFile(relPath)
		if err != nil || len(data) == 0 {
			return ""
		}
		hash := strings.TrimSpace(etag)
		if len(hash) > 8 {
			hash = hash[:8]
		}
		if hash != "" {
			idx.IconHashes[relPath] = hash
		}
		return relPath
	}

	idx.IntelBookIcon = resolve(GiftIntelBookRelPath)
	idx.OperatorTokenIcon = resolve(GiftTokenRelPath)
	idx.WeaponBoxIcon = resolve(GiftWeaponBoxRelPath)

	if idx.IntelBookIcon == "" && idx.OperatorTokenIcon == "" && idx.WeaponBoxIcon == "" {
		return nil
	}
	if len(idx.IconHashes) == 0 {
		idx.IconHashes = nil
	}
	return idx
}
