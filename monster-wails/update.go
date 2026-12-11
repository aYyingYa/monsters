package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	goruntime "runtime"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"monster-wails/internal/updater"
)

// #region 自动更新事件与依赖注入

const (
	// eventUpdateAvailable 启动自动检查发现新版本时推送给前端的事件名
	eventUpdateAvailable = "app:update-available"
	// eventUpdateProgress 更新包下载进度事件名（载荷为 0~100 整数）
	eventUpdateProgress = "app:update-progress"
	// autoCheckUpdateDelay 启动后延迟自动检查时间，避免阻塞主界面加载
	autoCheckUpdateDelay = 3 * time.Second
)

var (
	// checkUpdateRemote 查询远端最新版本（提取为包级变量便于单测替换）
	checkUpdateRemote = updater.Check
	// downloadUpdatePackage 下载并校验更新包（提取为包级变量便于单测替换）
	downloadUpdatePackage = updater.DownloadAndVerify
	// applyUpdatePackage 解压并启动替换重启脚本（提取为包级变量便于单测替换）
	applyUpdatePackage = updater.ApplyAndRestart
	// canAutoApplyUpdate 判断当前运行形态是否支持自动替换
	canAutoApplyUpdate = updater.CanAutoApply
	// newUpdateHTTPClient 构造更新检查 HTTP 客户端
	newUpdateHTTPClient = func() *http.Client { return updater.NewHTTPClient() }
	// newUpdateDownloadHTTPClient 构造更新包下载 HTTP 客户端（独立长超时）
	newUpdateDownloadHTTPClient = func() *http.Client { return updater.NewDownloadHTTPClient() }
	// emitUpdateProgress 发送下载进度事件（提取为包级变量便于单测替换）
	emitUpdateProgress = func(ctx context.Context, percent int) {
		runtime.EventsEmit(ctx, eventUpdateProgress, percent)
	}
)

// #endregion

// #region 更新检查、忽略版本与自动替换绑定

// CheckForUpdate 检查更新：manual=false 为启动静默检查（跳过已忽略版本且不报错打扰），manual=true 为手动检查
func (a *App) CheckForUpdate(manual bool) (updater.UpdateInfo, error) {
	if a.floatingOnly {
		return updater.UpdateInfo{}, fmt.Errorf("浮窗进程不支持更新检查")
	}
	settings := a.currentSettings()
	info, err := checkUpdateRemote(
		context.Background(),
		newUpdateHTTPClient(),
		updater.DefaultOwner,
		updater.DefaultRepo,
		appVersion,
		goruntime.GOOS,
		goruntime.GOARCH,
	)
	if err != nil {
		return info, err
	}
	if !manual && info.HasUpdate && info.LatestVersion == settings.IgnoredUpdateVersion {
		logStartup("CheckForUpdate: skip ignored version %s", info.LatestVersion)
		info.HasUpdate = false
		return info, nil
	}
	if info.HasUpdate {
		info.CanAutoApply = canAutoApplyUpdate()
		a.updateMu.Lock()
		a.pendingUpdate = info
		a.updateMu.Unlock()
	}
	return info, nil
}

// IgnoreUpdateVersion 记录启动自动检查时忽略的版本标签（校验版本号格式后持久化）
func (a *App) IgnoreUpdateVersion(version string) error {
	trimmed := strings.TrimSpace(version)
	if _, err := updater.ParseVersion(trimmed); err != nil {
		return fmt.Errorf("非法的版本标签: %w", err)
	}
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	previous := a.settings
	next := previous
	next.IgnoredUpdateVersion = trimmed
	a.settings = next
	a.settingsMu.Unlock()
	if err := a.store.SaveSettings(next); err != nil {
		a.settingsMu.Lock()
		a.settings = previous
		a.settingsMu.Unlock()
		return err
	}
	return nil
}

// DownloadAndApplyUpdate 下载最近一次检查到的更新包，校验通过后启动替换脚本并退出当前应用
func (a *App) DownloadAndApplyUpdate() error {
	if a.floatingOnly || a.ctx == nil {
		return fmt.Errorf("当前状态不支持自动更新")
	}
	a.updateMu.Lock()
	pending := a.pendingUpdate
	a.updateMu.Unlock()
	if !pending.HasUpdate || pending.DownloadURL == "" {
		return fmt.Errorf("请先检查更新获取最新版本信息")
	}
	if !canAutoApplyUpdate() {
		return fmt.Errorf("当前运行环境不支持自动替换，请前往下载页更新")
	}
	destDir := fmt.Sprintf("%s%cmonster-update-%s", strings.TrimRight(os.TempDir(), "\\/"), os.PathSeparator, pending.LatestVersion)
	zipPath, err := downloadUpdatePackage(
		context.Background(),
		newUpdateDownloadHTTPClient(),
		pending,
		destDir,
		func(percent int) {
			emitUpdateProgress(a.ctx, percent)
		},
	)
	if err != nil {
		return err
	}
	if err := applyUpdatePackage(zipPath); err != nil {
		return err
	}
	// 替换脚本已在后台等待本进程退出：停止浮窗子进程与心跳并退出，由脚本完成替换与重启
	a.quitApplication()
	return nil
}

// startAutoUpdateCheck 启动后延迟静默检查更新：受设置开关控制，发现新版本时通知前端弹窗
func (a *App) startAutoUpdateCheck() {
	time.AfterFunc(autoCheckUpdateDelay, func() {
		if a.ctx == nil || !a.currentSettings().AutoCheckUpdate {
			return
		}
		info, err := a.CheckForUpdate(false)
		if err != nil {
			logStartup("startAutoUpdateCheck err: %v", err)
			return
		}
		if info.HasUpdate {
			logStartup("startAutoUpdateCheck found new version: %s", info.LatestVersion)
			runtime.EventsEmit(a.ctx, eventUpdateAvailable, info)
		}
	})
}

// #endregion
