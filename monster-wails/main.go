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
	// windowTitle 窗口标题
	windowTitle = "Monster 怪物计数器"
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
