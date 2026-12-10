package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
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
	appVersion = "1.1.0"
	// windowTitle 窗口标题（含版本号，便于问题反馈时定位版本）
	windowTitle = "Monster 怪物计数器 v" + appVersion
	// floatingWindowTitle 浮窗进程窗口标题
	floatingWindowTitle = windowTitle + "（浮窗）"
	// windowWidth 主窗口初始宽度
	windowWidth = 1100
	// windowHeight 主窗口初始高度
	windowHeight = 800
)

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

// #endregion

func main() {
	floatingOnly := isFloatingProcess()
	app := NewApp()
	if floatingOnly {
		app = NewFloatingApp()
	}
	windowConfig := windowOptionsFor(floatingOnly)

	// 主窗口用深色背景避免启动白闪；浮窗子进程全透明，仅显示纯文字
	backgroundColour := &options.RGBA{R: 18, G: 18, B: 18, A: 1}
	if floatingOnly {
		backgroundColour = &options.RGBA{R: 0, G: 0, B: 0, A: 0}
	}

	err := wails.Run(&options.App{
		Title:            windowConfig.Title,
		Width:            windowConfig.Width,
		Height:           windowConfig.Height,
		Frameless:        windowConfig.Frameless,
		DisableResize:    windowConfig.DisableResize,
		BackgroundColour: backgroundColour,
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.onBeforeClose,
		Bind:             []interface{}{app},
		Windows: &windows.Options{
			WebviewIsTransparent: floatingOnly,
		},
		Mac: &mac.Options{
			WebviewIsTransparent: floatingOnly,
			Appearance:           mac.NSAppearanceNameDarkAqua,
		},
	})
	if err != nil {
		println("应用启动失败:", err.Error())
	}
}
