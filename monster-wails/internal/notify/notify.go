// Package notify 提供跨平台系统通知：macOS 走 osascript（纯 Go），Windows 走 toast 通知。
// 通知仅用于桌面端反馈（快捷键操作 / 计时结束 / 达到上限）。
package notify

// AppID 通知发送方标识（Windows toast 的应用 ID）
const AppID = "Monster 怪物计数器"

// Notify 发送系统通知（不支持平台静默忽略）
func Notify(title string, message string) {
	notifyPlatform(title, message)
}
