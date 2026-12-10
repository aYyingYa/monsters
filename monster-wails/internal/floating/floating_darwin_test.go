//go:build darwin

package floating

import (
	"testing"

	"github.com/ebitengine/purego"
)

// #region 无边框窗口样式掩码判定测试

func TestIsFloatingStyleMask(t *testing.T) {
	const (
		styleBorderless          = 0
		styleTitled              = 1 << 0
		styleClosable            = 1 << 1
		styleMiniaturizable      = 1 << 2
		styleFullSizeContentView = 1 << 15
	)
	cases := []struct {
		name string
		mask uintptr
		want bool
	}{
		{name: "纯无边框", mask: styleBorderless, want: true},
		{name: "Wails 无边框浮窗", mask: styleMiniaturizable | styleFullSizeContentView, want: true},
		{name: "带标题栏主窗口", mask: styleTitled | styleClosable | styleMiniaturizable | styleFullSizeContentView, want: false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := isFloatingStyleMask(item.mask); got != item.want {
				t.Errorf("isFloatingStyleMask(0x%x) = %v，期望 %v", item.mask, got, item.want)
			}
		})
	}
}

// #endregion

// #region 真实 AppKit 窗口穿透属性集成测试

func TestSetClickThroughOnRealWindows(t *testing.T) {
	objcLib, err := purego.Dlopen("/usr/lib/libobjc.dylib", purego.RTLD_NOW)
	if err != nil {
		t.Fatalf("加载 libobjc 失败: %v", err)
	}
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW); err != nil {
		t.Fatalf("加载 AppKit 失败: %v", err)
	}
	msgSendAddr, err := purego.Dlsym(objcLib, "objc_msgSend")
	if err != nil {
		t.Fatalf("查找 objc_msgSend 失败: %v", err)
	}
	var (
		getClass    func(string) uintptr
		registerSel func(string) uintptr
		msgSend0    func(uintptr, uintptr) uintptr
		msgSend1    func(uintptr, uintptr, uintptr) uintptr
	)
	purego.RegisterLibFunc(&getClass, objcLib, "objc_getClass")
	purego.RegisterLibFunc(&registerSel, objcLib, "sel_registerName")
	purego.RegisterFunc(&msgSend0, msgSendAddr)
	purego.RegisterFunc(&msgSend1, msgSendAddr)

	sel := func(name string) uintptr { return registerSel(name) }
	appClass := getClass("NSApplication")
	windowClass := getClass("NSWindow")
	if appClass == 0 || windowClass == 0 {
		t.Fatal("未找到 NSApplication / NSWindow 类")
	}
	// 初始化 NSApplication，使新建窗口纳入 NSApp.windows 管理
	msgSend0(appClass, sel("sharedApplication"))

	newWindowWithMask := func(mask uintptr) uintptr {
		allocated := msgSend0(windowClass, sel("alloc"))
		win := msgSend0(allocated, sel("init"))
		if win == 0 {
			t.Fatal("创建 NSWindow 失败")
		}
		msgSend1(win, sel("setStyleMask:"), mask)
		t.Cleanup(func() { msgSend0(win, sel("close")) })
		return win
	}
	ignoresMouse := func(win uintptr) bool {
		return msgSend0(win, sel("ignoresMouseEvents")) != 0
	}

	const (
		wailsFloatingMask = (1 << 2) | (1 << 15)  // Miniaturizable | FullSizeContentView（与 Wails frameless 一致）
		wailsMainMask     = 1 | 2 | 4 | (1 << 15) // Titled | Closable | Miniaturizable | FullSizeContentView
	)
	floatingWin := newWindowWithMask(wailsFloatingMask)
	mainWin := newWindowWithMask(wailsMainMask)

	if ignoresMouse(floatingWin) {
		t.Fatal("浮窗初始不应忽略鼠标事件")
	}
	if err := SetClickThrough(true); err != nil {
		t.Fatalf("SetClickThrough(true) 失败: %v", err)
	}
	if !ignoresMouse(floatingWin) {
		t.Error("开启穿透后浮窗 ignoresMouseEvents 应为 true")
	}
	if ignoresMouse(mainWin) {
		t.Error("开启穿透不应影响带标题栏的主窗口")
	}

	if err := SetClickThrough(false); err != nil {
		t.Fatalf("SetClickThrough(false) 失败: %v", err)
	}
	if ignoresMouse(floatingWin) {
		t.Error("关闭穿透后浮窗 ignoresMouseEvents 应为 false")
	}
}

// #endregion
