//go:build darwin

package hotkey

import (
	"testing"
	"time"
)

// TestCarbonHotkey 人工联调测试：注册 Ctrl+F1 后由外部按下组合键验证 Carbon 注册与系统级触发。
// 用法：go test ./internal/hotkey/ -run TestCarbonHotkey -v（15 秒内按下 Ctrl+F1）
func TestCarbonHotkey(t *testing.T) {
	fired := make(chan uint32, 1)
	manager := New(func(actionID uint32) { fired <- actionID })
	defer manager.Close()
	if err := manager.Register(map[uint32]string{ActionTimerStart: "Ctrl+F1"}); err != nil {
		t.Fatalf("Register() err = %v", err)
	}
	t.Log("已注册 Ctrl+F1，请在 15 秒内按下该组合键")
	select {
	case actionID := <-fired:
		if actionID != ActionTimerStart {
			t.Errorf("动作 ID = %d，期望 %d", actionID, ActionTimerStart)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("15 秒内未捕获到热键触发")
	}
}
