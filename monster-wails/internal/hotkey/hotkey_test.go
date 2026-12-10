package hotkey

import (
	"errors"
	"testing"
)

// #region 组合键拆分与双端修饰键位测试

func TestComboParts(t *testing.T) {
	mainKey, modifiers, err := comboParts("Ctrl+Alt+Shift+Meta+F3")
	if err != nil || mainKey != "F3" {
		t.Fatalf("comboParts 主键 = (%q, %v)，期望 F3", mainKey, err)
	}
	for _, name := range []string{"Ctrl", "Alt", "Shift", "Meta"} {
		if _, ok := modifiers[name]; !ok {
			t.Errorf("缺少修饰键 %s", name)
		}
	}
	if _, _, err := comboParts("Ctrl+Esc"); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("非法主键 err = %v，期望 %v", err, ErrUnknownKey)
	}
	if _, _, err := comboParts("Hyper+F1"); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("非法修饰键 err = %v，期望 %v", err, ErrUnknownKey)
	}
}

func TestPlatformModifiers(t *testing.T) {
	cases := []struct {
		name string
		key  string
		mac  uint32
		win  uint32
	}{
		// Mac 位定义见 Carbon Events.h：cmd=1<<8, shift=1<<9, option=1<<11, control=1<<12（1<<10 为 CapsLock）
		{name: "Ctrl", key: "Ctrl", mac: 0x1000, win: 0x0002},
		{name: "Alt", key: "Alt", mac: 0x0800, win: 0x0001},
		{name: "Shift", key: "Shift", mac: 0x0200, win: 0x0004},
		{name: "Meta", key: "Meta", mac: 0x0100, win: 0x0008},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			mods := map[string]struct{}{item.key: {}}
			if got := platformModifiers(mods, true); got != item.mac {
				t.Errorf("Mac %s 修饰位 = 0x%x，期望 0x%x", item.key, got, item.mac)
			}
			if got := platformModifiers(mods, false); got != item.win {
				t.Errorf("Windows %s 修饰位 = 0x%x，期望 0x%x", item.key, got, item.win)
			}
		})
	}
}

// #endregion
