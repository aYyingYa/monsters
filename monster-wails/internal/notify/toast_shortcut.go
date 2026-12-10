package notify

import (
	"path/filepath"
	"strings"
)

// #region Windows Toast 快捷方式元数据（纯逻辑，跨平台可测）

const (
	// shortcutFileName 开始菜单快捷方式文件名
	shortcutFileName = AppDisplayName + ".lnk"
	// startMenuProgramsRelative 当前用户开始菜单程序目录相对路径
	startMenuProgramsRelative = `Microsoft\Windows\Start Menu\Programs`
)

// shortcutPath 拼接当前用户开始菜单下的快捷方式完整路径
func shortcutPath(configDir string) string {
	return filepath.Join(configDir, startMenuProgramsRelative, shortcutFileName)
}

// normalizeWinPath 归一化 Windows 路径用于比较（统一分隔符、去尾部反斜杠、忽略大小写）
func normalizeWinPath(path string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(path), "/", `\`)
	normalized = strings.TrimRight(normalized, `\`)
	return strings.ToLower(normalized)
}

// needsShortcutRepair 判断开始菜单快捷方式是否需要创建或修复（AUMID 缺失或目标程序不一致时必须重建）
func needsShortcutRepair(existingTarget, existingAppID, wantExe, wantAppID string) bool {
	if existingAppID != wantAppID {
		return true
	}
	return normalizeWinPath(existingTarget) != normalizeWinPath(wantExe)
}

// buildIconFileURL 将本地图标绝对路径转换为 Toast XML 可识别的 file URI
func buildIconFileURL(iconPath string) string {
	slashed := filepath.ToSlash(iconPath)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return "file://" + slashed
}

// #endregion
