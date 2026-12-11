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
	// createNoWindow CREATE_NO_WINDOW：创建隐藏控制台（而非 DETACHED_PROCESS 无控制台），避免 CUI 子进程弹出黑框
	createNoWindow = 0x08000000
	// windowsApplyScript Windows PowerShell 替换重启脚本（直接等待进程句柄退出 + 覆盖重试，不依赖 tasklist/timeout 控制台命令）
	windowsApplyScript = `param(
    [Parameter(Mandatory=$true)][string]$TargetExe,
    [Parameter(Mandatory=$true)][string]$SourceExe,
    [Parameter(Mandatory=$true)][int]$AppPid,
    [Parameter(Mandatory=$true)][string]$StagingDir
)
$ErrorActionPreference = "Stop"
try {
    $proc = Get-Process -Id $AppPid -ErrorAction SilentlyContinue
    if ($null -ne $proc) {
        $null = $proc.WaitForExit(60000)
    }
    $copied = $false
    for ($i = 0; $i -lt 10; $i++) {
        try {
            Copy-Item -LiteralPath $SourceExe -Destination $TargetExe -Force -ErrorAction Stop
            $copied = $true
            break
        } catch {
            Start-Sleep -Milliseconds 500
        }
    }
    if (-not $copied) {
        throw "Copy-Item failed after retries"
    }
    Start-Process -FilePath $TargetExe
    Remove-Item -LiteralPath $StagingDir -Recurse -Force -ErrorAction SilentlyContinue
} catch {
    if (Test-Path -LiteralPath $TargetExe) {
        Start-Process -FilePath $TargetExe
    }
    exit 1
}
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

// ApplyAndRestart 解压 Windows 更新包并以隐藏窗口启动 PowerShell 替换脚本，调用方随后应退出应用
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
	scriptPath := filepath.Join(stagingDir, "apply-update.ps1")
	if err := os.WriteFile(scriptPath, []byte(windowsApplyScript), 0o600); err != nil {
		_ = os.RemoveAll(stagingDir)
		return fmt.Errorf("写入更新脚本失败: %w", err)
	}
	cmd := exec.Command(
		"powershell.exe",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-File", scriptPath,
		"-TargetExe", targetExe,
		"-SourceExe", newExe,
		"-AppPid", strconv.Itoa(os.Getpid()),
		"-StagingDir", stagingDir,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(stagingDir)
		return fmt.Errorf("启动更新脚本失败: %w", err)
	}
	return nil
}

// #endregion
