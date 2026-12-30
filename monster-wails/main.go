package main

import (
	"context"
	"embed"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"monster-wails/internal/floating"
	"monster-wails/internal/notify"
	"monster-wails/internal/windowutil"
)

// #region 嵌入前端产物

// assets 前端构建产物（wails build 前由 yarn build 生成）
//
//go:embed all:frontend/dist
var assets embed.FS

// #endregion

// #region 窗口与应用常量

const (
	// appVersion 应用版本号（语义化版本：feat 升 minor、fix 升 patch）
	appVersion = "1.8.0"
	// windowTitle 窗口标题（含版本号，便于问题反馈时定位版本）
	windowTitle = "Monster 怪物计数器 v" + appVersion
	// floatingWindowTitle 浮窗进程窗口标题
	floatingWindowTitle = windowTitle + "（浮窗）"
	// mainInstanceID 主进程单实例标识
	mainInstanceID = "com.wails.monster-wails.main"
	// floatingInstanceID 浮窗进程单实例标识
	floatingInstanceID = "com.wails.monster-wails.floating"
	// webviewDataDirName WebView2 用户数据根目录名（主/浮窗进程使用独立子目录，避免 Windows 下目录锁冲突）
	webviewDataDirName = "monster"
	// captureMirrorWebviewSubDir 采集镜像进程独立 WebView2 用户数据子目录名
	captureMirrorWebviewSubDir = "webview2-capture-mirror"
	// webview2BrowserArgsEnv WebView2 官方支持的附加浏览器参数环境变量名
	webview2BrowserArgsEnv = "WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS"
	// captureMirrorBrowserArgs 镜像离屏持续出帧所需的防遮挡/防后台节流参数
	captureMirrorBrowserArgs = "--disable-backgrounding-occluded-windows --disable-renderer-backgrounding --disable-background-timer-throttling"
	// windowWidth 主窗口初始宽度
	windowWidth = 1100
	// windowHeight 主窗口初始高度
	windowHeight = 800
)

// captureMirrorBackgroundColour 镜像窗不透明深色底 #12141a（必须与前端 index.less 的 body.floating-capture-mirror 色值一致，A 必须 255）
var captureMirrorBackgroundColour = &options.RGBA{R: 18, G: 20, B: 26, A: 255}

// #endregion

// #region 启动窗口形态

// windowOptions 启动窗口形态（主窗口与浮窗子进程窗口，仅启动时可定）
type windowOptions struct {
	// Title 窗口标题
	Title string
	// Width 窗口宽度
	Width int
	// Height 窗口高度
	Height int
	// Frameless 无边框
	Frameless bool
	// DisableResize 禁止缩放
	DisableResize bool
}

// windowOptionsFor 按进程角色返回启动窗口形态（浮窗子进程为无边框置顶小窗，主进程为标准主窗口）
func windowOptionsFor(floatingOnly bool) windowOptions {
	if floatingOnly {
		return windowOptions{
			Title:         floatingWindowTitle,
			Width:         floatingWindowWidth,
			Height:        floatingWindowHeight,
			Frameless:     true,
			DisableResize: true,
		}
	}
	return windowOptions{Title: windowTitle, Width: windowWidth, Height: windowHeight}
}

// buildWindowsMessages 构建中文 WebView2 系统提示（覆盖 Wails 默认英文弹窗文案）
func buildWindowsMessages() *windows.Messages {
	messages := windows.DefaultMessages()
	messages.InstallationRequired = "未检测到 Microsoft Edge WebView2 运行时，点击「确定」下载安装（请稍候）。"
	messages.UpdateRequired = "WebView2 运行时需要更新，点击「确定」下载更新。"
	messages.MissingRequirements = "系统缺少 WebView2 运行环境"
	messages.Webview2NotInstalled = "未安装 WebView2 运行时"
	messages.Error = "错误"
	messages.FailedToInstall = "WebView2 运行时安装失败，请重启应用重试。"
	messages.DownloadPage = "Monster 界面需要 Microsoft Edge WebView2 运行时，点击「确定」打开下载页。最低版本要求："
	messages.PressOKToInstall = "点击「确定」开始安装。"
	messages.ContactAdmin = "请联系系统管理员安装 WebView2 运行时。"
	messages.InvalidFixedWebview2 = "指定的 WebView2 运行时无效，最低要求版本："
	messages.WebView2ProcessCrash = "WebView2 组件已退出，程序即将关闭。若未正常关闭，请重新打开 Monster。"
	return messages
}

// resolveWebviewDataPath 按进程角色返回独立的 WebView2 用户数据目录（防止 Windows 下多进程共用默认目录卡死）
func resolveWebviewDataPath(floatingOnly bool) string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	subDir := "webview2-main"
	if floatingOnly {
		subDir = "webview2-floating"
	}
	return filepath.Join(configDir, webviewDataDirName, subDir)
}

// resolveCaptureMirrorWebviewDataPath 返回采集镜像进程独立的 WebView2 用户数据目录（避免与主进程、原浮窗目录互锁）
func resolveCaptureMirrorWebviewDataPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(configDir, webviewDataDirName, captureMirrorWebviewSubDir)
}

// mergeWebview2BrowserArgs 合并已有 WebView2 附加参数与镜像附加参数（保留用户/外部已配置参数）
func mergeWebview2BrowserArgs(existingArgs, extraArgs string) string {
	trimmedExisting := strings.TrimSpace(existingArgs)
	trimmedExtra := strings.TrimSpace(extraArgs)
	if trimmedExisting == "" {
		return trimmedExtra
	}
	if trimmedExtra == "" {
		return trimmedExisting
	}
	return trimmedExisting + " " + trimmedExtra
}

// configureCaptureMirrorBrowserEnv 仅向当前镜像子进程环境写入 WebView2 防后台节流参数（不影响主进程与原浮窗进程）
func configureCaptureMirrorBrowserEnv() error {
	mergedArgs := mergeWebview2BrowserArgs(os.Getenv(webview2BrowserArgsEnv), captureMirrorBrowserArgs)
	return os.Setenv(webview2BrowserArgsEnv, mergedArgs)
}

// #endregion

func main() {
	captureMirror := isCaptureMirrorProcess()
	floatingOnly := isFloatingProcess() || captureMirror
	initStartupLog(floatingOnly)
	defer logStartupPanic()
	notify.SetLogger(logStartup)
	logStartup("newApp begin")
	var app *App
	if captureMirror {
		app = NewCaptureMirrorApp()
	} else if floatingOnly {
		app = NewFloatingApp()
	} else {
		app = NewApp()
	}
	webviewDataPath := resolveWebviewDataPath(floatingOnly)
	windowConfig := windowOptionsFor(floatingOnly)
	if captureMirror {
		webviewDataPath = resolveCaptureMirrorWebviewDataPath()
		// 宽高沿用 windowOptionsFor(floatingOnly=true) 的 340×240，与原浮窗完全一致，仅覆盖窗口标题
		windowConfig.Title = captureMirrorWindowTitle
	}
	logStartup("newApp done, before wails.Run (webviewDataPath=%s)", webviewDataPath)

	// 主窗口用深色背景避免启动白闪；原浮窗全透明仅显示文字；采集镜像用不透明 #12141a 保证 WGC 句柄可抓
	backgroundColour := &options.RGBA{R: 18, G: 18, B: 18, A: 1}
	instanceID := mainInstanceID
	if floatingOnly {
		backgroundColour = &options.RGBA{R: 0, G: 0, B: 0, A: 0}
		instanceID = floatingInstanceID
	}
	if captureMirror {
		backgroundColour = captureMirrorBackgroundColour
		instanceID = captureMirrorInstanceID
		if err := configureCaptureMirrorBrowserEnv(); err != nil {
			logStartup("set capture mirror webview args err: %v", err)
		}
	}

	// WebView2 预检：wails.Run 内部的 chromium.Embed 失败时仅写 stdout 并退出/死等，提前检测并记录日志、弹窗引导
	webviewInfo, webviewOK := windowutil.CheckWebView2Runtime()
	logStartup("webview2 preflight: %s, 当前 WebView2 进程: %s", webviewInfo, windowutil.ListWebView2Processes())
	if !webviewOK {
		if !floatingOnly {
			windowutil.PromptInstallWebView2(webviewInfo)
		}
		logStartup("webview2 runtime unavailable, abort before wails.Run")
		return
	}

	// 看门狗：若 2 秒内未触发 OnDomReady，记录窗口状态与 WebView2 进程列表（定位 Embed 卡死）
	domReady := make(chan struct{})
	go func() {
		select {
		case <-domReady:
		case <-time.After(2 * time.Second):
			logStartup("watchdog: 2s 内未触发 OnDomReady，窗口状态=%s, WebView2 进程=%s",
				windowutil.DescribeMainWindow(), windowutil.ListWebView2Processes())
		}
	}()

	err := wails.Run(&options.App{
		Title:            windowConfig.Title,
		Width:            windowConfig.Width,
		Height:           windowConfig.Height,
		Frameless:        windowConfig.Frameless,
		DisableResize:    windowConfig.DisableResize,
		BackgroundColour: backgroundColour,
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnDomReady: func(ctx context.Context) {
			close(domReady)
			logStartup("frontend dom ready (floating=%v, captureMirror=%v)", floatingOnly, captureMirror)
			if captureMirror {
				// 镜像看门狗已在 startCaptureMirrorServices 启动；此处再次幂等确认样式与离屏位置，禁止居中或 WindowShow
				if err := floating.ConfigureCaptureMirrorWindow(); err != nil {
					logStartup("OnDomReady ConfigureCaptureMirrorWindow err: %v", err)
				}
				logStartup("capture mirror window state: %s", windowutil.DescribeMainWindow())
				return
			}
			if !floatingOnly {
				runtime.WindowCenter(ctx)
				runtime.WindowShow(ctx)
				// Windows 下 WindowShow 异步生效，延迟 500ms 再检查可见性并归位，避免误报「未找到可见主窗口」
				time.AfterFunc(500*time.Millisecond, func() {
					if info, err := windowutil.EnsureMainWindowVisible(); err != nil {
						logStartup("ensureMainWindowVisible err: %v", err)
					} else {
						logStartup("ensureMainWindowVisible: %s", info)
					}
				})
				return
			}
			// 窗口可见后再次应用工具窗口样式与持久化位置，避免启动阶段被 Wails 初始布局覆盖
			floating.ConfigureWindow()
			app.restoreFloatingPosition()
			logStartup("floating window state: %s", windowutil.DescribeMainWindow())
		},
		OnShutdown:    app.shutdown,
		OnBeforeClose: app.onBeforeClose,
		Bind:          []interface{}{app},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               instanceID,
			OnSecondInstanceLaunch: func(_ options.SecondInstanceData) { app.focusMainWindow() },
		},
		Windows: &windows.Options{
			Messages:                          buildWindowsMessages(),
			WebviewIsTransparent:              floatingOnly && !captureMirror,
			WindowIsTranslucent:               floatingOnly && !captureMirror,
			BackdropType:                      windows.None,
			DisableFramelessWindowDecorations: floatingOnly,
			WebviewUserDataPath:               webviewDataPath,
		},
		Mac: &mac.Options{
			WebviewIsTransparent: floatingOnly && !captureMirror,
			Appearance:           mac.NSAppearanceNameDarkAqua,
		},
	})
	logStartup("wails.Run returned: err=%v", err)
	if err != nil {
		println("应用启动失败:", err.Error())
	}
}
