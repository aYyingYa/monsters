package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"
)

// #region 启动诊断日志（仅记录启动里程碑与错误，定位 Windows 启动卡点）

const (
	// startupLogFileName 启动日志文件名（位于用户配置目录 monster 下）
	startupLogFileName = "startup.log"
	// startupLogFilePerm 启动日志文件权限
	startupLogFilePerm = 0o600
)

var (
	// startupLogMu 日志写入互斥锁
	startupLogMu sync.Mutex
	// startupLogFile 启动日志文件句柄
	startupLogFile *os.File
)

// initStartupLog 初始化启动日志（主进程覆盖写，浮窗进程追加写；失败静默不影响启动）
func initStartupLog(floatingOnly bool) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	dir := filepath.Join(configDir, "monster")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if floatingOnly {
		flag = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	}
	file, err := os.OpenFile(filepath.Join(dir, startupLogFileName), flag, startupLogFilePerm)
	if err != nil {
		return
	}
	startupLogMu.Lock()
	startupLogFile = file
	startupLogMu.Unlock()
	// 捕获所有 goroutine 的未处理 panic / 致命错误，以及 log.Fatal 输出（os.Exit 不触发 recover）
	_ = debug.SetCrashOutput(file, debug.CrashOptions{})
	log.SetOutput(io.MultiWriter(os.Stderr, file))
	logStartup("process start (pid=%d, floating=%v, args=%v)", os.Getpid(), floatingOnly, os.Args[1:])
}

// logStartup 追加一条带时间戳的启动日志
func logStartup(format string, args ...interface{}) {
	startupLogMu.Lock()
	defer startupLogMu.Unlock()
	if startupLogFile == nil {
		return
	}
	line := fmt.Sprintf("%s %s\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
	_, _ = startupLogFile.WriteString(line)
}

// logStartupPanic 捕获启动阶段 panic 并写入日志
func logStartupPanic() {
	if recovered := recover(); recovered != nil {
		logStartup("PANIC: %v\n%s", recovered, debug.Stack())
	}
}

// #endregion
