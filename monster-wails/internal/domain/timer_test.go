package domain

import (
	"testing"
	"time"

	"monster-wails/internal/types"
)

// #region 计时器状态机测试

// timerTestSleep 状态流转测试的等待时长（远大于调度抖动，保证断言稳定）
const timerTestSleep = 20 * time.Millisecond

func TestTimer_StartPauseResumeStop(t *testing.T) {
	timer := NewTimer()
	// 初始为空闲
	if state := timer.State(); state.Mode != types.TimerModeIdle || state.ElapsedMs != 0 {
		t.Errorf("初始状态 = %+v，期望 idle 且 0ms", state)
	}
	// 开始计时
	if state := timer.Start(); state.Mode != types.TimerModeRunning {
		t.Errorf("Start 后模式 = %s，期望 running", state.Mode)
	}
	time.Sleep(timerTestSleep)
	// 暂停：时长被保留
	paused := timer.Pause()
	if paused.Mode != types.TimerModePaused {
		t.Errorf("Pause 后模式 = %s，期望 paused", paused.Mode)
	}
	if paused.ElapsedMs < timerTestSleep.Milliseconds() {
		t.Errorf("暂停时长 = %dms，期望 >= %dms", paused.ElapsedMs, timerTestSleep.Milliseconds())
	}
	// 暂停期间时长不增长
	time.Sleep(timerTestSleep)
	if again := timer.State(); again.ElapsedMs != paused.ElapsedMs {
		t.Errorf("暂停期间时长变化：%d -> %d", paused.ElapsedMs, again.ElapsedMs)
	}
	// 继续：在暂停值基础上累加
	resumed := timer.Resume()
	if resumed.Mode != types.TimerModeRunning || resumed.ElapsedMs != paused.ElapsedMs {
		t.Errorf("Resume 后状态 = %+v，期望 running 且时长 %dms", resumed, paused.ElapsedMs)
	}
	time.Sleep(timerTestSleep)
	// 停止：模式归 idle，时长为最终值
	stopped := timer.Stop()
	if stopped.Mode != types.TimerModeIdle {
		t.Errorf("Stop 后模式 = %s，期望 idle", stopped.Mode)
	}
	if stopped.ElapsedMs < 2*timerTestSleep.Milliseconds() {
		t.Errorf("最终时长 = %dms，期望 >= %dms", stopped.ElapsedMs, 2*timerTestSleep.Milliseconds())
	}
}

func TestTimer_ResetKeepsElapsed(t *testing.T) {
	timer := NewTimer()
	timer.Start()
	time.Sleep(timerTestSleep)
	// 重置：模式归 idle，已运行时长保留显示（与 React 版一致）
	reset := timer.Reset()
	if reset.Mode != types.TimerModeIdle {
		t.Errorf("Reset 后模式 = %s，期望 idle", reset.Mode)
	}
	if reset.ElapsedMs < timerTestSleep.Milliseconds() {
		t.Errorf("Reset 后时长 = %dms，期望保留 >= %dms", reset.ElapsedMs, timerTestSleep.Milliseconds())
	}
	// 重置后开始新计时，时长从零开始
	started := timer.Start()
	if started.ElapsedMs != 0 {
		t.Errorf("重新计时后时长 = %dms，期望 0", started.ElapsedMs)
	}
}

// #endregion
