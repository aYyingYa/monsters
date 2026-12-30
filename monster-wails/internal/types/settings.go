package types

import "encoding/json"

// #region 设置模型

// HotkeyAction 全局快捷键动作标识
type HotkeyAction string

const (
	// HotkeyActionTimerStart 开始计时
	HotkeyActionTimerStart HotkeyAction = "timerStart"
	// HotkeyActionTimerPauseResume 暂停/继续计时
	HotkeyActionTimerPauseResume HotkeyAction = "timerPauseResume"
	// HotkeyActionTimerStop 结束并记录
	HotkeyActionTimerStop HotkeyAction = "timerStop"
	// HotkeyActionTimerReset 重置计时（归零并取消记录）
	HotkeyActionTimerReset HotkeyAction = "timerReset"
	// HotkeyActionToggleWorld 切换是否在本世界
	HotkeyActionToggleWorld HotkeyAction = "toggleWorld"
	// HotkeyActionToggleMainWindow 切换主窗口显示/隐藏（隐藏时缩小至托盘）
	HotkeyActionToggleMainWindow HotkeyAction = "toggleMainWindow"
)

// HotkeyBinding 快捷键绑定（空串表示未绑定）。
// 格式："Ctrl+Alt+F3"，修饰键 Ctrl/Alt/Shift/Meta 组合 + F1-F12 / 0-9 / A-Z
type HotkeyBinding string

// CloseAction 主窗口关闭按钮行为
type CloseAction string

const (
	// CloseActionTray 隐藏至系统托盘（浮窗、心跳与快捷键继续运行）
	CloseActionTray CloseAction = "tray"
	// CloseActionQuit 直接退出应用
	CloseActionQuit CloseAction = "quit"
)

// Settings 应用设置（settings.json 持久化）
type Settings struct {
	// Hotkeys 动作到快捷键的映射（缺失动作回退默认绑定）
	Hotkeys map[HotkeyAction]HotkeyBinding `json:"hotkeys"`
	// NotifyOnHotkey 快捷键操作时系统通知
	NotifyOnHotkey bool `json:"notifyOnHotkey"`
	// NotifyOnTimerEnd 计时结束（结束并记录成功）时系统通知
	NotifyOnTimerEnd bool `json:"notifyOnTimerEnd"`
	// NotifyOnLimitReached 达到数量上限时系统通知
	NotifyOnLimitReached bool `json:"notifyOnLimitReached"`
	// NotifyDurationMs 系统通知横幅自动收起时长（毫秒，Windows 生效）
	NotifyDurationMs int `json:"notifyDurationMs"`
	// CloseAction 主窗口关闭按钮行为（tray=隐藏至托盘，quit=直接退出）
	CloseAction CloseAction `json:"closeAction"`
	// RememberCloseAction 是否记住关闭按钮行为（false 时每次点击关闭按钮弹窗询问）
	RememberCloseAction bool `json:"rememberCloseAction"`
	// AutoCheckUpdate 启动应用时自动检查更新（旧版配置缺失该字段时默认开启）
	AutoCheckUpdate bool `json:"autoCheckUpdate"`
	// IgnoredUpdateVersion 启动自动检查时忽略的版本标签（如 v1.3.0；手动检查不受限）
	IgnoredUpdateVersion string `json:"ignoredUpdateVersion"`
	// FloatingMode 浮窗模式（独立无边框置顶子进程窗口）
	FloatingMode bool `json:"floatingMode"`
	// FloatingClickThrough 浮窗鼠标穿透（开启后浮窗不响应鼠标事件）
	FloatingClickThrough bool `json:"floatingClickThrough"`
	// FloatingCaptureMirror 是否生成采集专用离屏镜像窗口（供 GameCast 等 WGC 工具句柄采集，人眼不可见）
	FloatingCaptureMirror bool `json:"floatingCaptureMirror"`
	// FloatingCaptureMirrorGreenScreen 采集镜像是否使用纯绿 #00FF00 键色底（供精细绿幕抠图，默认 false 保持深底）
	FloatingCaptureMirrorGreenScreen bool `json:"floatingCaptureMirrorGreenScreen"`
	// FloatingX 浮窗窗口左上角 X 坐标（未设置时 -1 表示使用默认居中）
	FloatingX int `json:"floatingX"`
	// FloatingY 浮窗窗口左上角 Y 坐标（未设置时 -1 表示使用默认居中）
	FloatingY int `json:"floatingY"`
	// HasFloatingPosition 是否已记录浮窗位置（区分副屏负坐标与未设置）
	HasFloatingPosition bool `json:"hasFloatingPosition"`
	// FloatingResetAt 浮窗位置重置时间戳（浮窗进程据此重新居中）
	FloatingResetAt int64 `json:"floatingResetAt"`
}

// WindowModeInfo 窗口模式信息（前端启动时确定渲染形态）
type WindowModeInfo struct {
	// Floating 当前是否浮窗模式
	Floating bool `json:"floating"`
	// CaptureMirror 当前是否为采集专用离屏镜像窗口（前端据此渲染浮窗组件但使用纯色面板底）
	CaptureMirror bool `json:"captureMirror"`
	// CaptureMirrorGreenScreen 采集镜像当前是否使用纯绿键色底（前端据此叠加绿幕背景类）
	CaptureMirrorGreenScreen bool `json:"captureMirrorGreenScreen"`
	// Version 应用版本号
	Version string `json:"version"`
}

// UnmarshalJSON 反序列化设置：旧版 settings.json 缺少 autoCheckUpdate 字段时默认开启启动自动检查
func (s *Settings) UnmarshalJSON(data []byte) error {
	type settingsAlias Settings
	decoded := settingsAlias{AutoCheckUpdate: true}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*s = Settings(decoded)
	return nil
}

// #endregion
