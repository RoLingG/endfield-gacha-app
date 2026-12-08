package logger

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Log 为全局共享的 zap 日志实例，调用前需先通过 InitLogger 完成初始化。
var Log *zap.Logger

// InitLogger 初始化全局日志记录器 Log，并记录传入的应用版本号（为空时回退为 "dev"）。
// 日志同时以 JSON 格式写入可执行文件同级 userdata/logs/endfield_gacha.log（启用 lumberjack 轮转压缩），
// 并以彩色控制台格式输出至标准输出；默认日志级别为 Info。
func InitLogger(version string) {
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	logDir := filepath.Join(exeDir, "userdata", "logs")
	_ = os.MkdirAll(logDir, 0755)

	logFile := filepath.Join(logDir, "endfield_gacha.log")

	rotator := &lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    5,
		MaxAge:     5,
		MaxBackups: 10,
		Compress:   true,
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.DateTime)
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	fileCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(rotator),
		zapcore.InfoLevel,
	)

	consoleConfig := encoderConfig
	consoleConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	consoleCore := zapcore.NewCore(
		zapcore.NewConsoleEncoder(consoleConfig),
		zapcore.AddSync(os.Stdout),
		zapcore.InfoLevel,
	)

	core := zapcore.NewTee(fileCore, consoleCore)
	Log = zap.New(core, zap.AddCaller())

	v := strings.TrimSpace(version)
	if v == "" {
		v = "dev"
	} else if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	Log.Info("Endfield Terminal System Startup", zap.String("version", v))
}

// Sync 刷新全局日志缓冲区以确保待写入日志落盘；若 Log 尚未初始化则安全跳过。
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
