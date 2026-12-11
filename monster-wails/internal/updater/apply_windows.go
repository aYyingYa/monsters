//go:build windows

package updater

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// #region Windows 自动替换与重启

const (
	// processDetachFlags DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP
	processDetachFlags = 0x00000008 | 0x00000200
	// windowsApplyScript Windows 替换重启批处理（等待主进程退出后覆盖 exe 并重启）
	windowsApplyScript = `@echo off
setlocal enabledelayedexpansion
set "TARGET=%~1"
set "SOURCE=%~2"
set "APP_PID=%~3"
set "RETRY=0"
:wait_exit
tasklist /FI "PID eq %APP_PID%" /NH | findstr /R /C:" %APP_PID% " >nul
if not errorlevel 1 (
  set /a RETRY+=1
  if !RETRY! GEQ 60 goto copy_now
  timeout /t 1 /nobreak >nul
  goto wait_exit
)
:copy_now
copy /Y "%SOURCE%" "%TARGET%" >nul
if errorlevel 1 (
  start "" "%TARGET%"
  exit /b 1
)
start "" "%TARGET%"
del "%~f0" >nul 2>&1
`
)

// CanAutoApply 判断当前进程是否支持自动替换（仅已打包的 exe，排除 go run 临时目录）
func CanAutoApply() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	lower := strings.ToLower(exe)
	return strings.HasSuffix(lower, ".exe") && !strings.Contains(lower, "go-build")
}

// ApplyAndRestart 解压 Windows 更新包并启动后台替换脚本，调用方随后应退出应用
func ApplyAndRestart(stagedZipPath string) error {
	if !CanAutoApply() {
		return fmt.Errorf("开发运行模式不支持自动替换，请前往下载页更新")
	}
	targetExe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取当前程序路径失败: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(targetExe); err == nil {
		targetExe = resolved
	}
	stagingDir, err := StagePackage(stagedZipPath)
	if err != nil {
		return err
	}
	newExe := filepath.Join(stagingDir, "payload", "monster.exe")
	if info, err := os.Stat(newExe); err != nil || info.IsDir() {
		_ = os.RemoveAll(stagingDir)
		return fmt.Errorf("更新包中未找到 monster.exe")
	}
	scriptPath := filepath.Join(stagingDir, "apply-update.bat")
	if err := os.WriteFile(scriptPath, []byte(windowsApplyScript), 0o600); err != nil {
		_ = os.RemoveAll(stagingDir)
		return fmt.Errorf("写入更新脚本失败: %w", err)
	}
	cmd := exec.Command("cmd.exe", "/C", scriptPath, targetExe, newExe, strconv.Itoa(os.Getpid()))
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: processDetachFlags,
	}
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(stagingDir)
		return fmt.Errorf("启动更新脚本失败: %w", err)
	}
	return nil
}

// #endregion
