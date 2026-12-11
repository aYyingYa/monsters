package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// #region 启动诊断日志（输出到程序同目录 monster-debug.log，便于直接排查黑屏与启动卡点）

const (
	// startupLogFileName 调试日志文件名（位于可执行文件同目录；macOS 位于 .app 同级目录）
	startupLogFileName = "monster-debug.log"
	// startupLogFilePerm 调试日志文件权限
	startupLogFilePerm = 0o600
	// maxStartupLogBytes 单个日志文件最大体积（超过 5MB 时截断重写，避免长期运行占满磁盘）
	maxStartupLogBytes = 5 << 20
)

var (
	// startupLogMu 日志写入互斥锁
	startupLogMu sync.Mutex
	// startupLogFile 调试日志文件句柄
	startupLogFile *os.File
	// startupLogPath 调试日志实际写入路径
	startupLogPath string
)

// resolveStartupLogDir 计算调试日志目录：优先可执行文件所在目录（macOS .app 取包外层目录）
func resolveStartupLogDir() string {
	exe, err := os.Executable()
	if err != nil {
		return os.TempDir()
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	dir := filepath.Dir(exe)
	// macOS .app/Contents/MacOS/bin 结构下写入 .app 会破坏签名，改写到 .app 同级目录
	if filepath.Base(dir) == "MacOS" && filepath.Base(filepath.Dir(dir)) == "Contents" {
		appDir := filepath.Dir(filepath.Dir(dir))
		if strings.HasSuffix(appDir, ".app") {
			return filepath.Dir(appDir)
		}
	}
	return dir
}

// openStartupLogFile 打开调试日志文件（优先程序同目录，无写权限时回退系统临时目录）
func openStartupLogFile() (*os.File, string) {
	logPath := filepath.Join(resolveStartupLogDir(), startupLogFileName)
	flag := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if info, err := os.Stat(logPath); err == nil && info.Size() > maxStartupLogBytes {
		flag = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	file, err := os.OpenFile(logPath, flag, startupLogFilePerm)
	if err == nil {
		return file, logPath
	}
	fallback := filepath.Join(os.TempDir(), startupLogFileName)
	file, err = os.OpenFile(fallback, flag, startupLogFilePerm)
	return file, fallback
}

// initStartupLog 初始化调试日志（追加写，主/浮窗进程按 PID 区分；失败静默不影响启动）
func initStartupLog(floatingOnly bool) {
	file, logPath := openStartupLogFile()
	if file == nil {
		return
	}
	startupLogMu.Lock()
	startupLogFile = file
	startupLogPath = logPath
	startupLogMu.Unlock()
	// 捕获所有 goroutine 的未处理 panic / 致命错误，以及 log.Fatal 输出（os.Exit 不触发 recover）
	_ = debug.SetCrashOutput(file, debug.CrashOptions{})
	log.SetOutput(io.MultiWriter(os.Stderr, file))
	logStartup("======== process start (pid=%d, floating=%v, version=%s, args=%v) ========",
		os.Getpid(), floatingOnly, appVersion, os.Args[1:])
	logStartup("debug log path: %s", logPath)
}

// getStartupLogPath 获取调试日志实际路径（未初始化时按规则推算）
func getStartupLogPath() string {
	startupLogMu.Lock()
	defer startupLogMu.Unlock()
	if startupLogPath != "" {
		return startupLogPath
	}
	return filepath.Join(resolveStartupLogDir(), startupLogFileName)
}

// logStartup 追加一条带时间戳与进程号的调试日志
func logStartup(format string, args ...interface{}) {
	startupLogMu.Lock()
	defer startupLogMu.Unlock()
	if startupLogFile == nil {
		return
	}
	line := fmt.Sprintf("%s [%d] %s\n",
		time.Now().Format("2006-01-02 15:04:05.000"), os.Getpid(), fmt.Sprintf(format, args...))
	_, _ = startupLogFile.WriteString(line)
}

// logStartupPanic 捕获启动阶段 panic 并写入日志
func logStartupPanic() {
	if recovered := recover(); recovered != nil {
		logStartup("PANIC: %v\n%s", recovered, debug.Stack())
	}
}

// #endregion
