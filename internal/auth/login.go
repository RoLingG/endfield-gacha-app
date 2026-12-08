package auth

import (
	"Go_Arknights_Gacha_App/internal/logger"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
)

// OpenLoginWindow 将内嵌的登录辅助程序释放到可执行文件同级目录并作为子进程启动，
// 阻塞等待用户完成登录，最后从子进程标准输出读取并返回临时登录 Token。
// 若目标文件因被占用无法覆写但磁盘上已存在，则直接复用现有可执行文件继续启动。
func OpenLoginWindow() (string, error) {
	logger.Log.Info("Prepare to launch embedded login helper process...")

	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	baseDir := filepath.Dir(exePath)
	helperPath := filepath.Join(baseDir, helperName)

	logger.Log.Info(fmt.Sprintf("Target helper path: %s", helperPath))

	// 将内嵌辅助程序释放到本地以避免依赖外置可执行文件；
	// 若因文件被占用（如 Windows 上残留进程锁定）导致覆写失败，但磁盘上已存在旧文件，则允许直接复用。
	err = os.WriteFile(helperPath, loginHelperBinary, 0755)
	if err != nil {
		if _, statErr := os.Stat(helperPath); statErr == nil {
			logger.Log.Warn("Login helper file is locked (busy), skipping extraction and using existing file.", zap.Error(err))
		} else {
			logger.Log.Error("Failed to extract helper and file does not exist", zap.Error(err))
			return "", fmt.Errorf("无法释放登录组件: %v", err)
		}
	} else {
		logger.Log.Info("Login helper extracted/updated successfully.")
	}

	cmd := exec.Command(helperPath)
	applyNoWindowAttr(cmd)

	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	logger.Log.Info("Starting helper process...")

	if err := cmd.Run(); err != nil {
		stderrText := strings.TrimSpace(stderr.String())
		if stderrText != "" {
			logger.Log.Error("Login helper exited with error", zap.Error(err), zap.String("stderr", stderrText))
			return "", fmt.Errorf("登录组件执行失败: %v: %s", err, stderrText)
		}
		logger.Log.Error("Login helper exited with error", zap.Error(err))
		return "", fmt.Errorf("登录组件执行失败: %v", err)
	}

	token := strings.TrimSpace(stdout.String())
	if token == "" {
		stderrText := strings.TrimSpace(stderr.String())
		if stderrText != "" {
			return "", fmt.Errorf("未获取到 Token，登录组件输出错误信息: %s", stderrText)
		}
		return "", fmt.Errorf("未检测到 Token（窗口被关闭、未完成登录或登录组件未输出有效结果）")
	}

	logger.Log.Info("Successfully captured token.")
	return token, nil
}
