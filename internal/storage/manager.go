package storage

import (
	"Go_Arknights_Gacha_App/internal/logger"
	"Go_Arknights_Gacha_App/internal/model"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.uber.org/zap"
)

// DataDirectoryName 为本地用户存档根目录名（位于可执行文件同级目录下）。
const DataDirectoryName = "userdata"

// GetStorageDir 返回本地存档根目录（<exeDir>/userdata）的绝对路径，目录不存在时自动创建。
func GetStorageDir() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	exeDir := filepath.Dir(exePath)
	dataDir := filepath.Join(exeDir, DataDirectoryName)
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		if err := os.Mkdir(dataDir, 0755); err != nil {
			return "", err
		}
	}
	return dataDir, nil
}

// cleanTempFiles 清理存档目录中因异常中断残留的 .tmp 临时文件。
func cleanTempFiles(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".tmp" {
			tmpPath := filepath.Join(dir, entry.Name())
			os.Remove(tmpPath)
			logger.Log.Info("Cleaned temp file", zap.String("file", tmpPath))
		}
	}
}

// GetProfileDir 获取指定 UID 对应的本地存档目录（命名格式为 "<uid>_<timestamp>"）。
// 若已存在同 UID 前缀的目录则清理残留临时文件后直接复用，否则新建目录；uid 为空时返回错误。
func GetProfileDir(uid string) (string, error) {
	baseDir, err := GetStorageDir()
	if err != nil {
		return "", err
	}
	if uid == "" {
		logger.Log.Error("UID is empty, cannot get profile directory")
		return "", fmt.Errorf("UID 不能为空")
	}
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return "", fmt.Errorf("扫描 userdata 失败: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			name := entry.Name()
			if strings.HasPrefix(name, uid+"_") {
				targetDir := filepath.Join(baseDir, name)
				cleanTempFiles(targetDir)
				return targetDir, nil
			}
		}
	}
	timeStr := time.Now().Format("2006-01-02_15-04-05")
	newDirName := fmt.Sprintf("%s_%s", uid, timeStr)
	finalPath := filepath.Join(baseDir, newDirName)
	if err := os.Mkdir(finalPath, 0755); err != nil {
		return "", fmt.Errorf("创建存档目录失败: %w", err)
	}
	return finalPath, nil
}

// getFilePath 构造指定账号、区服与记录分类对应的历史 JSON 文件路径（如 official_char_history.json）。
// 非 B 站区服统一归入官服文件前缀。
func getFilePath(uid, serverType, category string) (string, error) {
	dir, err := GetProfileDir(uid)
	if err != nil {
		return "", err
	}
	prefix := model.ServerOfficial
	if serverType == model.ServerBilibili {
		prefix = model.ServerBilibili
	}
	filename := fmt.Sprintf("%s_%s_history.json", prefix, category)
	return filepath.Join(dir, filename), nil
}

// MergeAndSaveData 将新抓取的寻访记录与本地已有历史合并、按 SeqID 去重并按时间降序排列后持久化。
// 同 SeqID 冲突时以 newData 覆盖旧记录，以支持缺失字段回填；
// 落盘采用「写 .tmp -> 备份旧文件为 .bak -> 重命名替换 -> 清理 .bak」的安全写入流程，
// 替换失败时自动从 .bak 恢复旧文件。若写盘失败仍返回内存中的合并结果与错误。
func MergeAndSaveData[T model.GachaItem](newData []T, uid, serverType, category string) ([]T, error) {
	filePath, err := getFilePath(uid, serverType, category)
	if err != nil {
		return nil, err
	}

	var localData []T
	fileContent, err := os.ReadFile(filePath)
	if err == nil {
		if jsonErr := json.Unmarshal(fileContent, &localData); jsonErr != nil {
			logger.Log.Error("Local file corrupted, overwriting", zap.String("file", filePath))
		}
	}

	// 以 SeqID 为键合并去重；后写入 newData 使新拉取的完整记录覆盖旧记录
	expectedSize := len(localData) + len(newData)
	dataMap := make(map[string]T, expectedSize)
	for _, item := range localData {
		dataMap[item.GetSeqID()] = item
	}
	for _, item := range newData {
		dataMap[item.GetSeqID()] = item
	}

	mergedList := make([]T, 0, len(dataMap))
	for _, item := range dataMap {
		mergedList = append(mergedList, item)
	}

	// 按寻访时间降序排列；同时间戳（如十连抽）按 SeqID 降序保证顺序稳定
	sort.Slice(mergedList, func(i, j int) bool {
		if mergedList[i].GetGachaTime() == mergedList[j].GetGachaTime() {
			return mergedList[i].GetSeqID() > mergedList[j].GetSeqID()
		}
		return mergedList[i].GetGachaTime() > mergedList[j].GetGachaTime()
	})

	outputData, err := json.MarshalIndent(mergedList, "", "  ")
	if err != nil {
		return nil, err
	}

	// 安全落盘 1：先写入 .tmp 临时文件，防止写盘中断破坏原有正式文件
	tempFile := filePath + ".tmp"
	if err := os.WriteFile(tempFile, outputData, 0644); err != nil {
		logger.Log.Error("Failed to write temp file", zap.Error(err))
		return mergedList, fmt.Errorf("写入临时文件失败: %v", err)
	}

	// 安全落盘 2：将现有正式文件重命名为 .bak 备份，为替换失败提供回滚依据
	if _, err := os.Stat(filePath); err == nil {
		backupFile := filePath + ".bak"
		if err := os.Rename(filePath, backupFile); err != nil {
			os.Remove(tempFile)
			logger.Log.Error("Failed to backup old file", zap.Error(err))
			return mergedList, fmt.Errorf("备份旧文件失败: %v", err)
		}
	}

	// 安全落盘 3：将 .tmp 原子重命名为正式文件，失败时尝试从 .bak 恢复
	if err := os.Rename(tempFile, filePath); err != nil {
		backupFile := filePath + ".bak"
		if _, statErr := os.Stat(backupFile); statErr == nil {
			os.Rename(backupFile, filePath)
			logger.Log.Warn("Restored from backup", zap.String("file", filePath))
		}
		logger.Log.Error("Failed to save file", zap.Error(err))
		return mergedList, fmt.Errorf("保存文件失败: %v", err)
	}
	// 安全落盘 4：正式文件就绪后删除 .bak 备份
	backupFile := filePath + ".bak"
	if _, err := os.Stat(backupFile); err == nil {
		os.Remove(backupFile)
	}
	logger.Log.Info("Data saved successfully",
		zap.String("category", category),
		zap.String("uid", uid),
		zap.Int("count", len(mergedList)))

	return mergedList, nil
}

// LoadKnownSeqIDs 读取本地已落盘的历史 JSON 记录并构建 SeqID 集合，供分页抓取执行增量早停判定。
// 缺少必要字段（IsStale 为 true）的记录会被排除，以便下次同步时重新拉取补全；
// 本地无记录或读取失败时返回 nil，调用方将自动退化为全量抓取。
func LoadKnownSeqIDs[T model.GachaItem](uid, serverType, category string) map[string]struct{} {
	list, err := ReadData[T](uid, serverType, category)
	if err != nil {
		if !os.IsNotExist(err) {
			logger.Log.Warn("LoadKnownSeqIDs failed, fallback to full fetch",
				zap.String("category", category), zap.Error(err))
		}
		return nil
	}
	if len(list) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(list))
	skipped := 0
	for _, item := range list {
		// 排除过期记录，使其在下次同步时被重新拉取以补全缺失字段
		if item.IsStale() {
			skipped++
			continue
		}
		set[item.GetSeqID()] = struct{}{}
	}
	if skipped > 0 {
		logger.Log.Info("Stale records excluded from incremental set",
			zap.String("category", category), zap.Int("count", skipped))
	}
	return set
}

// ReadData 读取并反序列化指定账号、区服与分类的本地历史记录 JSON 文件。
func ReadData[T any](uid, serverType, category string) ([]T, error) {
	filePath, err := getFilePath(uid, serverType, category)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	var list []T
	if err := json.Unmarshal(content, &list); err != nil {
		return nil, err
	}
	return list, nil
}
