package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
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
	// windowWidth 窗口初始宽度
	windowWidth = 1100
	// windowHeight 窗口初始高度
	windowHeight = 800
)

// #endregion

func main() {
	app := NewApp()

	// 深色背景与前端 antd 暗色主题一致，避免启动白闪
	err := wails.Run(&options.App{
		Title:            windowTitle,
		Width:            windowWidth,
		Height:           windowHeight,
		BackgroundColour: &options.RGBA{R: 18, G: 18, B: 18, A: 1},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
	})
	if err != nil {
		println("应用启动失败:", err.Error())
	}
}
