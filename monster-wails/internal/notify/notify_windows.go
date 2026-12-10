//go:build windows

package notify

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"git.sr.ht/~jackmordaunt/go-toast/v2"
	"git.sr.ht/~jackmordaunt/go-toast/v2/tmpl"
)

// #region 嵌入资源与注册状态

const (
	// iconFileName 释放到配置目录的通知图标文件名
	iconFileName = "appicon.png"
	// configDirName 应用配置目录名
	configDirName = "monster"
)

//go:embed appicon.png
var appIconPNG []byte

var (
	// pushMu 串行化注册与推送，避免并发通知重复初始化或抢占 COM
	pushMu sync.Mutex
	// registered 标记当前进程是否已完成快捷方式初始化
	registered bool
	// cachedIconURL 缓存通知图标 file URI
	cachedIconURL string
)

// #endregion

// #region Windows Toast 初始化与推送

// notifyPlatform Windows：首次推送前通过 COM 注册开始菜单快捷方式 AUMID，再经进程内 WinRT COM 推送 toast 并按 duration 自动收起
func notifyPlatform(title string, message string, duration time.Duration) error {
	pushMu.Lock()
	defer pushMu.Unlock()
	if !registered {
		iconURL, err := ensureToastRegistered()
		if err != nil {
			return err
		}
		cachedIconURL = iconURL
		registered = true
	}
	notification := toast.Notification{
		ActivationType: toast.Foreground,
		Duration:       toast.Short,
		Audio:          toast.Default,
		Title:          title,
		Body:           message,
		Icon:           cachedIconURL,
	}
	var xmlBuf bytes.Buffer
	if err := tmpl.XMLTemplate.Execute(&xmlBuf, notification); err != nil {
		return fmt.Errorf("构建通知 XML 失败: %w", err)
	}
	if err := showToastAndAutoHide(xmlBuf.String(), duration); err != nil {
		return fmt.Errorf("WinRT 推送失败: %w", err)
	}
	logf("notify: toast shown and hidden (%dms, title=%q)", duration.Milliseconds(), title)
	return nil
}

// ensureToastRegistered 确保开始菜单快捷方式（含 AUMID）就绪，并释放通知图标
func ensureToastRegistered() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("获取程序路径失败: %w", err)
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("获取用户配置目录失败: %w", err)
	}
	lnkPath := shortcutPath(configDir)
	if err := ensureAppShortcut(lnkPath, exePath); err != nil {
		return "", err
	}
	clearLegacyActivator()
	logf("notify: shortcut verified (%s)", lnkPath)
	return ensureNotificationIcon(configDir)
}

// ensureNotificationIcon 将嵌入图标释放到配置目录（内容一致时跳过写盘）
func ensureNotificationIcon(configDir string) (string, error) {
	if len(appIconPNG) == 0 {
		return "", nil
	}
	iconDir := filepath.Join(configDir, configDirName)
	if err := os.MkdirAll(iconDir, 0o700); err != nil {
		return "", fmt.Errorf("创建图标目录失败: %w", err)
	}
	iconPath := filepath.Join(iconDir, iconFileName)
	existing, err := os.ReadFile(iconPath)
	if err == nil && string(existing) == string(appIconPNG) {
		return buildIconFileURL(iconPath), nil
	}
	if err := os.WriteFile(iconPath, appIconPNG, 0o600); err != nil {
		return "", fmt.Errorf("释放通知图标失败: %w", err)
	}
	return buildIconFileURL(iconPath), nil
}

// #endregion
