package main

// #region 前端调试日志绑定

const (
	// maxFrontendLogLength 单条前端日志最大长度（防止异常刷屏撑大日志文件）
	maxFrontendLogLength = 4000
)

// ReportFrontendLog 接收前端启动里程碑、JS 异常与渲染崩溃日志，追加到程序同目录 monster-debug.log
func (a *App) ReportFrontendLog(level string, message string) {
	if len(message) > maxFrontendLogLength {
		message = message[:maxFrontendLogLength] + "...(truncated)"
	}
	logStartup("[前端][%s] %s", level, message)
}

// GetDebugLogPath 返回调试日志文件的完整路径（供前端错误兜底页展示）
func (a *App) GetDebugLogPath() string {
	return getStartupLogPath()
}

// #endregion
