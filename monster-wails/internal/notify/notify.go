// Package notify 提供跨平台系统通知：macOS 走 osascript（纯 Go），Windows 走 WinRT toast 通知。
// 通知仅用于桌面端反馈（快捷键操作 / 计时结束 / 达到上限）。
package notify

import (
	"strings"
	"sync"
	"time"
)

// #region 常量与日志回调

const (
	// AppID Windows toast 应用标识（反向域名格式，需与开始菜单快捷方式的 System.AppUserModel.ID 一致）
	AppID = "com.wails.monster-wails"
	// AppDisplayName 应用显示名（开始菜单快捷方式与通知展示名称）
	AppDisplayName = "Monster 怪物计数器"
)

var (
	// loggerMu 日志回调读写互斥锁
	loggerMu sync.RWMutex
	// logHandler 通知诊断日志回调（由 main 注入 startup.log，避免包反向依赖）
	logHandler func(format string, args ...interface{})
)

// SetLogger 注册通知诊断日志回调（记录注册里程碑与失败原因）
func SetLogger(handler func(format string, args ...interface{})) {
	loggerMu.Lock()
	defer loggerMu.Unlock()
	logHandler = handler
}

// logf 输出通知诊断日志（未注册回调时静默忽略）
func logf(format string, args ...interface{}) {
	loggerMu.RLock()
	handler := logHandler
	loggerMu.RUnlock()
	if handler != nil {
		handler(format, args...)
	}
}

// #endregion

// #region 通知发送与 XML 转义

// Notify 发送系统通知（durationMs 为横幅自动收起时长，<=0 表示不自动收起；内部异步执行）
func Notify(title string, message string, durationMs int) {
	duration := time.Duration(durationMs) * time.Millisecond
	go func() {
		if err := notifyPlatform(escapeCDATA(title), escapeCDATA(message), duration); err != nil {
			logf("notify err (title=%q): %v", title, err)
		}
	}()
}

// escapeCDATA 转义文本中可能提前闭合 CDATA 的序列，防止破坏 Toast XML 结构
func escapeCDATA(text string) string {
	return strings.ReplaceAll(text, "]]>", "]]]]><![CDATA[>")
}

// #endregion
