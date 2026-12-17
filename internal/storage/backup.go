package storage

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// maxBackupEntryBytes 限制单个备份 JSON 文件的解压体积上限（32 MB），防止恶意压缩包耗尽内存
	maxBackupEntryBytes = 32 * 1024 * 1024
	// maxBackupEntries 限制单个备份压缩包允许读取的最大条目数
	maxBackupEntries = 512
)

// allowedArchiveHistoryFiles 限定存档目录内允许打包与恢复的历史文件名白名单
var allowedArchiveHistoryFiles = map[string]bool{
	"official_char_history.json":   true,
	"official_weapon_history.json": true,
	"bilibili_char_history.json":   true,
	"bilibili_weapon_history.json": true,
}

// reservedUserdataDirs 标记 userdata 根目录下的非账号保留子目录，避免被误判为 UID 存档目录
var reservedUserdataDirs = map[string]bool{
	"metadata":   true,
	"logs":       true,
	"poolconfig": true,
}

// ArchiveBackupResult 封装打包导出全部本地存档 ZIP 的结果统计
type ArchiveBackupResult struct {
	Status       string `json:"status"`       // "success" 或 "cancelled"
	ArchiveCount int    `json:"archiveCount"` // 打包的 UID 存档目录数量
	FileCount    int    `json:"fileCount"`    // 写入压缩包的 JSON 文件总数
}

// ArchiveZipInspectResult 封装导入恢复前对备份 ZIP 的安全预检与已有存档检查结果
type ArchiveZipInspectResult struct {
	Status          string   `json:"status"`          // "ready" 或 "cancelled"
	ZipPath         string   `json:"zipPath"`         // 已通过预检的本地 ZIP 路径
	ArchiveCount    int      `json:"archiveCount"`    // 压缩包内包含的有效 UID 存档总数
	NewArchiveCount int      `json:"newArchiveCount"` // 本地尚不存在的新增存档数
	ExistingUIDs    []string `json:"existingUids"`    // 本地已存在的同名 UID 列表
	PoolConfigCount int      `json:"poolConfigCount"` // 包含的卡池配置 JSON 文件数
}

// ArchiveRestoreResult 封装执行备份 ZIP 恢复后的结果统计
type ArchiveRestoreResult struct {
	Status            string `json:"status"`            // "success"
	RestoredCount     int    `json:"restoredCount"`     // 本次新写入或覆盖恢复的 UID 存档数
	SkippedCount      int    `json:"skippedCount"`      // 因本地已存在而安全跳过的 UID 存档数
	PoolConfigUpdated int    `json:"poolConfigUpdated"` // 恢复或补全的卡池配置文件数
}

type parsedZipArchive struct {
	dirName string
	uid     string
	files   map[string][]byte
}

type parsedBackupBundle struct {
	archives    []parsedZipArchive
	poolConfigs map[string][]byte
}

// ExportArchivesZipToFile 将 userdata 下的有效账号存档目录与 poolConfig 原子打包为单个 ZIP 文件
// 自动排除 metadata 图片缓存、logs 日志及临时备份文件，确保备份轻量且不含任何凭据
func ExportArchivesZipToFile(destPath string) (ArchiveBackupResult, error) {
	baseDir, err := GetStorageDir()
	if err != nil {
		return ArchiveBackupResult{}, fmt.Errorf("获取数据目录失败: %w", err)
	}

	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return ArchiveBackupResult{}, fmt.Errorf("读取数据目录失败: %w", err)
	}

	type zipEntry struct {
		arcPath  string // 写入 ZIP 内部使用的正斜杠相对路径
		diskPath string // 本机磁盘上的实际文件路径
	}
	var toPack []zipEntry
	archiveCount := 0

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirName := entry.Name()
		if reservedUserdataDirs[strings.ToLower(dirName)] {
			continue
		}

		subDir := filepath.Join(baseDir, dirName)
		subFiles, readErr := os.ReadDir(subDir)
		if readErr != nil {
			continue
		}

		matched := 0
		for _, f := range subFiles {
			if f.IsDir() {
				continue
			}
			name := f.Name()
			if !allowedArchiveHistoryFiles[name] {
				continue
			}
			toPack = append(toPack, zipEntry{
				arcPath:  path.Join(dirName, name),
				diskPath: filepath.Join(subDir, name),
			})
			matched++
		}
		if matched > 0 {
			archiveCount++
		}
	}

	if archiveCount == 0 {
		return ArchiveBackupResult{}, fmt.Errorf("当前本地没有任何可备份的寻访存档")
	}

	// 附带打包 poolConfig 下的卡池配置 JSON，方便换机后离线还原 UP 与卡池顺序
	poolCfgDir := filepath.Join(baseDir, "poolConfig")
	if cfgFiles, cfgErr := os.ReadDir(poolCfgDir); cfgErr == nil {
		for _, f := range cfgFiles {
			if f.IsDir() {
				continue
			}
			name := f.Name()
			if !strings.HasSuffix(strings.ToLower(name), ".json") {
				continue
			}
			toPack = append(toPack, zipEntry{
				arcPath:  path.Join("poolConfig", name),
				diskPath: filepath.Join(poolCfgDir, name),
			})
		}
	}

	// 排序后让每次生成的压缩包内部条目顺序稳定且可预期
	sort.Slice(toPack, func(i, j int) bool {
		return toPack[i].arcPath < toPack[j].arcPath
	})

	tmpPath := destPath + ".tmp"
	outFile, err := os.Create(tmpPath)
	if err != nil {
		return ArchiveBackupResult{}, fmt.Errorf("创建备份文件失败: %w", err)
	}

	zw := zip.NewWriter(outFile)
	cleanup := func() {
		_ = zw.Close()
		_ = outFile.Close()
		_ = os.Remove(tmpPath)
	}

	for _, item := range toPack {
		raw, readErr := os.ReadFile(item.diskPath)
		if readErr != nil {
			cleanup()
			return ArchiveBackupResult{}, fmt.Errorf("读取存档文件失败 (%s): %w", item.arcPath, readErr)
		}
		fw, createErr := zw.Create(item.arcPath)
		if createErr != nil {
			cleanup()
			return ArchiveBackupResult{}, fmt.Errorf("写入压缩条目失败 (%s): %w", item.arcPath, createErr)
		}
		if _, copyErr := fw.Write(raw); copyErr != nil {
			cleanup()
			return ArchiveBackupResult{}, fmt.Errorf("写入压缩内容失败 (%s): %w", item.arcPath, copyErr)
		}
	}

	if err := zw.Close(); err != nil {
		_ = outFile.Close()
		_ = os.Remove(tmpPath)
		return ArchiveBackupResult{}, fmt.Errorf("完成压缩包写入失败: %w", err)
	}
	if err := outFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return ArchiveBackupResult{}, fmt.Errorf("关闭备份文件失败: %w", err)
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return ArchiveBackupResult{}, fmt.Errorf("保存备份文件失败: %w", err)
	}

	return ArchiveBackupResult{
		Status:       "success",
		ArchiveCount: archiveCount,
		FileCount:    len(toPack),
	}, nil
}

// InspectArchivesZipFile 校验备份 ZIP 的结构安全性，并筛选出本地 userdata 已存在的 UID 列表
func InspectArchivesZipFile(zipPath string) (ArchiveZipInspectResult, error) {
	bundle, err := parseBackupZip(zipPath)
	if err != nil {
		return ArchiveZipInspectResult{}, err
	}

	existingByUID, err := scanExistingArchiveDirsByUID()
	if err != nil {
		return ArchiveZipInspectResult{}, err
	}

	existingUIDs := make([]string, 0)
	newCount := 0
	for _, arc := range bundle.archives {
		if _, exists := existingByUID[arc.uid]; exists {
			existingUIDs = append(existingUIDs, arc.uid)
		} else {
			newCount++
		}
	}
	sort.Strings(existingUIDs)

	return ArchiveZipInspectResult{
		Status:          "ready",
		ZipPath:         zipPath,
		ArchiveCount:    len(bundle.archives),
		NewArchiveCount: newCount,
		ExistingUIDs:    existingUIDs,
		PoolConfigCount: len(bundle.poolConfigs),
	}, nil
}

// RestoreArchivesZipFile 将已校验的备份 ZIP 恢复到本地 userdata 目录
// overwrite 为 false 时仅补全本地缺失的 UID 存档且不覆盖已有目录，为 true 时替换同 UID 的旧存档目录
func RestoreArchivesZipFile(zipPath string, overwrite bool) (ArchiveRestoreResult, error) {
	bundle, err := parseBackupZip(zipPath)
	if err != nil {
		return ArchiveRestoreResult{}, err
	}

	baseDir, err := GetStorageDir()
	if err != nil {
		return ArchiveRestoreResult{}, fmt.Errorf("获取数据目录失败: %w", err)
	}
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return ArchiveRestoreResult{}, fmt.Errorf("创建数据目录失败: %w", err)
	}

	existingByUID, err := scanExistingArchiveDirsByUID()
	if err != nil {
		return ArchiveRestoreResult{}, err
	}

	restoredCount := 0
	skippedCount := 0

	for _, arc := range bundle.archives {
		existingDirs, exists := existingByUID[arc.uid]
		if exists && !overwrite {
			skippedCount++
			continue
		}

		// 覆盖模式先移除同 UID 旧目录，防止同一 UID 因时间戳不同在 userdata 下产生重复目录
		if exists && overwrite {
			for _, oldDir := range existingDirs {
				oldPath := filepath.Join(baseDir, oldDir)
				if filepath.Base(oldPath) == oldDir {
					if rmErr := os.RemoveAll(oldPath); rmErr != nil {
						return ArchiveRestoreResult{}, fmt.Errorf("清理旧存档目录失败 (%s): %w", oldDir, rmErr)
					}
				}
			}
		}

		targetDir := filepath.Join(baseDir, arc.dirName)
		if filepath.Base(targetDir) != arc.dirName {
			return ArchiveRestoreResult{}, fmt.Errorf("非法存档目录名: %s", arc.dirName)
		}
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return ArchiveRestoreResult{}, fmt.Errorf("创建存档目录失败 (%s): %w", arc.dirName, err)
		}

		for fileName, content := range arc.files {
			if err := writeFileAtomic(filepath.Join(targetDir, fileName), content); err != nil {
				return ArchiveRestoreResult{}, fmt.Errorf("写入存档文件失败 (%s/%s): %w", arc.dirName, fileName, err)
			}
		}
		restoredCount++
	}

	poolCfgUpdated := 0
	if len(bundle.poolConfigs) > 0 {
		poolCfgDir := filepath.Join(baseDir, "poolConfig")
		if err := os.MkdirAll(poolCfgDir, 0755); err != nil {
			return ArchiveRestoreResult{}, fmt.Errorf("创建 poolConfig 目录失败: %w", err)
		}
		for fileName, content := range bundle.poolConfigs {
			dst := filepath.Join(poolCfgDir, fileName)
			if !overwrite {
				if _, statErr := os.Stat(dst); statErr == nil {
					continue
				}
			}
			if err := writeFileAtomic(dst, content); err != nil {
				return ArchiveRestoreResult{}, fmt.Errorf("写入卡池配置失败 (%s): %w", fileName, err)
			}
			poolCfgUpdated++
		}
	}

	return ArchiveRestoreResult{
		Status:            "success",
		RestoredCount:     restoredCount,
		SkippedCount:      skippedCount,
		PoolConfigUpdated: poolCfgUpdated,
	}, nil
}

// parseBackupZip 解析并校验备份 ZIP，拦截路径穿越和超大条目，仅收集白名单内的合法 JSON 文件
func parseBackupZip(zipPath string) (*parsedBackupBundle, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("无法打开备份压缩包: %w", err)
	}
	defer zr.Close()

	if len(zr.File) > maxBackupEntries {
		return nil, fmt.Errorf("压缩包条目数超过安全上限（%d）", maxBackupEntries)
	}

	archiveMap := make(map[string]*parsedZipArchive)
	uidSeen := make(map[string]string)
	poolConfigs := make(map[string][]byte)

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		norm := strings.ReplaceAll(f.Name, "\\", "/")
		if strings.HasPrefix(norm, "/") || strings.Contains(norm, "..") || strings.Contains(norm, ":") {
			return nil, fmt.Errorf("压缩包包含不安全路径: %s", f.Name)
		}

		parts := strings.Split(norm, "/")
		if len(parts) != 2 {
			continue
		}
		topDir, fileName := parts[0], parts[1]
		if !isSafeSingleSegment(topDir) || !isSafeSingleSegment(fileName) {
			return nil, fmt.Errorf("压缩包包含非法文件名: %s", f.Name)
		}

		if strings.EqualFold(topDir, "poolConfig") {
			if !strings.HasSuffix(strings.ToLower(fileName), ".json") {
				continue
			}
			raw, readErr := readZipJSONEntry(f)
			if readErr != nil {
				return nil, readErr
			}
			poolConfigs[fileName] = raw
			continue
		}

		if reservedUserdataDirs[strings.ToLower(topDir)] || !allowedArchiveHistoryFiles[fileName] {
			continue
		}

		raw, readErr := readZipJSONEntry(f)
		if readErr != nil {
			return nil, readErr
		}

		uid := extractUIDFromDirName(topDir)
		if prevDir, dup := uidSeen[uid]; dup && prevDir != topDir {
			return nil, fmt.Errorf("压缩包内存在重复的 UID 存档目录: %s", uid)
		}
		uidSeen[uid] = topDir

		arc, ok := archiveMap[topDir]
		if !ok {
			arc = &parsedZipArchive{
				dirName: topDir,
				uid:     uid,
				files:   make(map[string][]byte),
			}
			archiveMap[topDir] = arc
		}
		arc.files[fileName] = raw
	}

	if len(archiveMap) == 0 {
		return nil, fmt.Errorf("该压缩包中未检测到有效的终末地寻访存档文件")
	}

	archives := make([]parsedZipArchive, 0, len(archiveMap))
	for _, arc := range archiveMap {
		archives = append(archives, *arc)
	}
	sort.Slice(archives, func(i, j int) bool {
		return archives[i].dirName < archives[j].dirName
	})

	return &parsedBackupBundle{
		archives:    archives,
		poolConfigs: poolConfigs,
	}, nil
}

// readZipJSONEntry 限额读取单个 ZIP 条目并校验其为合法 JSON，防止压缩炸弹或损坏文件落盘
func readZipJSONEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("读取压缩条目失败 (%s): %w", f.Name, err)
	}
	defer rc.Close()

	limited := io.LimitReader(rc, maxBackupEntryBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("解压条目失败 (%s): %w", f.Name, err)
	}
	if int64(len(raw)) > maxBackupEntryBytes {
		return nil, fmt.Errorf("文件体积超过安全限制 (%s)", f.Name)
	}
	if !json.Valid(raw) {
		return nil, fmt.Errorf("备份文件中的 JSON 格式无效 (%s)", f.Name)
	}
	return raw, nil
}

// scanExistingArchiveDirsByUID 扫描本地 userdata 目录，按 UID 聚合已包含有效历史文件的目录名
func scanExistingArchiveDirsByUID() (map[string][]string, error) {
	baseDir, err := GetStorageDir()
	if err != nil {
		return nil, fmt.Errorf("获取数据目录失败: %w", err)
	}

	entries, err := os.ReadDir(baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string][]string{}, nil
		}
		return nil, fmt.Errorf("读取数据目录失败: %w", err)
	}

	result := make(map[string][]string)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirName := entry.Name()
		if reservedUserdataDirs[strings.ToLower(dirName)] {
			continue
		}
		subDir := filepath.Join(baseDir, dirName)
		hasValidHistory := false
		for histName := range allowedArchiveHistoryFiles {
			if _, statErr := os.Stat(filepath.Join(subDir, histName)); statErr == nil {
				hasValidHistory = true
				break
			}
		}
		if !hasValidHistory {
			continue
		}
		uid := extractUIDFromDirName(dirName)
		result[uid] = append(result[uid], dirName)
	}
	return result, nil
}

func extractUIDFromDirName(dirName string) string {
	parts := strings.SplitN(dirName, "_", 2)
	if len(parts) == 2 && parts[0] != "" {
		return parts[0]
	}
	return dirName
}

func isSafeSingleSegment(seg string) bool {
	if seg == "" || seg == "." || seg == ".." {
		return false
	}
	return !strings.ContainsAny(seg, `/\:*?"<>|`+"\x00")
}

func writeFileAtomic(dst string, data []byte) error {
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
