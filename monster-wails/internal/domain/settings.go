package domain

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"monster-wails/internal/types"
)

// #region 设置默认值与校验

const (
	// hotkeySeparator 快捷键组合分隔符
	hotkeySeparator = "+"
	// DefaultNotifyDurationMs 默认通知横幅自动收起时长（毫秒）
	DefaultNotifyDurationMs = 800
	// MinNotifyDurationMs 通知横幅自动收起最短时长（毫秒）
	MinNotifyDurationMs = 100
	// MaxNotifyDurationMs 通知横幅自动收起最长时长（毫秒）
	MaxNotifyDurationMs = 10000
)

// hotkeyModifierSet 合法修饰键集合
var hotkeyModifierSet = map[string]struct{}{
	"Ctrl": {}, "Alt": {}, "Shift": {}, "Meta": {},
}

// ErrHotkeyDuplicate 多个动作绑定了相同快捷键
var ErrHotkeyDuplicate = errors.New("快捷键被多个动作占用")

// ErrHotkeyInvalid 快捷键格式非法
var ErrHotkeyInvalid = errors.New("快捷键格式非法")

// ErrNotifyDurationInvalid 通知显示时长超出合法范围
var ErrNotifyDurationInvalid = fmt.Errorf("通知显示时长需在 %d~%d 毫秒之间", MinNotifyDurationMs, MaxNotifyDurationMs)

// ErrCloseActionInvalid 关闭按钮行为非法
var ErrCloseActionInvalid = errors.New("关闭按钮行为仅支持 tray（隐藏至托盘）或 quit（直接关闭）")

// DefaultSettings 返回默认设置（开始/暂停/结束默认 Ctrl+F1/F2/F3，重置/切换本世界/切换主窗口默认不绑定，通知全开，通知时长 800ms）
func DefaultSettings() types.Settings {
	return types.Settings{
		Hotkeys: map[types.HotkeyAction]types.HotkeyBinding{
			types.HotkeyActionTimerStart:       "Ctrl+F1",
			types.HotkeyActionTimerPauseResume: "Ctrl+F2",
			types.HotkeyActionTimerStop:        "Ctrl+F3",
			types.HotkeyActionTimerReset:       "",
			types.HotkeyActionToggleWorld:      "",
			types.HotkeyActionToggleMainWindow: "",
		},
		NotifyOnHotkey:                   true,
		NotifyOnTimerEnd:                 true,
		NotifyOnLimitReached:             true,
		NotifyDurationMs:                 DefaultNotifyDurationMs,
		CloseAction:                      types.CloseActionTray,
		RememberCloseAction:              false,
		AutoCheckUpdate:                  true,
		FloatingMode:                     false,
		FloatingCaptureMirror:            false,
		FloatingCaptureMirrorGreenScreen: false,
		FloatingX:                        -1,
		FloatingY:                        -1,
	}
}

// NormalizeHotkey 规范化快捷键字符串：修饰键按 Ctrl/Alt/Shift/Meta 排序，主键大写
func NormalizeHotkey(binding types.HotkeyBinding) (types.HotkeyBinding, error) {
	parts := strings.Split(string(binding), hotkeySeparator)
	if len(parts) < 2 {
		return "", fmt.Errorf("%w：至少需要修饰键与主键", ErrHotkeyInvalid)
	}
	mainKey := strings.ToUpper(strings.TrimSpace(parts[len(parts)-1]))
	if !isHotkeyMainKey(mainKey) {
		return "", fmt.Errorf("%w：主键仅支持 F1-F12、0-9、A-Z", ErrHotkeyInvalid)
	}
	modifiers := map[string]struct{}{}
	for _, item := range parts[:len(parts)-1] {
		modifier := strings.TrimSpace(item)
		if modifier == "" {
			continue
		}
		// 修饰键大小写归一化（alt/ALT → Alt）
		modifier = strings.ToUpper(modifier[:1]) + strings.ToLower(modifier[1:])
		if _, ok := hotkeyModifierSet[modifier]; !ok {
			return "", fmt.Errorf("%w：修饰键仅支持 Ctrl/Alt/Shift/Meta", ErrHotkeyInvalid)
		}
		modifiers[modifier] = struct{}{}
	}
	if len(modifiers) == 0 {
		return "", fmt.Errorf("%w：至少需要一个修饰键", ErrHotkeyInvalid)
	}
	ordered := make([]string, 0, len(modifiers))
	for _, name := range []string{"Ctrl", "Alt", "Shift", "Meta"} {
		if _, ok := modifiers[name]; ok {
			ordered = append(ordered, name)
		}
	}
	return types.HotkeyBinding(strings.Join(append(ordered, mainKey), hotkeySeparator)), nil
}

// isHotkeyMainKey 主键合法性：F1-F12、0-9、A-Z
func isHotkeyMainKey(key string) bool {
	if len(key) == 1 {
		return (key[0] >= '0' && key[0] <= '9') || (key[0] >= 'A' && key[0] <= 'Z')
	}
	if len(key) == 2 && key[0] == 'F' && key[1] >= '1' && key[1] <= '9' {
		return true
	}
	if len(key) == 3 && key[0] == 'F' && key[1] == '1' && key[2] >= '0' && key[2] <= '2' {
		return true
	}
	return false
}

// MergeSettings 将已持久化的设置合并到默认值上（缺失动作回退默认绑定，其余字段以存储为准）
func MergeSettings(stored types.Settings) types.Settings {
	merged := DefaultSettings()
	if stored.Hotkeys == nil {
		stored.Hotkeys = map[types.HotkeyAction]types.HotkeyBinding{}
	}
	for action, binding := range stored.Hotkeys {
		merged.Hotkeys[action] = binding
	}
	merged.NotifyOnHotkey = stored.NotifyOnHotkey
	merged.NotifyOnTimerEnd = stored.NotifyOnTimerEnd
	merged.NotifyOnLimitReached = stored.NotifyOnLimitReached
	if stored.NotifyDurationMs > 0 {
		merged.NotifyDurationMs = stored.NotifyDurationMs
	}
	if stored.CloseAction == types.CloseActionTray || stored.CloseAction == types.CloseActionQuit {
		merged.CloseAction = stored.CloseAction
	}
	merged.RememberCloseAction = stored.RememberCloseAction
	merged.AutoCheckUpdate = stored.AutoCheckUpdate
	merged.IgnoredUpdateVersion = strings.TrimSpace(stored.IgnoredUpdateVersion)
	merged.FloatingMode = stored.FloatingMode
	merged.FloatingClickThrough = stored.FloatingClickThrough
	merged.FloatingCaptureMirror = stored.FloatingCaptureMirror
	merged.FloatingCaptureMirrorGreenScreen = stored.FloatingCaptureMirrorGreenScreen
	merged.FloatingX = stored.FloatingX
	merged.FloatingY = stored.FloatingY
	// 兼容旧版配置：非 (-1, -1) 的历史坐标（含副屏负坐标）视为已记录位置
	merged.HasFloatingPosition = stored.HasFloatingPosition || stored.FloatingX != -1 || stored.FloatingY != -1
	merged.FloatingResetAt = stored.FloatingResetAt
	return merged
}

// ValidateSettings 校验设置：通知时长范围 + 快捷键格式规范化 + 非空绑定查重
func ValidateSettings(settings types.Settings) (types.Settings, error) {
	if settings.NotifyDurationMs < MinNotifyDurationMs || settings.NotifyDurationMs > MaxNotifyDurationMs {
		return types.Settings{}, ErrNotifyDurationInvalid
	}
	if settings.CloseAction == "" {
		settings.CloseAction = types.CloseActionTray
	}
	if settings.CloseAction != types.CloseActionTray && settings.CloseAction != types.CloseActionQuit {
		return types.Settings{}, ErrCloseActionInvalid
	}
	seen := map[types.HotkeyBinding]types.HotkeyAction{}
	normalized := map[types.HotkeyAction]types.HotkeyBinding{}
	actions := make([]string, 0, len(settings.Hotkeys))
	for action := range settings.Hotkeys {
		actions = append(actions, string(action))
	}
	sort.Strings(actions)
	for _, actionName := range actions {
		action := types.HotkeyAction(actionName)
		binding := settings.Hotkeys[action]
		if binding == "" {
			normalized[action] = ""
			continue
		}
		norm, err := NormalizeHotkey(binding)
		if err != nil {
			return types.Settings{}, err
		}
		if owner, exists := seen[norm]; exists {
			return types.Settings{}, fmt.Errorf("%w：%s 与 %s 同为 %s", ErrHotkeyDuplicate, owner, action, norm)
		}
		seen[norm] = action
		normalized[action] = norm
	}
	settings.Hotkeys = normalized
	return settings, nil
}

// #endregion
