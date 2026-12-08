package model

import "strings"

const (
	// ServerOfficial 表示官服区服标识。
	ServerOfficial = "official"
	// ServerBilibili 表示 B 站渠道服区服标识。
	ServerBilibili = "bilibili"
	// PoolTypeChar 表示角色寻访记录分类标识。
	PoolTypeChar = "char"
	// PoolTypeWeapon 表示武器寻访记录分类标识。
	PoolTypeWeapon = "weapon"
)

// GachaItem 定义角色与武器寻访记录的通用访问接口，用于泛型分页抓取与本地合并存储。
type GachaItem interface {
	GetSeqID() string
	GetGachaTime() string
	GetPoolName() string
	GetPoolVersion() int
	// IsStale 判断本地记录是否缺少必要字段。为 true 时该记录会被排除出增量早停集合，
	// 从而在下次同步时被重新拉取以补全缺失字段。
	IsStale() bool
}

// isRerunPool 判断卡池 ID 是否属于复刻池（官方约定前缀为 rerun_chr_ 或 rerun_wpn_）。
func isRerunPool(poolID string) bool {
	return strings.HasPrefix(poolID, "rerun_chr_") || strings.HasPrefix(poolID, "rerun_wpn_")
}

// EndFieldCharInfo 表示单条角色寻访记录（对应官方角色抽卡接口列表项）。
type EndFieldCharInfo struct {
	Kind        string `json:"kind"`                  // 记录类别（如特殊赠礼等扩展条目）
	NameText    string `json:"nameText"`              // 展示名称文案，非空时优先于 CharName 显示
	CharID      string `json:"charId"`                // 干员 ID
	CharName    string `json:"charName"`              // 干员名称
	GachaTs     string `json:"gachaTs"`               // 寻访时间（毫秒级 Unix 时间戳字符串）
	IsFree      bool   `json:"isFree"`                // 是否为免费寻访
	IsNew       bool   `json:"isNew"`                 // 是否首次获得该干员
	PoolID      string `json:"poolId"`                // 所属卡池 ID
	PoolName    string `json:"poolName"`              // 所属卡池名称
	PoolVersion int    `json:"poolVersion,omitempty"` // 卡池期数，用于区分同名复刻池的不同期
	Rarity      int    `json:"rarity"`                // 稀有度星级
	SeqID       string `json:"seqId"`                 // 寻访记录唯一序列号，用于分页游标与去重
}

// GetSeqID 返回角色寻访记录的唯一序列号。
func (c EndFieldCharInfo) GetSeqID() string { return c.SeqID }

// GetGachaTime 返回角色寻访时间戳字符串。
func (c EndFieldCharInfo) GetGachaTime() string { return c.GachaTs }

// GetPoolName 返回角色寻访所属卡池名称。
func (c EndFieldCharInfo) GetPoolName() string { return c.PoolName }

// GetPoolVersion 返回角色寻访所属卡池期数。
func (c EndFieldCharInfo) GetPoolVersion() int { return c.PoolVersion }

// IsStale 判断本地角色记录是否过期：复刻池记录必须携带期数（PoolVersion），其余池无此字段。
func (c EndFieldCharInfo) IsStale() bool {
	return isRerunPool(c.PoolID) && c.PoolVersion == 0
}

// EndFieldCharData 表示角色寻访分页接口的 data 负载。
type EndFieldCharData struct {
	List    []EndFieldCharInfo `json:"list"`
	HasMore bool               `json:"hasMore"`
}

// EndFieldGachaResponse 表示角色寻访记录接口的完整响应结构。
type EndFieldGachaResponse struct {
	Code int              `json:"code"`
	Data EndFieldCharData `json:"data"`
	Msg  string           `json:"msg"`
}

// EndFieldWeaponInfo 表示单条武器寻访记录（对应官方武器抽卡接口列表项）。
type EndFieldWeaponInfo struct {
	Kind        string `json:"kind,omitempty"`        // 记录类别（如武器赠礼等扩展条目）
	NameText    string `json:"nameText,omitempty"`    // 展示名称文案，非空时优先于 WeaponName 显示
	PoolID      string `json:"poolId"`                // 所属武器池 ID
	PoolName    string `json:"poolName"`              // 所属武器池名称
	PoolVersion int    `json:"poolVersion,omitempty"` // 卡池期数，用于区分同名复刻池的不同期
	WeaponID    string `json:"weaponId"`              // 武器 ID
	WeaponName  string `json:"weaponName"`            // 武器名称
	WeaponType  string `json:"weaponType"`            // 武器类型
	Rarity      int    `json:"rarity"`                // 稀有度星级
	IsNew       bool   `json:"isNew"`                 // 是否首次获得该武器
	GachaTs     string `json:"gachaTs"`               // 寻访时间（毫秒级 Unix 时间戳字符串）
	SeqID       string `json:"seqId"`                 // 寻访记录唯一序列号，用于分页游标与去重
}

// GetSeqID 返回武器寻访记录的唯一序列号。
func (w EndFieldWeaponInfo) GetSeqID() string { return w.SeqID }

// GetGachaTime 返回武器寻访时间戳字符串。
func (w EndFieldWeaponInfo) GetGachaTime() string { return w.GachaTs }

// GetPoolName 返回武器寻访所属卡池名称。
func (w EndFieldWeaponInfo) GetPoolName() string { return w.PoolName }

// GetPoolVersion 返回武器寻访所属卡池期数。
func (w EndFieldWeaponInfo) GetPoolVersion() int { return w.PoolVersion }

// IsStale 判断本地武器记录是否过期：复刻池记录必须携带期数；
// 同时兼容旧版落盘时被丢弃 kind/nameText 的武器赠礼记录（WeaponID 为空且 Rarity 为 0）。
func (w EndFieldWeaponInfo) IsStale() bool {
	if isRerunPool(w.PoolID) && w.PoolVersion == 0 {
		return true
	}
	return w.WeaponID == "" && w.Kind == "" && w.Rarity == 0
}

// EndFieldWeaponData 表示武器寻访分页接口的 data 负载。
type EndFieldWeaponData struct {
	List    []EndFieldWeaponInfo `json:"list"`
	HasMore bool                 `json:"hasMore"`
}

// EndFieldWeaponResponse 表示武器寻访记录接口的完整响应结构。
type EndFieldWeaponResponse struct {
	Code int                `json:"code"`
	Data EndFieldWeaponData `json:"data"`
	Msg  string             `json:"msg"`
}

// EndFieldWeaponPoolResponse 表示武器卡池列表接口的完整响应结构。
type EndFieldWeaponPoolResponse struct {
	Code int                  `json:"code"`
	Data []EndFieldWeaponPool `json:"data"`
	Msg  string               `json:"msg"`
}

// EndFieldWeaponPool 表示单个武器卡池的基础信息。
type EndFieldWeaponPool struct {
	PoolID   string `json:"poolId"`
	PoolName string `json:"poolName"`
}

// PlayerBindingInfo 表示账号下已绑定的单个终末地角色概要信息。
type PlayerBindingInfo struct {
	Uid         string `json:"uid"`
	NickName    string `json:"nickName"`
	Level       int    `json:"level"`
	ChannelName string `json:"channelName"`
	IsOfficial  bool   `json:"isOfficial"`
	ServerType  string `json:"serverType"` // 区服类型："official"、"bilibili" 或 "unknown"
}

// U8TokenRequest 表示换取游戏内 WebView U8 Token 接口的请求体。
type U8TokenRequest struct {
	Token string `json:"token"`
	Uid   string `json:"uid"`
}

// U8TokenResponse 表示换取 U8 Token 接口的响应结构。
type U8TokenResponse struct {
	Status int    `json:"status"`
	Msg    string `json:"msg"`
	Data   struct {
		Token string `json:"token"`
	} `json:"data"`
}

// GrantRequest 表示鹰角 OAuth2 授权（grant）接口的请求体。
type GrantRequest struct {
	AppCode string `json:"appCode"`
	Token   string `json:"token"`
	Type    int    `json:"type"`
}

// GrantResponse 表示鹰角 OAuth2 授权（grant）接口的响应结构。
type GrantResponse struct {
	Status int    `json:"status"`
	Msg    string `json:"msg"`
	Data   struct {
		Token string `json:"token"`
		HgId  string `json:"hgId"`
	} `json:"data"`
}

// BindingResponse 表示鹰角账号角色绑定列表接口的响应结构。
type BindingResponse struct {
	Status int    `json:"status"`
	Msg    string `json:"msg"`
	Data   struct {
		List []struct {
			AppCode     string `json:"appCode"`
			BindingList []struct {
				Uid         string `json:"uid"`
				IsOfficial  bool   `json:"isOfficial"`
				ChannelName string `json:"channelName"`
				Roles       []struct {
					RoleId   string `json:"roleId"`
					NickName string `json:"nickName"`
					Level    int    `json:"level"`
				} `json:"roles"`
			} `json:"bindingList"`
		} `json:"list"`
	} `json:"data"`
}

// LocalArchive 表示扫描到的单个本地存档目录元信息。
type LocalArchive struct {
	Uid       string   `json:"uid"`
	Timestamp string   `json:"timestamp"`
	Path      string   `json:"path"`
	Servers   []string `json:"servers"`
}

// CharPoolMetaResponse 表示角色卡池类型元数据接口（/api/record/char/meta）的响应结构。
// 该接口仅返回玩家近期参与过的池类型，并非官方全量卡池类型清单。
type CharPoolMetaResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Tabs []struct {
			Key      string `json:"key"`
			Label    string `json:"label"`
			PoolType string `json:"poolType"`
		} `json:"tabs"`
		BeginnerPullCount int `json:"beginnerPullCount"`
	} `json:"data"`
}

// PoolContentResponse 表示卡池详情接口（/api/content）的响应结构。
type PoolContentResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Pool struct {
			PoolGachaType string `json:"pool_gacha_type"`
			PoolName      string `json:"pool_name"`
			PoolType      string `json:"pool_type"`
			VersionNum    string `json:"version_num"`
			Up6Name       string `json:"up6_name"`
			Up6Image      string `json:"up6_image"`
			Up6Avatar     string `json:"up6_avatar"`
			Up6Banner     string `json:"up6_banner"`
			RotateImage   string `json:"rotate_image"`
			// LinkCharPoolName 为武器池关联的角色池名称，仅在武器池响应中存在；
			// 用于从角色池反推武器池 ID 时校验两者确实配对。
			LinkCharPoolName string `json:"link_char_pool_name"`
			All              []struct {
				ID     string `json:"id"`
				Name   string `json:"name"`
				Rarity int    `json:"rarity"`
			} `json:"all"`
		} `json:"pool"`
	} `json:"data"`
}

// PoolConfig 表示供前端展示与本地缓存的单个卡池配置信息。
type PoolConfig struct {
	PoolID      string `json:"poolId"`
	PoolName    string `json:"poolName"`
	PoolType    string `json:"poolType"`
	Up6Name     string `json:"up6Name"`
	Up6CharID   string `json:"up6CharId,omitempty"`
	Up6WeaponID string `json:"up6WeaponId,omitempty"`
	Up6Image    string `json:"up6Image,omitempty"`
	Up6Banner   string `json:"up6Banner,omitempty"`
	GachaType   string `json:"gachaType"`
	LastUpdate  string `json:"lastUpdate"`
}

// PoolConfigList 表示角色与武器卡池配置的持久化集合。
type PoolConfigList struct {
	CharPools   []PoolConfig `json:"charPools"`
	WeaponPools []PoolConfig `json:"weaponPools"`
	LastUpdate  string       `json:"lastUpdate"`
}

// UpdateInfo 表示应用版本更新检测的结果。
type UpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseURL     string `json:"releaseUrl"`
	HasUpdate      bool   `json:"hasUpdate"`
}
