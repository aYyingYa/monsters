//go:build darwin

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

// #region macOS 自动替换与重启

// darwinApplyScript macOS 替换重启脚本（等待主进程退出后原子替换 .app，失败自动回滚备份并记录日志）
const darwinApplyScript = `#!/bin/sh
TARGET_APP="$1"
NEW_APP="$2"
APP_PID="$3"
STAGING_DIR="$4"
LOG_FILE="${TMPDIR:-/tmp}/monster-update.log"
{
  echo "$(date '+%Y-%m-%d %H:%M:%S') start update: target=$TARGET_APP pid=$APP_PID"
  while kill -0 "$APP_PID" 2>/dev/null; do
    sleep 0.2
  done
  BACKUP_APP="${TARGET_APP}.update-bak"
  rm -rf "$BACKUP_APP"
  if ! mv "$TARGET_APP" "$BACKUP_APP"; then
    echo "backup failed"
    open "$TARGET_APP"
    exit 1
  fi
  if mv "$NEW_APP" "$TARGET_APP"; then
    echo "swap succeeded, restarting"
    rm -rf "$BACKUP_APP"
    rm -rf "$STAGING_DIR"
    open "$TARGET_APP"
  else
    echo "swap failed, rolling back"
    mv "$BACKUP_APP" "$TARGET_APP"
    open "$TARGET_APP"
    exit 1
  fi
} >> "$LOG_FILE" 2>&1
`

// findAppBundle 从可执行文件路径（.../X.app/Contents/MacOS/bin）反推 .app 包路径
func findAppBundle(exePath string) string {
	macOSDir := filepath.Dir(exePath)
	contentsDir := filepath.Dir(macOSDir)
	appDir := filepath.Dir(contentsDir)
	if filepath.Base(macOSDir) == "MacOS" && filepath.Base(contentsDir) == "Contents" && strings.HasSuffix(appDir, ".app") {
		return appDir
	}
	return ""
}

// CanAutoApply 判断当前进程是否运行在 .app 包内（go run 等开发模式不支持）
func CanAutoApply() bool {
	exe, err := os.Executable()
	return err == nil && findAppBundle(exe) != ""
}

// ApplyAndRestart 解压 macOS 更新包并启动后台原子替换脚本，调用方随后应退出应用
func ApplyAndRestart(stagedZipPath string) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取当前程序路径失败: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	targetApp := findAppBundle(exe)
	if targetApp == "" {
		return fmt.Errorf("开发运行模式不支持自动替换，请前往下载页更新")
	}
	parentDir := filepath.Dir(targetApp)
	probe, err := os.CreateTemp(parentDir, ".monster-update-probe-*")
	if err != nil {
		return fmt.Errorf("没有应用所在目录的写入权限，请手动下载更新")
	}
	_ = probe.Close()
	_ = os.Remove(probe.Name())

	stagingDir, err := StagePackage(stagedZipPath)
	if err != nil {
		return err
	}
	appName := filepath.Base(targetApp)
	newApp := filepath.Join(stagingDir, "payload", appName)
	newExe := filepath.Join(newApp, "Contents", "MacOS", filepath.Base(exe))
	if info, err := os.Stat(newExe); err != nil || info.IsDir() {
		_ = os.RemoveAll(stagingDir)
		return fmt.Errorf("更新包中未找到有效的 %s", appName)
	}
	scriptPath := filepath.Join(stagingDir, "apply-update.sh")
	if err := os.WriteFile(scriptPath, []byte(darwinApplyScript), 0o700); err != nil {
		_ = os.RemoveAll(stagingDir)
		return fmt.Errorf("写入更新脚本失败: %w", err)
	}
	cmd := exec.Command("/bin/sh", scriptPath, targetApp, newApp, strconv.Itoa(os.Getpid()), stagingDir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(stagingDir)
		return fmt.Errorf("启动更新脚本失败: %w", err)
	}
	return nil
}

// #endregion
