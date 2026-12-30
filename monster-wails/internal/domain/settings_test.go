package domain

import (
	"errors"
	"testing"

	"monster-wails/internal/types"
)

// #region 设置默认值与合并测试

func TestDefaultSettings(t *testing.T) {
	settings := DefaultSettings()
	if settings.Hotkeys[types.HotkeyActionTimerStart] != "Ctrl+F1" {
		t.Errorf("默认开始快捷键 = %q，期望 Ctrl+F1", settings.Hotkeys[types.HotkeyActionTimerStart])
	}
	if settings.Hotkeys[types.HotkeyActionTimerReset] != "" {
		t.Errorf("默认重置快捷键 = %q，期望默认不绑定避免冲突", settings.Hotkeys[types.HotkeyActionTimerReset])
	}
	if !settings.NotifyOnHotkey || !settings.NotifyOnTimerEnd || !settings.NotifyOnLimitReached {
		t.Errorf("默认通知开关应全部开启: %+v", settings)
	}
	if settings.NotifyDurationMs != DefaultNotifyDurationMs {
		t.Errorf("默认通知时长 = %d，期望 %d", settings.NotifyDurationMs, DefaultNotifyDurationMs)
	}
	if settings.CloseAction != types.CloseActionTray || settings.RememberCloseAction {
		t.Errorf("默认关闭行为应为 tray 且不记住选择，得到 (%q, %v)", settings.CloseAction, settings.RememberCloseAction)
	}
	if settings.FloatingMode {
		t.Errorf("默认不应开启浮窗模式")
	}
	if settings.FloatingClickThrough {
		t.Errorf("默认不应开启浮窗鼠标穿透")
	}
	if settings.FloatingCaptureMirror {
		t.Errorf("默认不应开启采集镜像窗")
	}
	if settings.FloatingX != -1 || settings.FloatingY != -1 {
		t.Errorf("默认浮窗坐标 = (%d, %d)，期望 (-1, -1) 居中", settings.FloatingX, settings.FloatingY)
	}
}

func TestMergeSettings(t *testing.T) {
	stored := types.Settings{
		Hotkeys: map[types.HotkeyAction]types.HotkeyBinding{
			types.HotkeyActionTimerStop: "Alt+F9",
		},
		NotifyOnHotkey:        false,
		FloatingMode:          true,
		FloatingClickThrough:  true,
		FloatingCaptureMirror: true,
		FloatingX:             320,
		FloatingY:             180,
		FloatingResetAt:       1720000000000,
	}
	merged := MergeSettings(stored)
	// 已存储动作覆盖默认
	if merged.Hotkeys[types.HotkeyActionTimerStop] != "Alt+F9" {
		t.Errorf("合并后结束快捷键 = %q，期望 Alt+F9", merged.Hotkeys[types.HotkeyActionTimerStop])
	}
	// 未存储动作回退默认
	if merged.Hotkeys[types.HotkeyActionTimerStart] != "Ctrl+F1" {
		t.Errorf("合并后开始快捷键 = %q，期望默认 Ctrl+F1", merged.Hotkeys[types.HotkeyActionTimerStart])
	}
	if merged.NotifyOnHotkey {
		t.Errorf("NotifyOnHotkey 应以存储值 false 为准")
	}
	if !merged.FloatingMode || !merged.FloatingClickThrough {
		t.Errorf("浮窗开关与穿透开关应以存储值 true 为准: %+v", merged)
	}
	if !merged.FloatingCaptureMirror {
		t.Errorf("采集镜像窗开关应以存储值 true 为准: %+v", merged)
	}
	if merged.FloatingX != 320 || merged.FloatingY != 180 {
		t.Errorf("合并后浮窗坐标 = (%d, %d)，期望 (320, 180)", merged.FloatingX, merged.FloatingY)
	}
	if merged.FloatingResetAt != 1720000000000 {
		t.Errorf("合并后重置时间戳 = %d，期望 1720000000000", merged.FloatingResetAt)
	}
	if merged.NotifyDurationMs != DefaultNotifyDurationMs {
		t.Errorf("旧配置缺失通知时长时应回退默认 %d，得到 %d", DefaultNotifyDurationMs, merged.NotifyDurationMs)
	}
	stored.NotifyDurationMs = 1500
	if merged = MergeSettings(stored); merged.NotifyDurationMs != 1500 {
		t.Errorf("合并后通知时长 = %d，期望 1500", merged.NotifyDurationMs)
	}
	// 旧版未记录 HasFloatingPosition 但存过副屏负坐标时，仍应识别为已定位
	stored.HasFloatingPosition = false
	stored.FloatingX = -1920
	stored.FloatingY = 240
	if merged = MergeSettings(stored); !merged.HasFloatingPosition {
		t.Errorf("旧版负坐标 (%d, %d) 应识别为已记录位置", stored.FloatingX, stored.FloatingY)
	}
	stored.CloseAction = types.CloseActionQuit
	stored.RememberCloseAction = true
	if merged = MergeSettings(stored); merged.CloseAction != types.CloseActionQuit || !merged.RememberCloseAction {
		t.Errorf("合并后关闭行为 = (%q, %v)，期望 (quit, true)", merged.CloseAction, merged.RememberCloseAction)
	}
	stored.CloseAction = ""
	if merged = MergeSettings(stored); merged.CloseAction != types.CloseActionTray {
		t.Errorf("旧版缺失关闭行为时应回退 tray，得到 %q", merged.CloseAction)
	}
}

// #endregion

// #region 快捷键规范化与校验测试

func TestNormalizeHotkey(t *testing.T) {
	cases := []struct {
		name    string
		input   types.HotkeyBinding
		want    types.HotkeyBinding
		wantErr error
	}{
		{name: "修饰键排序", input: "Shift+Ctrl+f1", want: "Ctrl+Shift+F1"},
		{name: "单修饰键", input: "Alt+F12", want: "Alt+F12"},
		{name: "字母主键大写", input: "Ctrl+alt+a", want: "Ctrl+Alt+A"},
		{name: "数字主键", input: "Ctrl+0", want: "Ctrl+0"},
		{name: "缺修饰键", input: "F1", wantErr: ErrHotkeyInvalid},
		{name: "非法主键", input: "Ctrl+Esc", wantErr: ErrHotkeyInvalid},
		{name: "非法修饰键", input: "Fn+F1", wantErr: ErrHotkeyInvalid},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			got, err := NormalizeHotkey(item.input)
			if !errors.Is(err, item.wantErr) {
				t.Fatalf("NormalizeHotkey(%q) err = %v，期望 %v", item.input, err, item.wantErr)
			}
			if item.wantErr == nil && got != item.want {
				t.Errorf("NormalizeHotkey(%q) = %q，期望 %q", item.input, got, item.want)
			}
		})
	}
}

func TestValidateSettings(t *testing.T) {
	t.Run("重复绑定拒绝", func(t *testing.T) {
		settings := DefaultSettings()
		settings.Hotkeys[types.HotkeyActionTimerStop] = "Ctrl+F1"
		_, err := ValidateSettings(settings)
		if !errors.Is(err, ErrHotkeyDuplicate) {
			t.Errorf("ValidateSettings() err = %v，期望重复绑定错误", err)
		}
	})
	t.Run("空绑定合法", func(t *testing.T) {
		settings := DefaultSettings()
		settings.Hotkeys[types.HotkeyActionTimerStop] = ""
		validated, err := ValidateSettings(settings)
		if err != nil {
			t.Fatalf("ValidateSettings() err = %v", err)
		}
		if validated.Hotkeys[types.HotkeyActionTimerStop] != "" {
			t.Errorf("空绑定应保留为空")
		}
	})
	t.Run("重置动作绑定规范化且参与查重", func(t *testing.T) {
		settings := DefaultSettings()
		settings.Hotkeys[types.HotkeyActionTimerReset] = "shift+ctrl+f4"
		validated, err := ValidateSettings(settings)
		if err != nil {
			t.Fatalf("ValidateSettings() err = %v", err)
		}
		if validated.Hotkeys[types.HotkeyActionTimerReset] != "Ctrl+Shift+F4" {
			t.Errorf("重置快捷键规范化 = %q，期望 Ctrl+Shift+F4", validated.Hotkeys[types.HotkeyActionTimerReset])
		}
		settings.Hotkeys[types.HotkeyActionTimerReset] = "Ctrl+F1"
		if _, err := ValidateSettings(settings); !errors.Is(err, ErrHotkeyDuplicate) {
			t.Errorf("重置与开始同键应报重复，得到 %v", err)
		}
	})
	t.Run("切换本世界动作默认不绑定且可配置", func(t *testing.T) {
		settings := DefaultSettings()
		if settings.Hotkeys[types.HotkeyActionToggleWorld] != "" {
			t.Errorf("默认切换本世界快捷键 = %q，期望默认不绑定", settings.Hotkeys[types.HotkeyActionToggleWorld])
		}
		settings.Hotkeys[types.HotkeyActionToggleWorld] = "alt+ctrl+w"
		validated, err := ValidateSettings(settings)
		if err != nil {
			t.Fatalf("ValidateSettings() err = %v", err)
		}
		if validated.Hotkeys[types.HotkeyActionToggleWorld] != "Ctrl+Alt+W" {
			t.Errorf("切换本世界快捷键规范化 = %q，期望 Ctrl+Alt+W", validated.Hotkeys[types.HotkeyActionToggleWorld])
		}
	})
	t.Run("切换主窗口动作默认不绑定且可配置", func(t *testing.T) {
		settings := DefaultSettings()
		if settings.Hotkeys[types.HotkeyActionToggleMainWindow] != "" {
			t.Errorf("默认切换主窗口快捷键 = %q，期望默认不绑定", settings.Hotkeys[types.HotkeyActionToggleMainWindow])
		}
		settings.Hotkeys[types.HotkeyActionToggleMainWindow] = "alt+ctrl+m"
		validated, err := ValidateSettings(settings)
		if err != nil {
			t.Fatalf("ValidateSettings() err = %v", err)
		}
		if validated.Hotkeys[types.HotkeyActionToggleMainWindow] != "Ctrl+Alt+M" {
			t.Errorf("切换主窗口快捷键规范化 = %q，期望 Ctrl+Alt+M", validated.Hotkeys[types.HotkeyActionToggleMainWindow])
		}
		settings.Hotkeys[types.HotkeyActionToggleMainWindow] = "Ctrl+F1"
		if _, err := ValidateSettings(settings); !errors.Is(err, ErrHotkeyDuplicate) {
			t.Errorf("切换主窗口与开始同键应报重复，得到 %v", err)
		}
	})
	t.Run("合法设置通过", func(t *testing.T) {
		settings := DefaultSettings()
		if _, err := ValidateSettings(settings); err != nil {
			t.Errorf("默认设置校验失败: %v", err)
		}
	})
	t.Run("通知时长越界拒绝", func(t *testing.T) {
		for _, invalid := range []int{0, -1, MinNotifyDurationMs - 1, MaxNotifyDurationMs + 1} {
			settings := DefaultSettings()
			settings.NotifyDurationMs = invalid
			if _, err := ValidateSettings(settings); !errors.Is(err, ErrNotifyDurationInvalid) {
				t.Errorf("NotifyDurationMs=%d 时 err = %v，期望 ErrNotifyDurationInvalid", invalid, err)
			}
		}
	})
	t.Run("通知时长边界值通过", func(t *testing.T) {
		for _, valid := range []int{MinNotifyDurationMs, DefaultNotifyDurationMs, MaxNotifyDurationMs} {
			settings := DefaultSettings()
			settings.NotifyDurationMs = valid
			if _, err := ValidateSettings(settings); err != nil {
				t.Errorf("NotifyDurationMs=%d 校验失败: %v", valid, err)
			}
		}
	})
	t.Run("关闭行为校验与空值归一", func(t *testing.T) {
		settings := DefaultSettings()
		settings.CloseAction = "invalid"
		if _, err := ValidateSettings(settings); !errors.Is(err, ErrCloseActionInvalid) {
			t.Errorf("非法关闭行为 err = %v，期望 ErrCloseActionInvalid", err)
		}
		settings.CloseAction = ""
		validated, err := ValidateSettings(settings)
		if err != nil || validated.CloseAction != types.CloseActionTray {
			t.Errorf("空关闭行为应归一为 tray，得到 (%q, %v)", validated.CloseAction, err)
		}
		settings.CloseAction = types.CloseActionQuit
		if _, err := ValidateSettings(settings); err != nil {
			t.Errorf("合法关闭行为 quit 校验失败: %v", err)
		}
	})
}

// #endregion

// #region 上限判定测试

func TestIsLimitReached(t *testing.T) {
	monsters := []types.Monster{
		{Name: "甲", Count: 400, Type: types.MonsterTypeElite},
		{Name: "乙", Count: 1999, Type: types.MonsterTypeDefault},
	}
	if !IsLimitReached(monsters, types.MonsterTypeElite) {
		t.Errorf("精英怪 400/400 应判定已达上限")
	}
	if IsLimitReached(monsters, types.MonsterTypeDefault) {
		t.Errorf("小怪 1999/2000 不应判定已达上限")
	}
	if IsLimitReached(nil, types.MonsterTypeDefault) {
		t.Errorf("空记录不应判定已达上限")
	}
}

// #endregion

// TestMergeSettingsFloatingCaptureMirrorGreenScreen 验证绿幕底色开关默认关闭且按磁盘存储值合并
func TestMergeSettingsFloatingCaptureMirrorGreenScreen(t *testing.T) {
	if DefaultSettings().FloatingCaptureMirrorGreenScreen {
		t.Error("默认不应开启采集镜像绿幕底色")
	}
	merged := MergeSettings(types.Settings{FloatingCaptureMirrorGreenScreen: true})
	if !merged.FloatingCaptureMirrorGreenScreen {
		t.Error("磁盘开启绿幕底色后 MergeSettings 应保持 true")
	}
	mergedOff := MergeSettings(types.Settings{FloatingCaptureMirrorGreenScreen: false})
	if mergedOff.FloatingCaptureMirrorGreenScreen {
		t.Error("磁盘关闭绿幕底色后 MergeSettings 应保持 false")
	}
}
