package domain

import (
	"sync"
	"time"

	"monster-wails/internal/types"
)

// #region 计时器状态机

// Timer 怪物击杀计时器（状态机唯一事实源，前端按快照插值显示）
type Timer struct {
	// mu 并发互斥锁
	mu sync.Mutex
	// mode 当前模式
	mode types.TimerMode
	// startTime 本轮起始时刻（running 时有效）
	startTime time.Time
	// elapsedMs 非 running 状态下的已运行毫秒数（paused 暂停值 / stop 最终值 / idle 保留值）
	elapsedMs int64
}

// NewTimer 创建空闲状态的计时器
func NewTimer() *Timer {
	return &Timer{mode: types.TimerModeIdle}
}

// elapsedLocked 计算当前已运行毫秒数（持锁状态调用）
func (t *Timer) elapsedLocked(now time.Time) int64 {
	if t.mode == types.TimerModeRunning {
		return now.Sub(t.startTime).Milliseconds()
	}
	return t.elapsedMs
}

// snapshotLocked 生成状态快照（持锁状态调用）
func (t *Timer) snapshotLocked(now time.Time) types.TimerState {
	return types.TimerState{
		Mode:       t.mode,
		ElapsedMs:  t.elapsedLocked(now),
		SnapshotAt: now.UnixMilli(),
	}
}

// Start 开始计时（清零重新计）
func (t *Timer) Start() types.TimerState {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	t.mode = types.TimerModeRunning
	t.startTime = now
	t.elapsedMs = 0
	return t.snapshotLocked(now)
}

// Pause 暂停计时（保留已运行时长；仅运行中生效，重复调用幂等）
func (t *Timer) Pause() types.TimerState {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if t.mode != types.TimerModeRunning {
		return t.snapshotLocked(now)
	}
	t.elapsedMs = t.elapsedLocked(now)
	t.mode = types.TimerModePaused
	return t.snapshotLocked(now)
}

// Resume 继续计时（在暂停值基础上累加；仅暂停中生效，避免运行中重复调用回退起始时刻）
func (t *Timer) Resume() types.TimerState {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if t.mode != types.TimerModePaused {
		return t.snapshotLocked(now)
	}
	t.startTime = now.Add(-time.Duration(t.elapsedMs) * time.Millisecond)
	t.mode = types.TimerModeRunning
	return t.snapshotLocked(now)
}

// Stop 停止计时并返回最终用时（模式归 idle，时长保留为最终值）
func (t *Timer) Stop() types.TimerState {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	t.elapsedMs = t.elapsedLocked(now)
	t.mode = types.TimerModeIdle
	return t.snapshotLocked(now)
}

// Reset 重置计时器：停止计时并清零已运行时长，回到空闲初始状态
func (t *Timer) Reset() types.TimerState {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	t.mode = types.TimerModeIdle
	t.startTime = time.Time{}
	t.elapsedMs = 0
	return t.snapshotLocked(now)
}

// State 当前状态快照
func (t *Timer) State() types.TimerState {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.snapshotLocked(time.Now())
}

// #endregion
