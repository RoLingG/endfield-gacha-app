package main

import (
	"Go_Arknights_Gacha_App/internal/api"
	"Go_Arknights_Gacha_App/internal/auth"
	"Go_Arknights_Gacha_App/internal/export"
	"Go_Arknights_Gacha_App/internal/logger"
	"Go_Arknights_Gacha_App/internal/metadata"
	"Go_Arknights_Gacha_App/internal/model"
	"Go_Arknights_Gacha_App/internal/storage"
	"Go_Arknights_Gacha_App/internal/update"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	runtimeOs "runtime"
	"strings"
	"sync"
	"time"

	"github.com/energye/systray"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"go.uber.org/zap"
)

// App 封装 Wails 后端暴露给前端的所有绑定方法与运行期状态。
// 其中 cancelFunc 受 mu 保护，用于支持前端主动取消正在进行的异步抓取或同步操作。
type App struct {
	ctx        context.Context
	cancelFunc context.CancelFunc
	mu         sync.Mutex
	metaMgr    *metadata.Manager
}

// NewApp 创建应用实例并绑定元数据管理器。
func NewApp(metaMgr *metadata.Manager) *App {
	return &App{
		metaMgr: metaMgr,
	}
}

// startup 是 Wails 的 OnStartup 生命周期回调，保存运行时上下文并启动系统托盘。
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.appSystray()
}

// startCancellableOperation 创建新的可取消上下文，并先取消尚未结束的上一轮操作。
func (a *App) startCancellableOperation() context.Context {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.cancelFunc != nil {
		a.cancelFunc()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancelFunc = cancel
	return ctx
}

// CancelCurrentOperation 取消当前正在进行的异步操作（如抽卡记录抓取或元数据同步）。
func (a *App) CancelCurrentOperation() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.cancelFunc != nil {
		logger.Log.Info("User requested to cancel current operation")
		a.cancelFunc()
		a.cancelFunc = nil
	}
}

func (a *App) clearCancelFunc() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancelFunc = nil
}

// ================= 窗口控制 =================

// ReloadFrontend 重新加载前端 WebView 页面。
func (a *App) ReloadFrontend() {
	wailsRuntime.WindowReload(a.ctx)
}

// WindowMinSize 将应用窗口最小化。
func (a *App) WindowMinSize() {
	wailsRuntime.WindowMinimise(a.ctx)
}

// WindowToggleMaxSize 切换窗口最大化状态，并返回切换后的最大化状态。
func (a *App) WindowToggleMaxSize() bool {
	isMax := wailsRuntime.WindowIsMaximised(a.ctx)
	if isMax {
		wailsRuntime.WindowUnmaximise(a.ctx)
	} else {
		wailsRuntime.WindowMaximise(a.ctx)
	}
	return !isMax
}

// WindowClose 隐藏主窗口至系统托盘，不退出应用进程。
func (a *App) WindowClose() {
	wailsRuntime.Hide(a.ctx)
}

// ================= 文件系统与导出 =================

// OpenDataFolder 使用系统默认文件管理器打开本地数据目录。
func (a *App) OpenDataFolder() {
	dir, err := storage.GetStorageDir()
	if err != nil {
		logger.Log.Error("Failed to get storage dir", zap.Error(err))
		return
	}
	logger.Log.Info("User requested to open data folder", zap.String("path", dir))

	var cmd *exec.Cmd
	switch runtimeOs.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default: // linux
		cmd = exec.Command("xdg-open", dir)
	}

	if err := cmd.Start(); err != nil {
		logger.Log.Error("Failed to open folder explorer", zap.Error(err))
	}
}

// ExportData 将指定账号的本地抽卡记录导出为 Excel（.xlsx）或 CSV（.csv）文件。
// 用户取消保存对话框时返回 "cancelled"，导出成功返回 "success"。
func (a *App) ExportData(uid string, serverType string) (string, error) {
	logger.Log.Info("Frontend requested: ExportData", zap.String("uid", uid), zap.String("server", serverType))
	if uid == "" {
		return "", fmt.Errorf("UID 不能为空")
	}
	charList, err := storage.ReadData[model.EndFieldCharInfo](uid, serverType, model.PoolTypeChar)
	if err != nil {
		charList = []model.EndFieldCharInfo{}
	}
	weaponList, err := storage.ReadData[model.EndFieldWeaponInfo](uid, serverType, model.PoolTypeWeapon)
	if err != nil {
		weaponList = []model.EndFieldWeaponInfo{}
	}
	if len(charList) == 0 && len(weaponList) == 0 {
		return "", fmt.Errorf("当前没有任何数据可导出")
	}
	defaultName := fmt.Sprintf("endfield_data_%s_%s", uid, serverType)
	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出抽卡记录",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel Files (*.xlsx)", Pattern: "*.xlsx"},
			{DisplayName: "CSV Files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		logger.Log.Error("Failed to open save dialog", zap.Error(err))
		return "", err
	}
	if savePath == "" {
		return "cancelled", nil
	}

	var exportErr error
	if strings.HasSuffix(savePath, ".csv") {
		exportErr = export.SaveToCSV(savePath, charList, weaponList)
	} else {
		exportErr = export.SaveToExcel(savePath, charList, weaponList)
	}
	if exportErr != nil {
		logger.Log.Error("Export failed", zap.Error(exportErr))
		return "", fmt.Errorf("导出文件失败: %v", exportErr)
	}

	return "success", nil
}

// ExportDataDirect 将前端传入的临时 JSON 字符串（dataType 为 "char" 或武器类型）导出为 Excel 或 CSV 文件。
// 用户取消保存对话框时返回 "cancelled"，导出成功返回 "success"。
func (a *App) ExportDataDirect(jsonData string, dataType string) (string, error) {
	logger.Log.Info("Frontend requested: ExportDataDirect", zap.String("dataType", dataType))
	if jsonData == "" {
		return "", fmt.Errorf("JSON 数据不能为空")
	}
	var charList []model.EndFieldCharInfo
	var weaponList []model.EndFieldWeaponInfo
	if dataType == "char" {
		charList = make([]model.EndFieldCharInfo, 0)
		if err := json.Unmarshal([]byte(jsonData), &charList); err != nil {
			return "", fmt.Errorf("JSON 数据解析失败: %v", err)
		}
	} else {
		weaponList = make([]model.EndFieldWeaponInfo, 0)
		if err := json.Unmarshal([]byte(jsonData), &weaponList); err != nil {
			return "", fmt.Errorf("JSON 数据解析失败: %v", err)
		}
	}
	if len(charList) == 0 && len(weaponList) == 0 {
		return "", fmt.Errorf("当前没有任何数据可导出")
	}
	defaultName := fmt.Sprintf("endfield_data_temp_%s", dataType)
	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出抽卡记录",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel Files (*.xlsx)", Pattern: "*.xlsx"},
			{DisplayName: "CSV Files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		logger.Log.Error("Failed to open save dialog", zap.Error(err))
		return "", err
	}
	if savePath == "" {
		return "cancelled", nil
	}

	var exportErr error
	if strings.HasSuffix(savePath, ".csv") {
		exportErr = export.SaveToCSV(savePath, charList, weaponList)
	} else {
		exportErr = export.SaveToExcel(savePath, charList, weaponList)
	}
	if exportErr != nil {
		logger.Log.Error("Export failed", zap.Error(exportErr))
		return "", fmt.Errorf("导出文件失败: %v", exportErr)
	}

	return "success", nil
}

// SavePngImage 将前端生成的 Base64 PNG 分享图通过系统保存对话框写入本地文件。
// 用户取消保存对话框时返回 "cancelled"，保存成功返回 "success"。
func (a *App) SavePngImage(defaultName string, base64Data string) (string, error) {
	logger.Log.Info("Frontend requested: SavePngImage", zap.String("defaultName", defaultName))
	payload := strings.TrimSpace(base64Data)
	if idx := strings.Index(payload, ","); idx >= 0 {
		payload = payload[idx+1:]
	}
	if payload == "" {
		return "", fmt.Errorf("图片数据不能为空")
	}

	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", fmt.Errorf("图片数据解码失败: %v", err)
	}

	filename := strings.TrimSpace(defaultName)
	if filename == "" {
		filename = "endfield_gacha_card.png"
	} else if !strings.HasSuffix(strings.ToLower(filename), ".png") {
		filename += ".png"
	}

	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "保存寻访记录图",
		DefaultFilename: filename,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "PNG Image (*.png)", Pattern: "*.png"},
		},
	})
	if err != nil {
		logger.Log.Error("Failed to open PNG save dialog", zap.Error(err))
		return "", err
	}
	if savePath == "" {
		return "cancelled", nil
	}
	if !strings.HasSuffix(strings.ToLower(savePath), ".png") {
		savePath += ".png"
	}

	if err := os.WriteFile(savePath, raw, 0644); err != nil {
		logger.Log.Error("Failed to write PNG file", zap.String("path", savePath), zap.Error(err))
		return "", fmt.Errorf("保存图片失败: %v", err)
	}
	return "success", nil
}

// ExportArchivesZip 弹出系统保存对话框，将本地所有有效寻访存档与 poolConfig 打包为单个 ZIP 备份文件
// 若传入当前选中的 activeUID，会自动拼入默认文件名方便识别；用户取消对话框时返回 Status="cancelled"
func (a *App) ExportArchivesZip(activeUID string) (storage.ArchiveBackupResult, error) {
	logger.Log.Info("Frontend requested: ExportArchivesZip", zap.String("active_uid", activeUID))
	datePart := time.Now().Format("20060102")
	safeUID := strings.TrimSpace(activeUID)
	safeUID = strings.NewReplacer("/", "", "\\", "", ":", "", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "", " ", "").Replace(safeUID)
	defaultName := fmt.Sprintf("endfield_archives_%s.zip", datePart)
	if safeUID != "" {
		defaultName = fmt.Sprintf("endfield_archives_%s_%s.zip", safeUID, datePart)
	}
	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出本地存档备份",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "ZIP Archive (*.zip)", Pattern: "*.zip"},
		},
	})
	if err != nil {
		logger.Log.Error("Failed to open backup save dialog", zap.Error(err))
		return storage.ArchiveBackupResult{}, err
	}
	if savePath == "" {
		return storage.ArchiveBackupResult{Status: "cancelled"}, nil
	}
	if !strings.HasSuffix(strings.ToLower(savePath), ".zip") {
		savePath += ".zip"
	}

	res, err := storage.ExportArchivesZipToFile(savePath)
	if err != nil {
		logger.Log.Error("Failed to export archives zip", zap.String("path", savePath), zap.Error(err))
		return storage.ArchiveBackupResult{}, err
	}
	logger.Log.Info("Archives zip exported",
		zap.String("path", savePath),
		zap.Int("archives", res.ArchiveCount),
		zap.Int("files", res.FileCount))
	return res, nil
}

// InspectArchivesZip 弹出系统文件选择框选取 ZIP 备份包，执行安全校验与本地 UID 冲突预检。
// 用户取消对话框时返回 Status="cancelled"。
func (a *App) InspectArchivesZip() (storage.ArchiveZipInspectResult, error) {
	logger.Log.Info("Frontend requested: InspectArchivesZip")
	selection, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要恢复的存档备份包",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "ZIP Archive (*.zip)", Pattern: "*.zip"},
		},
	})
	if err != nil {
		logger.Log.Error("Failed to open backup file dialog", zap.Error(err))
		return storage.ArchiveZipInspectResult{}, err
	}
	if selection == "" {
		return storage.ArchiveZipInspectResult{Status: "cancelled"}, nil
	}

	res, err := storage.InspectArchivesZipFile(selection)
	if err != nil {
		logger.Log.Warn("Invalid backup zip selected", zap.String("path", selection), zap.Error(err))
		return storage.ArchiveZipInspectResult{}, err
	}
	return res, nil
}

// RestoreArchivesZip 将已通过预检的备份 ZIP 解包恢复至本地 userdata 目录。
// overwrite 为 false 时跳过本地已存在的 UID 仅补全缺失存档；为 true 时覆盖替换同名 UID 存档。
func (a *App) RestoreArchivesZip(zipPath string, overwrite bool) (storage.ArchiveRestoreResult, error) {
	logger.Log.Info("Frontend requested: RestoreArchivesZip",
		zap.String("path", zipPath),
		zap.Bool("overwrite", overwrite))
	if strings.TrimSpace(zipPath) == "" {
		return storage.ArchiveRestoreResult{}, fmt.Errorf("备份文件路径不能为空")
	}

	res, err := storage.RestoreArchivesZipFile(zipPath, overwrite)
	if err != nil {
		logger.Log.Error("Failed to restore archives zip", zap.String("path", zipPath), zap.Error(err))
		return storage.ArchiveRestoreResult{}, err
	}
	logger.Log.Info("Archives zip restored",
		zap.Int("restored", res.RestoredCount),
		zap.Int("skipped", res.SkippedCount),
		zap.Int("poolConfig", res.PoolConfigUpdated))
	return res, nil
}

// ================= 鉴权与数据同步 =================

// LoginResponse 封装官网登录成功后的授权凭据与绑定的终末地角色列表。
type LoginResponse struct {
	HgToken string                    `json:"hgToken"`
	Players []model.PlayerBindingInfo `json:"players"`
}

// LoginAndFetchPlayers 使用短 Token 换取 hgToken，并拉取账号下绑定的终末地角色列表。
func (a *App) LoginAndFetchPlayers(shortToken string) (LoginResponse, error) {
	logger.Log.Info("Frontend requested: LoginAndFetchPlayers")
	hgToken, err := api.GetGrantToken(shortToken)
	if err != nil {
		return LoginResponse{}, err
	}
	players, err := api.GetPlayerBindings(hgToken)
	if err != nil {
		return LoginResponse{}, err
	}
	return LoginResponse{
		HgToken: hgToken,
		Players: players,
	}, nil
}

// SyncDataByChoice 为前端选定的角色换取 u8Token 并同步角色池与武器池抽卡记录。
// fullSync 为 true 时跳过增量早停，强制执行全量抓取（用于官方分页变化导致增量漏抓时的手动兜底）。
func (a *App) SyncDataByChoice(hgToken string, uid string, serverType string, fullSync bool) (string, error) {
	logger.Log.Info("Frontend requested: SyncDataByChoice",
		zap.String("uid", uid), zap.String("server", serverType), zap.Bool("full_sync", fullSync))
	u8Token, err := api.GetU8Token(hgToken, uid)
	if err != nil {
		return "", err
	}
	return a.internalFetchAndSave(u8Token, "1", "zh-cn", uid, serverType, fullSync)
}

// internalFetchAndSave 执行角色与武器抽卡记录的抓取、合并落盘，并通过 Wails 事件向前端推送进度。
// fullSync 为 true 时 knownSeqIDs 传 nil，走全量抓取路径。
func (a *App) internalFetchAndSave(token, serverID, lang string, uid string, serverType string, fullSync bool) (string, error) {
	ctx := a.startCancellableOperation()
	defer a.clearCancelFunc()

	wailsRuntime.EventsEmit(a.ctx, "fetch-progress", "正在抓取角色数据...")
	var charKnown map[string]struct{}
	if !fullSync {
		charKnown = storage.LoadKnownSeqIDs[model.EndFieldCharInfo](uid, serverType, model.PoolTypeChar)
	}
	charData, err := api.FetchCharDataAll(ctx, token, serverID, lang, charKnown)
	if err != nil {
		return "", fmt.Errorf("角色记录抓取失败: %v", err)
	}
	wailsRuntime.EventsEmit(a.ctx, "fetch-progress", fmt.Sprintf("已获取 %d 条角色记录，正在保存...", len(charData)))
	if _, err := storage.MergeAndSaveData(charData, uid, serverType, model.PoolTypeChar); err != nil {
		logger.Log.Warn("Character save warning", zap.Error(err))
	}

	wailsRuntime.EventsEmit(a.ctx, "fetch-progress", "正在抓取武器数据...")
	var weaponKnown map[string]struct{}
	if !fullSync {
		weaponKnown = storage.LoadKnownSeqIDs[model.EndFieldWeaponInfo](uid, serverType, model.PoolTypeWeapon)
	}
	weaponData, err := api.FetchWeaponDataAll(ctx, token, serverID, lang, weaponKnown)
	if err != nil {
		return "", fmt.Errorf("武器记录抓取失败: %v", err)
	}
	wailsRuntime.EventsEmit(a.ctx, "fetch-progress", fmt.Sprintf("已获取 %d 条武器记录，正在保存...", len(weaponData)))
	if _, err := storage.MergeAndSaveData(weaponData, uid, serverType, model.PoolTypeWeapon); err != nil {
		logger.Log.Warn("Weapon save warning", zap.Error(err))
	}

	wailsRuntime.EventsEmit(a.ctx, "fetch-progress", "数据同步完成！")
	return "success", nil
}

// ================= 本地存档与临时导入 =================

// LocalDataResponse 封装按卡池名称（复刻池带 #期数 后缀）分组的本地抽卡记录。
type LocalDataResponse struct {
	Char   map[string][]model.EndFieldCharInfo   `json:"char"`
	Weapon map[string][]model.EndFieldWeaponInfo `json:"weapon"`
}

// CheckLocalFiles 扫描本地数据目录并返回所有已保存的账号存档信息。
func (a *App) CheckLocalFiles() ([]model.LocalArchive, error) {
	logger.Log.Info("Frontend requested: CheckLocalFiles")
	archives, err := api.ScanLocalArchives()
	if err != nil {
		logger.Log.Error("Failed to scan local archives", zap.Error(err))
		return []model.LocalArchive{}, err
	}
	return archives, nil
}

// LoadLocalGachaHistory 读取指定账号的本地角色与武器抽卡记录，并按卡池分组返回。
func (a *App) LoadLocalGachaHistory(uid string, serverType string) (LocalDataResponse, error) {
	logger.Log.Info("Frontend requested: LoadLocalGachaHistory",
		zap.String("uid", uid),
		zap.String("server", serverType),
	)
	if uid == "" {
		return LocalDataResponse{}, fmt.Errorf("读取本地历史数据失败：uid 不能为空")
	}
	charList, err := storage.ReadData[model.EndFieldCharInfo](uid, serverType, model.PoolTypeChar)
	if err != nil {
		logger.Log.Warn("Failed to read local char history, fallback to empty data",
			zap.String("uid", uid),
			zap.String("server", serverType),
			zap.Error(err),
		)
		charList = []model.EndFieldCharInfo{}
	}
	weaponList, err := storage.ReadData[model.EndFieldWeaponInfo](uid, serverType, model.PoolTypeWeapon)
	if err != nil {
		logger.Log.Warn("Failed to read local weapon history, fallback to empty data",
			zap.String("uid", uid),
			zap.String("server", serverType),
			zap.Error(err),
		)
		weaponList = []model.EndFieldWeaponInfo{}
	}

	charGrouped := make(map[string][]model.EndFieldCharInfo)
	if len(charList) > 0 {
		charGrouped = groupByPoolName(charList)
	}

	weaponGrouped := make(map[string][]model.EndFieldWeaponInfo)
	if len(weaponList) > 0 {
		weaponGrouped = groupByPoolName(weaponList)
	}

	return LocalDataResponse{
		Char:   charGrouped,
		Weapon: weaponGrouped,
	}, nil
}

// DeleteLocalGachaHistory 删除本地数据目录下指定的账号存档文件夹。
// 通过路径基名校验防止路径穿越导致的越权删除。
func (a *App) DeleteLocalGachaHistory(folderName string) error {
	baseDir, err := storage.GetStorageDir()
	if err != nil {
		logger.Log.Error("Failed to get data directory", zap.Error(err))
		return fmt.Errorf("获取数据目录失败: %v", err)
	}
	targetDir := filepath.Join(baseDir, folderName)
	// 安全校验，防止越权删除（如传入 "../../windows"）
	if filepath.Base(targetDir) != folderName {
		return fmt.Errorf("非法目录路径: %v", folderName)
	}
	return os.RemoveAll(targetDir)
}

// OpenOfficialLoginWindow 启动内置官网登录窗口获取短 Token，并换取 hgToken 与绑定角色列表。
func (a *App) OpenOfficialLoginWindow() (LoginResponse, error) {
	logger.Log.Info("Frontend requested: OpenOfficialLoginWindow")
	token, err := auth.OpenLoginWindow()
	if err != nil {
		logger.Log.Error("Login window closed or failed", zap.Error(err))
		return LoginResponse{}, err
	}
	logger.Log.Info("Token retrieved successfully", zap.Int("token_len", len(token)))
	hgToken, err := api.GetGrantToken(token)
	if err != nil {
		logger.Log.Error("Failed to exchange grant token", zap.Error(err))
		return LoginResponse{}, fmt.Errorf("hgToken 获取失败: %v", err)
	}
	logger.Log.Info("Grant Token exchanged successfully")
	players, err := api.GetPlayerBindings(hgToken)
	if err != nil {
		logger.Log.Error("Failed to fetch players with token", zap.Error(err))
		return LoginResponse{}, err
	}
	return LoginResponse{
		HgToken: hgToken,
		Players: players,
	}, nil
}

// ImportResponse 封装临时导入的本地 JSON 文件类型与原始内容。
type ImportResponse struct {
	Type     string `json:"type"`     // "char" 或 "weapon"
	JsonData string `json:"jsonData"` // 原始 JSON 文本
}

// ImportTemporaryJson 打开文件选择框读取本地抽卡记录 JSON 文件用于临时预览，不写入本地存档。
// 根据内容关键字或文件名自动识别 "char" / "weapon" 类型。
func (a *App) ImportTemporaryJson() (ImportResponse, error) {
	selection, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "临时导入数据",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "JSON Files (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return ImportResponse{}, err
	}
	if selection == "" {
		return ImportResponse{}, fmt.Errorf("cancelled")
	}
	fileContent, err := os.ReadFile(selection)
	if err != nil {
		return ImportResponse{}, fmt.Errorf("读取文件失败: %v", err)
	}
	contentStr := string(fileContent)
	isChar := false
	isWeapon := false
	if strings.Contains(contentStr, "\"charId\"") || strings.Contains(selection, "char") {
		isChar = true
	} else if strings.Contains(contentStr, "\"weaponId\"") || strings.Contains(selection, "weapon") {
		isWeapon = true
	}
	if isChar {
		return ImportResponse{
			Type:     "char",
			JsonData: contentStr,
		}, nil
	} else if isWeapon {
		return ImportResponse{
			Type:     "weapon",
			JsonData: contentStr,
		}, nil
	}
	return ImportResponse{}, fmt.Errorf("无法识别文件类型 (必须包含 char 或 weapon 数据)")
}

// ================= 卡池配置管理 =================

// deriveWeaponPool 根据限定角色池 ID（special_*）反推同期武器池并校验关联关系，
// 命中时返回武器池 ID 及已拉取的介绍页响应。
func deriveWeaponPool(charPoolID, charPoolName, serverID, lang string) (string, *model.PoolContentResponse, bool) {
	const specialPrefix = "special_"
	if !strings.HasPrefix(charPoolID, specialPrefix) {
		return "", nil, false
	}

	version := strings.TrimPrefix(charPoolID, specialPrefix)
	if version == "" {
		return "", nil, false
	}

	// 先试正确拼写，无响应再回退到官方历史上的错误拼写。
	for _, prefix := range []string{"weaponbox_", "weponbox_"} {
		weaponPoolID := prefix + version
		resp, err := api.FetchPoolContent(weaponPoolID, serverID, lang)
		if err != nil {
			logger.Log.Warn("Derived weapon pool not available",
				zap.String("char_pool_id", charPoolID),
				zap.String("derived_weapon_pool_id", weaponPoolID),
				zap.Error(err))
			continue
		}
		if resp.Data.Pool.LinkCharPoolName != charPoolName {
			logger.Log.Warn("Derived weapon pool does not match char pool",
				zap.String("char_pool_id", charPoolID),
				zap.String("char_pool_name", charPoolName),
				zap.String("derived_weapon_pool_id", weaponPoolID),
				zap.String("link_char_pool_name", resp.Data.Pool.LinkCharPoolName))
			continue
		}
		return weaponPoolID, resp, true
	}

	return "", nil, false
}

// buildWeaponConfig 将武器池介绍页响应转换为 PoolConfig。
func buildWeaponConfig(poolID string, resp *model.PoolContentResponse, currentTime string) model.PoolConfig {
	config := model.PoolConfig{
		PoolID:     poolID,
		PoolName:   resp.Data.Pool.PoolName,
		PoolType:   resp.Data.Pool.PoolType,
		Up6Name:    resp.Data.Pool.Up6Name,
		Up6Image:   resp.Data.Pool.Up6Image,
		Up6Banner:  resp.Data.Pool.Up6Banner,
		GachaType:  resp.Data.Pool.PoolGachaType,
		LastUpdate: currentTime,
	}
	for _, item := range resp.Data.Pool.All {
		if item.Rarity == 6 {
			config.Up6WeaponID = item.ID
			break
		}
	}
	return config
}

// UpdatePoolConfig 根据已发现的卡池 ID 增量拉取尚未缓存的角色池与武器池介绍页，
// 补全限定角色池关联的同期武器池，并清理接口返回不存在的失效池 ID。
func (a *App) UpdatePoolConfig() (string, error) {
	logger.Log.Info("Frontend requested: UpdatePoolConfig")

	discovered, err := storage.LoadDiscoveredPoolIDs()
	if err != nil {
		return "", fmt.Errorf("加载卡池ID列表失败: %v", err)
	}

	currentTime := time.Now().Format("2006-01-02 15:04:05")
	serverID := "1"
	lang := "zh-cn"

	// 已有介绍页的池不再重复拉取，仅请求新增卡池。
	var deadCharPoolIDs []string
	var deadWeaponPoolIDs []string
	knownPools := map[string]bool{} // 已落盘介绍页的池 ID 集合
	if existing, err := storage.LoadPoolConfig(); err == nil {
		for _, p := range existing.CharPools {
			if p.PoolID != "" {
				knownPools[p.PoolID] = true
			}
		}
		for _, p := range existing.WeaponPools {
			if p.PoolID != "" {
				knownPools[p.PoolID] = true
			}
		}
	}

	// --- 角色池处理 ---
	var charConfigs []model.PoolConfig
	for _, poolID := range discovered.CharPoolIDs {
		if poolID == "gachaPool_0" || poolID == "gachaPool_1" {
			continue
		}
		if knownPools[poolID] {
			continue
		}
		resp, err := api.FetchPoolContent(poolID, serverID, lang)
		if err != nil {
			logger.Log.Warn("Failed to fetch char pool content",
				zap.String("pool_id", poolID),
				zap.Error(err))
			if errors.Is(err, api.ErrPoolNotFound) {
				deadCharPoolIDs = append(deadCharPoolIDs, poolID)
			}
			continue
		}
		config := model.PoolConfig{
			PoolID:     poolID,
			PoolName:   resp.Data.Pool.PoolName,
			PoolType:   resp.Data.Pool.PoolType,
			Up6Name:    resp.Data.Pool.Up6Name,
			Up6Image:   resp.Data.Pool.Up6Image,
			Up6Banner:  resp.Data.Pool.Up6Banner,
			GachaType:  resp.Data.Pool.PoolGachaType,
			LastUpdate: currentTime,
		}
		if len(resp.Data.Pool.All) > 0 {
			for _, char := range resp.Data.Pool.All {
				if char.Rarity == 6 {
					config.Up6CharID = char.ID
					break
				}
			}
		}
		charConfigs = append(charConfigs, config)
		time.Sleep(200 * time.Millisecond)
	}

	// --- 武器池处理 ---
	var weaponConfigs []model.PoolConfig
	for _, poolID := range discovered.WeaponPoolIDs {
		if knownPools[poolID] {
			continue
		}
		resp, err := api.FetchPoolContent(poolID, serverID, lang)
		if err != nil {
			logger.Log.Warn("Failed to fetch weapon pool content",
				zap.String("pool_id", poolID),
				zap.Error(err))
			if errors.Is(err, api.ErrPoolNotFound) {
				deadWeaponPoolIDs = append(deadWeaponPoolIDs, poolID)
			}
			continue
		}
		config := model.PoolConfig{
			PoolID:     poolID,
			PoolName:   resp.Data.Pool.PoolName,
			PoolType:   resp.Data.Pool.PoolType,
			Up6Name:    resp.Data.Pool.Up6Name,
			Up6Image:   resp.Data.Pool.Up6Image,
			Up6Banner:  resp.Data.Pool.Up6Banner,
			GachaType:  resp.Data.Pool.PoolGachaType,
			LastUpdate: currentTime,
		}
		if len(resp.Data.Pool.All) > 0 {
			for _, item := range resp.Data.Pool.All {
				if item.Rarity == 6 {
					config.Up6WeaponID = item.ID
					break
				}
			}
		}
		weaponConfigs = append(weaponConfigs, config)
		time.Sleep(200 * time.Millisecond)
	}

	// 从新拉取的限定角色池反推同期武器池，避免玩家未抽过武器池时缺失对应配置。
	derivedWeaponCount := 0
	var derivedWeaponPoolIDs []string
	for _, charPool := range charConfigs {
		weaponPoolID, resp, ok := deriveWeaponPool(charPool.PoolID, charPool.PoolName, serverID, lang)
		if !ok {
			continue
		}
		// 推导成功即视为已发现，补进发现列表，使后续增量同步能找到它。
		derivedWeaponPoolIDs = append(derivedWeaponPoolIDs, weaponPoolID)
		if knownPools[weaponPoolID] {
			continue
		}
		weaponConfigs = append(weaponConfigs, buildWeaponConfig(weaponPoolID, resp, currentTime))
		derivedWeaponCount++
		logger.Log.Info("Derived weapon pool config from char pool",
			zap.String("char_pool_id", charPool.PoolID),
			zap.String("weapon_pool_id", weaponPoolID))
		time.Sleep(200 * time.Millisecond)
	}

	// 放在循环后统一写盘而非循环内，避免边遍历边修改文件导致不一致。
	if len(deadCharPoolIDs) > 0 {
		if err := storage.RemoveDiscoveredPoolIDs(deadCharPoolIDs, false); err != nil {
			logger.Log.Error("Failed to remove dead char pool IDs", zap.Error(err))
		}
	}
	if len(deadWeaponPoolIDs) > 0 {
		if err := storage.RemoveDiscoveredPoolIDs(deadWeaponPoolIDs, true); err != nil {
			logger.Log.Error("Failed to remove dead weapon pool IDs", zap.Error(err))
		}
	}
	// RemoveDiscoveredPoolIDs 已剔除失效池，再将推导出的有效武器池合并回发现列表。
	if len(derivedWeaponPoolIDs) > 0 {
		if err := storage.SaveDiscoveredPoolIDs(derivedWeaponPoolIDs, true); err != nil {
			logger.Log.Error("Failed to save derived weapon pool IDs", zap.Error(err))
		}
	}

	if len(charConfigs) == 0 && len(weaponConfigs) == 0 {
		// 池配置已在本地，直接视为无变动返回，避免把正常增量同步误报为错误。
		logger.Log.Info("No new pool content fetched (all pools already known)",
			zap.Int("char_pools", len(charConfigs)),
			zap.Int("weapon_pools", len(weaponConfigs)))
		return "卡池配置无变动 / Pool config unchanged", nil
	}

	configList := model.PoolConfigList{
		CharPools:   charConfigs,
		WeaponPools: weaponConfigs,
		LastUpdate:  currentTime,
	}

	msg, err := storage.SavePoolConfig(configList, false)
	if err != nil {
		logger.Log.Error("Failed to save char pool config", zap.Error(err))
		return "", err
	}

	msg2, err := storage.SavePoolConfig(configList, true)
	if err != nil {
		logger.Log.Error("Failed to save weapon pool config", zap.Error(err))
		return "", err
	}

	finalMsg := msg
	if msg2 != "卡池配置无变动 / Pool config unchanged" {
		if finalMsg == "卡池配置无变动 / Pool config unchanged" {
			finalMsg = msg2
		} else {
			finalMsg += "；" + msg2
		}
	}
	if derivedWeaponCount > 0 {
		finalMsg += fmt.Sprintf("（自动补全 %d 个关联武器池）", derivedWeaponCount)
	}

	logger.Log.Info("Pool config updated successfully",
		zap.Int("char_pools", len(charConfigs)),
		zap.Int("weapon_pools", len(weaponConfigs)))

	return finalMsg, nil
}

// GetPoolConfig 读取本地已保存的角色池与武器池配置列表。
func (a *App) GetPoolConfig() (*model.PoolConfigList, error) {
	logger.Log.Info("Frontend requested: GetPoolConfig")
	config, err := storage.LoadPoolConfig()
	if err != nil {
		logger.Log.Error("Failed to load pool config", zap.Error(err))
		return nil, err
	}
	return config, nil
}

// ================= 元数据与更新检测 =================

// GetMetadataStatus 返回当前 Metadata 版本、来源（local/bundled）及可用镜像源列表。
func (a *App) GetMetadataStatus() metadata.MetadataStatus {
	if a.metaMgr == nil {
		return metadata.MetadataStatus{Source: "none", Sources: metadata.DefaultSources()}
	}
	return a.metaMgr.GetStatus()
}

// GetEndFieldMetadataIndex 返回融合 ArkMetaData 与本地官方 pool_config 的轻量化资源索引。
func (a *App) GetEndFieldMetadataIndex() (*metadata.EndFieldMetadataIndex, error) {
	if a.metaMgr == nil {
		return nil, fmt.Errorf("metadata manager not initialized")
	}
	poolCfg, err := storage.LoadPoolConfig()
	if err != nil {
		logger.Log.Warn("Failed to load pool config while building metadata index", zap.Error(err))
	}
	return a.metaMgr.BuildEndFieldIndex(poolCfg), nil
}

// SyncMetadata 从远程镜像增量更新 EndField Metadata 至 userdata/metadata/，
// 支持通过 customBaseURL 指定优先镜像源，并通过 Wails 事件实时推送同步进度。
func (a *App) SyncMetadata(customBaseURL string) (*metadata.SyncResult, error) {
	logger.Log.Info("Frontend requested: SyncMetadata", zap.String("custom_base_url", customBaseURL))
	if a.metaMgr == nil {
		return nil, fmt.Errorf("metadata manager not initialized")
	}
	ctx := a.startCancellableOperation()
	defer a.clearCancelFunc()

	res, err := a.metaMgr.SyncEndField(ctx, customBaseURL, func(p metadata.SyncProgress) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "metadata-sync-progress", p)
		}
	})
	if err != nil {
		logger.Log.Error("Metadata sync failed", zap.Error(err))
		return nil, err
	}
	logger.Log.Info("Metadata synced",
		zap.String("source", res.SourceName),
		zap.String("version", res.PackageVersion),
		zap.Int("downloaded", res.Downloaded),
		zap.Int("skipped", res.Skipped),
	)
	return res, nil
}

// SyncMetadataAuto 在 Loading 阶段后台自动增量同步缺失或更新的元数据与素材图片。
// 内部使用独立上下文并带超时保护，同步失败不阻断主流程。
func (a *App) SyncMetadataAuto() (*metadata.SyncResult, error) {
	logger.Log.Info("Frontend requested: SyncMetadataAuto")
	if a.metaMgr == nil {
		return nil, fmt.Errorf("metadata manager not initialized")
	}

	res, err := a.metaMgr.SyncEndFieldAuto(context.Background(), func(p metadata.SyncProgress) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "metadata-sync-progress", p)
		}
	})
	if err != nil {
		logger.Log.Warn("Auto metadata sync failed (non-fatal)", zap.Error(err))
		return nil, err
	}
	logger.Log.Info("Auto metadata sync completed",
		zap.String("source", res.SourceName),
		zap.String("version", res.PackageVersion),
		zap.Int("downloaded", res.Downloaded),
		zap.Int("skipped", res.Skipped),
	)
	return res, nil
}

// CheckUpdate 检查远端是否有新版本发布；版本号缺失或检测失败时 HasUpdate 为 false。
func (a *App) CheckUpdate() model.UpdateInfo {
	info := model.UpdateInfo{CurrentVersion: appVersion}
	if appVersion == "" {
		return info
	}
	result := update.Check(appVersion)
	info.LatestVersion = result.LatestVersion
	info.ReleaseURL = result.ReleaseURL
	info.HasUpdate = result.HasUpdate
	return info
}

// ================= 数据分组辅助 =================

// groupByPoolName 将抽卡记录列表按卡池分组。
// 复刻池同名但分多期（poolVersion），各期保底机制独立，故在 key 后追加 "#期数" 以示区分；
// 普通池无 poolVersion 时保持原卡池名。
func groupByPoolName[T model.GachaItem](data []T) map[string][]T {
	grouped := make(map[string][]T)
	for _, item := range data {
		key := item.GetPoolName()
		if v := item.GetPoolVersion(); v > 0 {
			key = fmt.Sprintf("%s#%d", key, v)
		}
		grouped[key] = append(grouped[key], item)
	}
	return grouped
}

// ================= 系统托盘 =================

//go:embed frontend/src/assets/icons/home.ico
var homeIcon []byte

//go:embed frontend/src/assets/icons/show.ico
var showIcon []byte

//go:embed frontend/src/assets/icons/hide.ico
var hideIcon []byte

//go:embed frontend/src/assets/icons/reload.ico
var reloadIcon []byte

//go:embed frontend/src/assets/icons/quit.ico
var quitIcon []byte

// appSystray 在独立协程中启动系统托盘事件循环，并锁定 OS 线程以满足底层 GUI 消息循环要求。
func (a *App) appSystray() {
	go func() {
		runtimeOs.LockOSThread()
		defer runtimeOs.UnlockOSThread()
		systray.Run(a.onReady, a.onExit)
	}()
}

func (a *App) onReady() {
	systray.SetIcon(homeIcon)
	systray.SetTitle("EndField Gacha History")
	systray.SetTooltip("EndField Gacha History")

	systray.SetOnClick(func(menu systray.IMenu) {
		wailsRuntime.Show(a.ctx)
	})

	showMenu := systray.AddMenuItem("显示", "Show the gacha app")
	showMenu.SetIcon(showIcon)
	showMenu.Click(func() {
		go wailsRuntime.Show(a.ctx)
	})

	hideMenu := systray.AddMenuItem("隐藏", "Hide the gacha app")
	hideMenu.SetIcon(hideIcon)
	hideMenu.Click(func() {
		go wailsRuntime.Hide(a.ctx)
	})

	reloadMenu := systray.AddMenuItem("重置", "Reload the gacha app")
	reloadMenu.SetIcon(reloadIcon)
	reloadMenu.Click(func() {
		go a.ReloadFrontend()
	})

	quitMenu := systray.AddMenuItem("退出", "Quit the gacha app")
	quitMenu.SetIcon(quitIcon)
	quitMenu.Click(func() {
		a.onExit()
	})
}

func (a *App) onExit() {
	systray.Quit()
	wailsRuntime.Quit(a.ctx)
}
