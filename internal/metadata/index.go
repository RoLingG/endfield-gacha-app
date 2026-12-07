package metadata

import (
	"Go_Arknights_Gacha_App/internal/model"
	"encoding/json"
	"strings"
)

// AssetMeta represents lightweight character/weapon asset lookup info for the frontend.
type AssetMeta struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Rarity     int    `json:"rarity"`
	IconPath   string `json:"iconPath,omitempty"` // Relative path under /metadata/, e.g. endfield/images/character/icon/chr_xxx.png
	IconHash   string `json:"iconHash,omitempty"` // Short SHA-256 for cache-busting (?v=...)
	Profession string `json:"profession,omitempty"`
	Property   string `json:"property,omitempty"`
}

// PoolAssetMeta merges ArkMetaData pool info with official probed PoolConfig.
type PoolAssetMeta struct {
	PoolID           string `json:"poolId"`
	PoolName         string `json:"poolName"`
	PoolType         string `json:"poolType"`
	GachaType        string `json:"gachaType"` // "char" | "weapon"
	Up6ID            string `json:"up6Id,omitempty"`
	Up6Name          string `json:"up6Name,omitempty"`
	BannerPath       string `json:"bannerPath,omitempty"`       // Local /metadata/ path
	BannerHash       string `json:"bannerHash,omitempty"`       // Short SHA-256
	FallbackImageURL string `json:"fallbackImageUrl,omitempty"` // Official CDN Day-0 fallback URL (up6_banner / up6_image)
}

// EndFieldMetadataIndex is the compact index passed to the Vue frontend via Wails IPC.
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

// Upstream JSON schemas from bhaoo/ArkMetaData.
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

// BuildEndFieldIndex reads EndField metadata JSONs from the layered store and merges
// optional official PoolConfigList for Day-0 pool & official banner fallback.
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

	shortHash := func(relPath string) string {
		if h := fileHashes[relPath]; len(h) >= 8 {
			return h[:8]
		}
		return ""
	}

	// 1. Characters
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

	// 2. Weapons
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

	// 3. Character Pools from ArkMetaData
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

	// 4. Weapon Pools from ArkMetaData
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

	// 5. Merge official PoolConfigList (Day-0 live pools + official CDN banner fallback)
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

	// 6. Supplemental EndField gift asset index (intel book / operator tokens / weapon boxes / gift weapons)
	if raw, _, err := m.ReadFile(GiftMetadataRelPath); err == nil {
		var g GiftIndex
		if json.Unmarshal(raw, &g) == nil {
			idx.Gifts = &g
		}
	}

	return idx
}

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
