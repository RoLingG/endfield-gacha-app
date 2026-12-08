package api

import (
	"Go_Arknights_Gacha_App/internal/model"
	"Go_Arknights_Gacha_App/internal/storage"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ScanLocalArchives 扫描 userdata 目录下所有包含有效抽卡历史文件的本地存档目录。
// 返回结果按目录时间戳降序排列；不包含任何官服或 B 站历史文件的子目录会被忽略。
func ScanLocalArchives() ([]model.LocalArchive, error) {
	baseDir, err := storage.GetStorageDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return nil, err
	}
	var archives []model.LocalArchive
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirName := entry.Name()
		fullPath := filepath.Join(baseDir, dirName)
		// 只要存在角色或武器任一历史文件，即视为该区服存在有效存档
		var servers []string
		if _, err := os.Stat(filepath.Join(fullPath, "official_char_history.json")); err == nil {
			servers = append(servers, model.ServerOfficial)
		} else if _, err := os.Stat(filepath.Join(fullPath, "official_weapon_history.json")); err == nil {
			servers = append(servers, model.ServerOfficial)
		}
		if _, err := os.Stat(filepath.Join(fullPath, "bilibili_char_history.json")); err == nil {
			servers = append(servers, model.ServerBilibili)
		} else if _, err := os.Stat(filepath.Join(fullPath, "bilibili_weapon_history.json")); err == nil {
			servers = append(servers, model.ServerBilibili)
		}
		if len(servers) == 0 {
			continue
		}
		// 目录名约定格式为 "<uid>_<timestamp>"；非标准命名时将整个目录名作为 UID
		var uid, ts string
		parts := strings.SplitN(dirName, "_", 2)
		if len(parts) == 2 {
			uid = parts[0]
			ts = parts[1]
		} else {
			uid = dirName
			ts = "unknown"
		}
		archives = append(archives, model.LocalArchive{
			Uid:       uid,
			Timestamp: ts,
			Path:      fullPath,
			Servers:   servers,
		})
	}
	sort.Slice(archives, func(i, j int) bool {
		return archives[i].Timestamp > archives[j].Timestamp
	})
	return archives, nil
}
