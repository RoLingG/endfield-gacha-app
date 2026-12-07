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

// Embed only lightweight JSON metadata indexes (~350 KB) so the binary stays lean;
// image assets are automatically incrementally synced to userdata/metadata/ during Loading.
//go:embed metadata/manifest.json metadata/endfield/data
var bundledMetadata embed.FS

func main() {
	// Init logger
	logger.InitLogger()
	// When program exit, log will save on the disk
	defer logger.Sync()

	// Init layered metadata manager (userdata/metadata overrides bundled metadata/)
	userMetaDir := ""
	if dataDir, err := storage.GetStorageDir(); err == nil {
		userMetaDir = filepath.Join(dataDir, metadata.UserMetadataDirName)
	} else {
		logger.Log.Warn("Failed to resolve userdata dir for metadata, using bundled fallback only", zap.Error(err))
	}
	metaMgr := metadata.NewManager(userMetaDir, bundledMetadata, "metadata")

	// Create an instance of the app structure
	app := NewApp(metaMgr)

	// Create application with options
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
