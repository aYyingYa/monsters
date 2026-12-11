package main

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"monster-wails/internal/domain"
	"monster-wails/internal/updater"
)

// #region 更新检查与忽略版本测试

func TestApp_CheckForUpdate(t *testing.T) {
	originalCheck := checkUpdateRemote
	originalCanApply := canAutoApplyUpdate
	defer func() {
		checkUpdateRemote = originalCheck
		canAutoApplyUpdate = originalCanApply
	}()

	checkUpdateRemote = func(_ context.Context, _ *http.Client, _, _, current, _, _ string) (updater.UpdateInfo, error) {
		return updater.UpdateInfo{
			HasUpdate:      true,
			CurrentVersion: current,
			LatestVersion:  "v9.9.9",
			DownloadURL:    "https://example.com/pkg.zip",
		}, nil
	}
	canAutoApplyUpdate = func() bool { return true }

	app := newTestApp(t)
	app.settings = domain.DefaultSettings()

	t.Run("手动检查始终返回新版本并记录待更新快照", func(t *testing.T) {
		app.settings.IgnoredUpdateVersion = "v9.9.9"
		info, err := app.CheckForUpdate(true)
		if err != nil || !info.HasUpdate || !info.CanAutoApply {
			t.Fatalf("手动检查应返回可自动更新，得到 %+v, err=%v", info, err)
		}
		app.updateMu.Lock()
		pending := app.pendingUpdate
		app.updateMu.Unlock()
		if pending.LatestVersion != "v9.9.9" {
			t.Errorf("待更新快照版本 = %q，期望 v9.9.9", pending.LatestVersion)
		}
	})

	t.Run("自动检查跳过已忽略版本", func(t *testing.T) {
		app.settings.IgnoredUpdateVersion = "v9.9.9"
		info, err := app.CheckForUpdate(false)
		if err != nil || info.HasUpdate {
			t.Errorf("自动检查应跳过已忽略版本，得到 %+v, err=%v", info, err)
		}
	})

	t.Run("远端异常时返回错误", func(t *testing.T) {
		checkUpdateRemote = func(_ context.Context, _ *http.Client, _, _, _, _, _ string) (updater.UpdateInfo, error) {
			return updater.UpdateInfo{}, errors.New("network down")
		}
		if _, err := app.CheckForUpdate(false); err == nil {
			t.Error("远端异常时应返回错误")
		}
	})
}

func TestApp_IgnoreUpdateVersion(t *testing.T) {
	app := newTestApp(t)
	app.settings = domain.DefaultSettings()
	if err := app.IgnoreUpdateVersion("invalid-version"); err == nil {
		t.Error("非法版本号应拒绝保存")
	}
	if err := app.IgnoreUpdateVersion("v1.3.0"); err != nil {
		t.Fatalf("保存忽略版本失败: %v", err)
	}
	stored, err := app.store.LoadSettings()
	if err != nil || stored == nil || stored.IgnoredUpdateVersion != "v1.3.0" {
		t.Errorf("忽略版本未持久化: %+v, err=%v", stored, err)
	}
}

func TestApp_DownloadAndApplyUpdate(t *testing.T) {
	originalDownload := downloadUpdatePackage
	originalApply := applyUpdatePackage
	originalCanApply := canAutoApplyUpdate
	originalQuit := quitApp
	originalEmitProgress := emitUpdateProgress
	progressEvents := []int{}
	defer func() {
		downloadUpdatePackage = originalDownload
		applyUpdatePackage = originalApply
		canAutoApplyUpdate = originalCanApply
		quitApp = originalQuit
		emitUpdateProgress = originalEmitProgress
	}()
	emitUpdateProgress = func(_ context.Context, percent int) {
		progressEvents = append(progressEvents, percent)
	}

	canAutoApplyUpdate = func() bool { return true }
	downloadUpdatePackage = func(_ context.Context, _ *http.Client, info updater.UpdateInfo, _ string, onProgress func(int)) (string, error) {
		if info.LatestVersion != "v1.3.0" {
			t.Errorf("下载使用了非快照版本: %s", info.LatestVersion)
		}
		onProgress(50)
		onProgress(100)
		return "/tmp/fake.zip", nil
	}
	applyCalled := false
	applyUpdatePackage = func(path string) error {
		applyCalled = path == "/tmp/fake.zip"
		return nil
	}
	quitCalled := false
	quitApp = func(context.Context) { quitCalled = true }

	app := newTestApp(t)
	app.ctx = context.Background()
	app.pendingUpdate = updater.UpdateInfo{HasUpdate: true, LatestVersion: "v1.3.0", DownloadURL: "https://example.com/pkg.zip"}

	if err := app.DownloadAndApplyUpdate(); err != nil {
		t.Fatalf("DownloadAndApplyUpdate 失败: %v", err)
	}
	if !applyCalled || !quitCalled {
		t.Errorf("应启动替换脚本并退出应用，apply=%v quit=%v", applyCalled, quitCalled)
	}
	if len(progressEvents) != 2 || progressEvents[0] != 50 || progressEvents[1] != 100 {
		t.Errorf("进度事件序列 = %v，期望 [50 100]", progressEvents)
	}
}

// #endregion
