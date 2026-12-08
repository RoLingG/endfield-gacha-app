package main

import (
	"Go_Arknights_Gacha_App/internal/logger"
	"Go_Arknights_Gacha_App/internal/metadata"
	"Go_Arknights_Gacha_App/internal/storage"
	"embed"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"go.uber.org/zap"
)

//go:embed all:frontend/dist
var assets embed.FS

// 仅内嵌轻量化 JSON 元数据索引（约 350 KB）、3 张赠礼道具图标（约 150 KB）、常驻/新手池共用横幅图（standard.png）
// 与 2 张常驻/新手池列表小图标（寻访凭证），在控制二进制体积的同时保证这些自定义资源完全离线可用；
// 其余干员、武器与卡池图片将在 Loading 阶段增量同步至 userdata/metadata/。
//
//go:embed metadata/manifest.json metadata/endfield/data metadata/endfield/images/gift metadata/endfield/images/character/pools/standard.png metadata/endfield/images/character/icon/ticketgacha_special_ten.png metadata/endfield/images/character/icon/ticketgacha_standard_single.png
var bundledMetadata embed.FS

func main() {
	logger.InitLogger(appVersion)
	defer logger.Sync()

	// 初始化分层元数据管理器：userdata/metadata 优先于内嵌的 bundledMetadata。
	userMetaDir := ""
	if dataDir, err := storage.GetStorageDir(); err == nil {
		userMetaDir = filepath.Join(dataDir, metadata.UserMetadataDirName)
	} else {
		logger.Log.Warn("Failed to resolve userdata dir for metadata, using bundled fallback only", zap.Error(err))
	}
	metaMgr := metadata.NewManager(userMetaDir, bundledMetadata, "metadata")

	app := NewApp(metaMgr)

	err := wails.Run(&options.App{
		Title:     "明日方舟终末地抽卡记录",
		Width:     1440,
		Height:    900,
		MinWidth:  1024,
		MinHeight: 768,
		Frameless: true,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: metaMgr.NewHTTPHandler(),
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		logger.Log.Fatal("Error during application run", zap.Error(err))
	}
}
