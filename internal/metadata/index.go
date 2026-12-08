package metadata

import (
	"Go_Arknights_Gacha_App/internal/model"
	"encoding/json"
	"strings"
)

const (
	// StandardCharPoolBannerRelPath 为基础寻访（standard）与启程寻访（beginner）共用的内嵌横幅图相对路径。
	StandardCharPoolBannerRelPath = "endfield/images/character/pools/standard.png"
	// BeginnerCharPoolIconRelPath 为启程寻访（beginner）的列表小图标相对路径。
	BeginnerCharPoolIconRelPath = "endfield/images/character/icon/ticketgacha_special_ten.png"
	// StandardCharPoolIconRelPath 为基础寻访（standard）的列表小图标相对路径。
	StandardCharPoolIconRelPath = "endfield/images/character/icon/ticketgacha_standard_single.png"
)

// AssetMeta 表示提供给前端的角色或武器轻量级检索元数据。
type AssetMeta struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Rarity     int    `json:"rarity"`
	IconPath   string `json:"iconPath,omitempty"` // /metadata/ 下的相对路径，例如 endfield/images/character/icon/chr_xxx.png
	IconHash   string `json:"iconHash,omitempty"` // 8 位短 SHA-256，供前端拼接 ?v=<hash> 实现缓存破坏
	Profession string `json:"profession,omitempty"`
	Property   string `json:"property,omitempty"`
}

// PoolAssetMeta 聚合 ArkMetaData 卡池元数据与官方探测得到的 PoolConfig。
type PoolAssetMeta struct {
	PoolID           string `json:"poolId"`
	PoolName         string `json:"poolName"`
	PoolType         string `json:"poolType"`
	GachaType        string `json:"gachaType"` // "char" | "weapon"
	Up6ID            string `json:"up6Id,omitempty"`
	Up6Name          string `json:"up6Name,omitempty"`
	IconPath         string `json:"iconPath,omitempty"`         // 卡池列表小图标相对路径（用于无单 UP 池，如 standard / beginner）
	IconHash         string `json:"iconHash,omitempty"`         // 8 位短 SHA-256
	BannerPath       string `json:"bannerPath,omitempty"`       // 本地 /metadata/ 相对路径
	BannerHash       string `json:"bannerHash,omitempty"`       // 8 位短 SHA-256
	FallbackImageURL string `json:"fallbackImageUrl,omitempty"` // 官方 CDN 兜底图地址（优先 up6_banner，回退 up6_image），用于 Day-0 新池展示
}

// EndFieldMetadataIndex 是经由 Wails IPC 下发给 Vue 前端的精简终末地元数据索引。
type EndFieldMetadataIndex struct {
	PackageVersion string                   `json:"packageVersion"`
	Source         string                   `json:"source"`
	Characters     map[string]AssetMeta     `json:"characters"`
	Weapons        map[string]AssetMeta     `json:"weapons"`
	CharPools      map[string]PoolAssetMeta `json:"charPools"`
	WeaponPools    map[string]PoolAssetMeta `json:"weaponPools"`
	CharNameToID   map[string]string        `json:"charNameToId"`
	WeaponNameToID map[string]string        `json:"weaponNameToId"`
	PoolNameToID   map[string]string        `json:"poolNameToId"`
	Gifts          *GiftIndex               `json:"gifts,omitempty"`
}

// 以下结构体对应上游 bhaoo/ArkMetaData 仓库的原始 JSON 数据模式。

type rawCharacterEntry struct {
	ID         string            `json:"id"`
	Name       map[string]string `json:"name"`
	Rarity     int               `json:"rarity"`
	Profession string            `json:"profession"`
	Property   string            `json:"property"`
	Assets     struct {
		Icon string `json:"icon"`
	} `json:"assets"`
}

type rawWeaponEntry struct {
	ID     string            `json:"id"`
	Name   map[string]string `json:"name"`
	Rarity int               `json:"rarity"`
	Assets struct {
		Icon string `json:"icon"`
	} `json:"assets"`
}

type rawPoolEntry struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	PoolType string            `json:"poolType"`
	PoolName map[string]string `json:"poolName"`
	Up6ID    string            `json:"up6Id"`
	Assets   struct {
		PoolImage string `json:"poolImage"`
	} `json:"assets"`
}

// BuildEndFieldIndex 从分层存储读取终末地元数据 JSON 并构建前端索引，
// 同时合并可选的官方卡池探测配置 officialPools，以补齐 ArkMetaData 尚未收录的 Day-0 新池与官方 CDN 横幅兜底图。
// 任意单个 JSON 缺失或解析失败均静默降级，确保前端仍可使用其余可用字段与静态嵌入的赠礼官图。
func (m *Manager) BuildEndFieldIndex(officialPools *model.PoolConfigList) *EndFieldMetadataIndex {
	idx := &EndFieldMetadataIndex{
		Source:         "none",
		Characters:     make(map[string]AssetMeta),
		Weapons:        make(map[string]AssetMeta),
		CharPools:      make(map[string]PoolAssetMeta),
		WeaponPools:    make(map[string]PoolAssetMeta),
		CharNameToID:   make(map[string]string),
		WeaponNameToID: make(map[string]string),
		PoolNameToID:   make(map[string]string),
	}

	mf, src, err := m.ReadManifest()
	fileHashes := map[string]string{}
	if err == nil && mf != nil {
		idx.PackageVersion = mf.PackageVersion
		idx.Source = src
		fileHashes = mf.BuildFileHashMap()
	}

	// 取 SHA-256 前 8 位作为轻量级版本戳，控制 IPC 载荷体积并满足前端资源缓存破坏需求。
	shortHash := func(relPath string) string {
		if h := fileHashes[relPath]; len(h) >= 8 {
			return h[:8]
		}
		return ""
	}

	// 1. 加载角色元数据并建立名称反查表。
	if raw, _, err := m.ReadFile("endfield/data/characters.json"); err == nil {
		var list []rawCharacterEntry
		if json.Unmarshal(raw, &list) == nil {
			for _, item := range list {
				if item.ID == "" {
					continue
				}
				name := pickLocalizedName(item.Name)
				iconPath := strings.TrimPrefix(item.Assets.Icon, "/")
				idx.Characters[item.ID] = AssetMeta{
					ID:         item.ID,
					Name:       name,
					Rarity:     item.Rarity,
					IconPath:   iconPath,
					IconHash:   shortHash(iconPath),
					Profession: item.Profession,
					Property:   item.Property,
				}
				if name != "" {
					idx.CharNameToID[name] = item.ID
				}
			}
		}
	}

	// 2. 加载武器元数据并建立名称反查表。
	if raw, _, err := m.ReadFile("endfield/data/weapons.json"); err == nil {
		var list []rawWeaponEntry
		if json.Unmarshal(raw, &list) == nil {
			for _, item := range list {
				if item.ID == "" {
					continue
				}
				name := pickLocalizedName(item.Name)
				iconPath := strings.TrimPrefix(item.Assets.Icon, "/")
				idx.Weapons[item.ID] = AssetMeta{
					ID:       item.ID,
					Name:     name,
					Rarity:   item.Rarity,
					IconPath: iconPath,
					IconHash: shortHash(iconPath),
				}
				if name != "" {
					idx.WeaponNameToID[name] = item.ID
				}
			}
		}
	}

	// 3. 加载 ArkMetaData 角色卡池，并关联已加载的角色表补全当期 6 星名称。
	if raw, _, err := m.ReadFile("endfield/data/character_pools.json"); err == nil {
		var list []rawPoolEntry
		if json.Unmarshal(raw, &list) == nil {
			for _, item := range list {
				if item.ID == "" {
					continue
				}
				name := pickLocalizedName(item.PoolName)
				bannerPath := strings.TrimPrefix(item.Assets.PoolImage, "/")
				up6Name := ""
				if ch, ok := idx.Characters[item.Up6ID]; ok {
					up6Name = ch.Name
				}
				idx.CharPools[item.ID] = PoolAssetMeta{
					PoolID:     item.ID,
					PoolName:   name,
					PoolType:   item.PoolType,
					GachaType:  model.PoolTypeChar,
					Up6ID:      item.Up6ID,
					Up6Name:    up6Name,
					BannerPath: bannerPath,
					BannerHash: shortHash(bannerPath),
				}
				if name != "" {
					idx.PoolNameToID[name] = item.ID
				}
			}
		}
	}

	// 4. 加载 ArkMetaData 武器卡池，并关联已加载的武器表补全当期 6 星名称。
	if raw, _, err := m.ReadFile("endfield/data/weapon_pools.json"); err == nil {
		var list []rawPoolEntry
		if json.Unmarshal(raw, &list) == nil {
			for _, item := range list {
				if item.ID == "" {
					continue
				}
				name := pickLocalizedName(item.PoolName)
				bannerPath := strings.TrimPrefix(item.Assets.PoolImage, "/")
				up6Name := ""
				if wp, ok := idx.Weapons[item.Up6ID]; ok {
					up6Name = wp.Name
				}
				idx.WeaponPools[item.ID] = PoolAssetMeta{
					PoolID:     item.ID,
					PoolName:   name,
					PoolType:   item.PoolType,
					GachaType:  model.PoolTypeWeapon,
					Up6ID:      item.Up6ID,
					Up6Name:    up6Name,
					BannerPath: bannerPath,
					BannerHash: shortHash(bannerPath),
				}
				if name != "" {
					idx.PoolNameToID[name] = item.ID
				}
			}
		}
	}

	// 5. 合并官方探测卡池配置：不覆盖 ArkMetaData 已有的规范字段，仅补全缺失信息与 Day-0 新池，
	//    同时写入官方 CDN 图片地址作为本地横幅未同步时的兜底展示。
	if officialPools != nil {
		for _, p := range officialPools.CharPools {
			if p.PoolID == "" {
				continue
			}
			existing, ok := idx.CharPools[p.PoolID]
			if !ok {
				existing = PoolAssetMeta{
					PoolID:    p.PoolID,
					PoolName:  p.PoolName,
					PoolType:  p.PoolType,
					GachaType: model.PoolTypeChar,
				}
			}
			if existing.PoolName == "" {
				existing.PoolName = p.PoolName
			}
			if existing.Up6ID == "" && p.Up6CharID != "" {
				existing.Up6ID = p.Up6CharID
			}
			if existing.Up6Name == "" && p.Up6Name != "" {
				existing.Up6Name = p.Up6Name
			}
			if p.Up6Banner != "" {
				existing.FallbackImageURL = p.Up6Banner
			} else if p.Up6Image != "" {
				existing.FallbackImageURL = p.Up6Image
			}
			idx.CharPools[p.PoolID] = existing
			if existing.PoolName != "" {
				if _, exists := idx.PoolNameToID[existing.PoolName]; !exists {
					idx.PoolNameToID[existing.PoolName] = p.PoolID
				}
			}
		}
		for _, p := range officialPools.WeaponPools {
			if p.PoolID == "" {
				continue
			}
			existing, ok := idx.WeaponPools[p.PoolID]
			if !ok {
				existing = PoolAssetMeta{
					PoolID:    p.PoolID,
					PoolName:  p.PoolName,
					PoolType:  p.PoolType,
					GachaType: model.PoolTypeWeapon,
				}
			}
			if existing.PoolName == "" {
				existing.PoolName = p.PoolName
			}
			if existing.Up6ID == "" && p.Up6WeaponID != "" {
				existing.Up6ID = p.Up6WeaponID
			}
			if existing.Up6Name == "" && p.Up6Name != "" {
				existing.Up6Name = p.Up6Name
			}
			if p.Up6Banner != "" {
				existing.FallbackImageURL = p.Up6Banner
			} else if p.Up6Image != "" {
				existing.FallbackImageURL = p.Up6Image
			}
			idx.WeaponPools[p.PoolID] = existing
			if existing.PoolName != "" {
				if _, exists := idx.PoolNameToID[existing.PoolName]; !exists {
					idx.PoolNameToID[existing.PoolName] = p.PoolID
				}
			}
		}
	}

	// 6. 为基础寻访（standard）与启程寻访（beginner）补齐内嵌共用横幅图与列表小图标
	//    （不覆盖上游后续提供的专属横幅）。
	resolveAsset := func(relPath string) (string, string) {
		data, etag, err := m.ReadFile(relPath)
		if err != nil || len(data) == 0 {
			return "", ""
		}
		hash := strings.TrimSpace(etag)
		if len(hash) > 8 {
			hash = hash[:8]
		}
		return relPath, hash
	}
	stdBannerPath, stdBannerHash := resolveAsset(StandardCharPoolBannerRelPath)
	for _, builtin := range []struct {
		id       string
		name     string
		poolType string
		iconRel  string
	}{
		{id: "standard", name: "基础寻访", poolType: "normal", iconRel: StandardCharPoolIconRelPath},
		{id: "beginner", name: "启程寻访", poolType: "newbie", iconRel: BeginnerCharPoolIconRelPath},
	} {
		iconPath, iconHash := resolveAsset(builtin.iconRel)
		if stdBannerPath == "" && iconPath == "" {
			continue
		}
		entry, ok := idx.CharPools[builtin.id]
		if !ok {
			entry = PoolAssetMeta{
				PoolID:    builtin.id,
				PoolName:  builtin.name,
				PoolType:  builtin.poolType,
				GachaType: model.PoolTypeChar,
			}
		}
		if entry.BannerPath == "" && stdBannerPath != "" {
			entry.BannerPath = stdBannerPath
			entry.BannerHash = stdBannerHash
		}
		if entry.IconPath == "" && iconPath != "" {
			entry.IconPath = iconPath
			entry.IconHash = iconHash
		}
		idx.CharPools[builtin.id] = entry
		if entry.PoolName != "" {
			if _, exists := idx.PoolNameToID[entry.PoolName]; !exists {
				idx.PoolNameToID[entry.PoolName] = builtin.id
			}
		}
	}

	// 7. 构建静态嵌入的 3 张赠礼官图索引（情报书 / 信物 / 武器箱）。
	idx.Gifts = m.BuildStaticGiftIndex()

	return idx
}

// pickLocalizedName 按 zh-cn -> zh-tw -> en-us 优先级挑选本地化名称，均缺失时回退首个非空值。
func pickLocalizedName(names map[string]string) string {
	for _, lang := range []string{"zh-cn", "zh-tw", "en-us"} {
		if v := strings.TrimSpace(names[lang]); v != "" {
			return v
		}
	}
	for _, v := range names {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
