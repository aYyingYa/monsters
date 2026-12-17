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

func TestTimer_ResetStopsAndClearsElapsed(t *testing.T) {
	t.Run("运行中重置停止计时并归零", func(t *testing.T) {
		timer := NewTimer()
		timer.Start()
		time.Sleep(timerTestSleep)
		reset := timer.Reset()
		if reset.Mode != types.TimerModeIdle || reset.ElapsedMs != 0 {
			t.Errorf("运行中 Reset 后状态 = %+v，期望 idle 且 0ms", reset)
		}
		time.Sleep(timerTestSleep)
		if again := timer.State(); again.Mode != types.TimerModeIdle || again.ElapsedMs != 0 {
			t.Errorf("重置后计时应完全停止，得到 %+v", again)
		}
	})
	t.Run("暂停中重置归零并可重新开始", func(t *testing.T) {
		timer := NewTimer()
		timer.Start()
		time.Sleep(timerTestSleep)
		timer.Pause()
		reset := timer.Reset()
		if reset.Mode != types.TimerModeIdle || reset.ElapsedMs != 0 {
			t.Errorf("暂停中 Reset 后状态 = %+v，期望 idle 且 0ms", reset)
		}
		started := timer.Start()
		if started.Mode != types.TimerModeRunning || started.ElapsedMs != 0 {
			t.Errorf("重新计时后状态 = %+v，期望 running 且 0ms", started)
		}
	})
}

func TestTimer_InvalidTransitionGuard(t *testing.T) {
	t.Run("运行中重复继续不回退起始时刻", func(t *testing.T) {
		timer := NewTimer()
		timer.Start()
		time.Sleep(timerTestSleep)
		resumed := timer.Resume()
		if resumed.Mode != types.TimerModeRunning || resumed.ElapsedMs < timerTestSleep.Milliseconds() {
			t.Errorf("运行中重复 Resume 不应重置进度，得到 %+v", resumed)
		}
	})
	t.Run("空闲状态暂停不进入暂停态", func(t *testing.T) {
		timer := NewTimer()
		if state := timer.Pause(); state.Mode != types.TimerModeIdle || state.ElapsedMs != 0 {
			t.Errorf("空闲状态 Pause 应保持 idle 且 0ms，得到 %+v", state)
		}
	})
}

// #endregion
