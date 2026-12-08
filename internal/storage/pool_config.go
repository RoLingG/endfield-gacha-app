package storage

import (
	"Go_Arknights_Gacha_App/internal/logger"
	"Go_Arknights_Gacha_App/internal/model"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
)

const poolConfigFileName = "pool_config.json"
const discoveredPoolIDsFileName = "discovered_pool_ids.json"
const poolConfigDirName = "poolConfig"

// getPoolConfigDir 返回卡池配置目录（userdata/poolConfig），目录不存在时自动创建。
func getPoolConfigDir() (string, error) {
	dataDir, err := GetStorageDir()
	if err != nil {
		return "", err
	}
	poolConfigDir := filepath.Join(dataDir, poolConfigDirName)
	if err := os.MkdirAll(poolConfigDir, 0755); err != nil {
		return "", fmt.Errorf("创建poolconfig目录失败: %v", err)
	}
	return poolConfigDir, nil
}

// DiscoveredPoolIDs 表示持久化在 discovered_pool_ids.json 中的已发现卡池 ID 集合。
type DiscoveredPoolIDs struct {
	CharPoolIDs   []string `json:"charPoolIds"`
	WeaponPoolIDs []string `json:"weaponPoolIds"`
	LastUpdate    string   `json:"lastUpdate"`
}

// SaveDiscoveredPoolIDs 将新发现的角色或武器卡池 ID 去重后追加保存到 discovered_pool_ids.json。
// isWeapon 为 true 时更新武器池列表，否则更新角色池列表；无新增 ID 时跳过写盘。
func SaveDiscoveredPoolIDs(poolIDs []string, isWeapon bool) error {
	existing, err := LoadDiscoveredPoolIDs()
	if err != nil {
		return fmt.Errorf("加载现有pool_id失败: %v", err)
	}

	var existingIDs *[]string
	if isWeapon {
		existingIDs = &existing.WeaponPoolIDs
	} else {
		existingIDs = &existing.CharPoolIDs
	}

	existingSet := make(map[string]bool)
	for _, id := range *existingIDs {
		existingSet[id] = true
	}

	addedCount := 0
	for _, id := range poolIDs {
		if !existingSet[id] {
			*existingIDs = append(*existingIDs, id)
			existingSet[id] = true
			addedCount++
		}
	}

	existing.LastUpdate = time.Now().Format(time.DateTime)

	if addedCount == 0 {
		return nil
	}

	poolConfigDir, err := getPoolConfigDir()
	if err != nil {
		return fmt.Errorf("获取配置目录失败: %v", err)
	}
	configPath := filepath.Join(poolConfigDir, discoveredPoolIDsFileName)

	data, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %v", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}

	poolType := "char"
	if isWeapon {
		poolType = "weapon"
	}
	logger.Log.Info("Discovered pool IDs saved",
		zap.String("type", poolType),
		zap.Int("total", len(*existingIDs)),
		zap.Int("new_added", addedCount))

	return nil
}

// RemoveDiscoveredPoolIDs 从 discovered_pool_ids.json 中剔除指定卡池 ID（死池清理），并通过 .tmp 重命名原子重写文件。
// 仅应在 FetchPoolContent 明确返回 404 或 "Pool not found"（官方未开放该池数据）时调用；
// 网络超时等临时错误严禁调用，防止误删活池。无匹配项时跳过写盘。
func RemoveDiscoveredPoolIDs(poolIDs []string, isWeapon bool) error {
	existing, err := LoadDiscoveredPoolIDs()
	if err != nil {
		return fmt.Errorf("加载现有pool_id失败: %v", err)
	}

	removeSet := make(map[string]bool, len(poolIDs))
	for _, id := range poolIDs {
		removeSet[id] = true
	}

	var target *[]string
	if isWeapon {
		target = &existing.WeaponPoolIDs
	} else {
		target = &existing.CharPoolIDs
	}
	originalLen := len(*target)
	filtered := make([]string, 0, originalLen)
	removedCount := 0
	for _, id := range *target {
		if removeSet[id] {
			removedCount++
			continue
		}
		filtered = append(filtered, id)
	}
	*target = filtered

	if removedCount == 0 {
		return nil
	}

	existing.LastUpdate = time.Now().Format(time.DateTime)

	poolConfigDir, err := getPoolConfigDir()
	if err != nil {
		return fmt.Errorf("获取配置目录失败: %v", err)
	}
	configPath := filepath.Join(poolConfigDir, discoveredPoolIDsFileName)

	data, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %v", err)
	}

	// 先写入 .tmp 再重命名替换，避免写入中途崩溃导致卡池 ID 列表损坏
	tmpPath := configPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("写入临时文件失败: %v", err)
	}
	if err := os.Rename(tmpPath, configPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("重命名文件失败: %v", err)
	}

	poolType := "char"
	if isWeapon {
		poolType = "weapon"
	}
	logger.Log.Info("Dead pool IDs removed",
		zap.String("type", poolType),
		zap.Int("removed", removedCount),
		zap.Int("remaining", len(*target)))

	return nil
}

// LoadDiscoveredPoolIDs 加载本地持久化的已发现卡池 ID 列表。
// 文件不存在时返回包含空切片的结构体而非错误，且保证返回的切片字段非 nil。
func LoadDiscoveredPoolIDs() (*DiscoveredPoolIDs, error) {
	poolConfigDir, err := getPoolConfigDir()
	if err != nil {
		return nil, fmt.Errorf("获取配置目录失败: %v", err)
	}
	configPath := filepath.Join(poolConfigDir, discoveredPoolIDsFileName)

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &DiscoveredPoolIDs{CharPoolIDs: []string{}, WeaponPoolIDs: []string{}}, nil
		}
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	var result DiscoveredPoolIDs
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("解析文件失败: %v", err)
	}

	// 避免 JSON 序列化返回给前端时切片字段变为 null
	if result.CharPoolIDs == nil {
		result.CharPoolIDs = []string{}
	}
	if result.WeaponPoolIDs == nil {
		result.WeaponPoolIDs = []string{}
	}

	return &result, nil
}

// SavePoolConfig 将新卡池配置去重后追加保存到 pool_config.json，并返回更新摘要文案。
// isWeapon 为 true 时仅合并武器池配置，否则仅合并角色池配置；
// 去重优先使用 PoolID，若旧数据中 PoolID 为空则回退按 PoolName 匹配。
func SavePoolConfig(configList model.PoolConfigList, isWeapon bool) (string, error) {
	existing, err := LoadPoolConfig()
	if err != nil {
		return "", fmt.Errorf("加载现有配置失败: %v", err)
	}

	var existingPools *[]model.PoolConfig
	if isWeapon {
		existingPools = &existing.WeaponPools
	} else {
		existingPools = &existing.CharPools
	}

	// 优先以 PoolID 去重；兼容早期落盘数据 PoolID 为空的情况，回退按 PoolName 匹配
	existingKeys := make(map[string]bool)
	for _, pool := range *existingPools {
		key := pool.PoolID
		if key == "" {
			key = pool.PoolName
		}
		existingKeys[key] = true
	}

	var newPools []model.PoolConfig
	if isWeapon {
		newPools = configList.WeaponPools
	} else {
		newPools = configList.CharPools
	}

	addedCount := 0
	for _, newPool := range newPools {
		key := newPool.PoolID
		if key == "" {
			key = newPool.PoolName
		}
		if !existingKeys[key] {
			*existingPools = append(*existingPools, newPool)
			existingKeys[key] = true
			addedCount++
		}
	}

	msg := fmt.Sprintf("卡池配置已更新 %d 项卡池数据 / Pool config updated", addedCount)
	if addedCount == 0 {
		msg = "卡池配置无变动 / Pool config unchanged"
	}

	if configList.LastUpdate != "" {
		existing.LastUpdate = configList.LastUpdate
	}

	poolConfigDir, err := getPoolConfigDir()
	if err != nil {
		return "", fmt.Errorf("获取配置目录失败: %v", err)
	}
	configPath := filepath.Join(poolConfigDir, poolConfigFileName)

	data, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return "", fmt.Errorf("序列化配置失败: %v", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return "", fmt.Errorf("写入配置文件失败: %v", err)
	}

	poolType := "char"
	if isWeapon {
		poolType = "weapon"
	}
	logger.Log.Info("Pool config saved successfully",
		zap.String("type", poolType),
		zap.String("path", configPath),
		zap.Int("total_pools", len(*existingPools)),
		zap.Int("new_pools_added", addedCount))

	return msg, nil
}

// LoadPoolConfig 加载本地持久化的卡池配置列表（pool_config.json）。
// 配置文件不存在时返回包含空切片的结构体而非错误，且保证返回的切片字段非 nil。
func LoadPoolConfig() (*model.PoolConfigList, error) {
	poolConfigDir, err := getPoolConfigDir()
	if err != nil {
		return nil, fmt.Errorf("获取配置目录失败: %v", err)
	}
	configPath := filepath.Join(poolConfigDir, poolConfigFileName)

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &model.PoolConfigList{CharPools: []model.PoolConfig{}, WeaponPools: []model.PoolConfig{}}, nil
		}
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	var configList model.PoolConfigList
	if err := json.Unmarshal(data, &configList); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 避免 JSON 序列化返回给前端时切片字段变为 null
	if configList.CharPools == nil {
		configList.CharPools = []model.PoolConfig{}
	}
	if configList.WeaponPools == nil {
		configList.WeaponPools = []model.PoolConfig{}
	}

	return &configList, nil
}
