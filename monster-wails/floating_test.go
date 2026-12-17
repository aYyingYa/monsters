package main

import (
	"sync"
	"testing"

	"monster-wails/internal/types"
)

// #region 浮窗启动参数解析测试

func TestParentProcessID(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want int
	}{
		{name: "正常携带父进程 PID", args: []string{"--floating", "--parent-pid=12345"}, want: 12345},
		{name: "未携带父进程 PID 回退心跳检测", args: []string{"--floating"}, want: 0},
		{name: "非法 PID 回退心跳检测", args: []string{"--floating", "--parent-pid=abc"}, want: 0},
		{name: "负数 PID 回退心跳检测", args: []string{"--floating", "--parent-pid=-5"}, want: 0},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := parentProcessID(item.args); got != item.want {
				t.Errorf("parentProcessID(%v) = %d，期望 %d", item.args, got, item.want)
			}
		})
	}
}

// #endregion

// #region 计时快照并发落盘测试

func TestApp_PersistTimerStateConcurrentWithPause(t *testing.T) {
	app := newTestApp(t)
	values := eliteForm("浊水", "27")
	app.SetTimerFormSnapshot(&values)

	const (
		rounds          = 20
		writersPerRound = 20
	)
	for round := 0; round < rounds; round++ {
		app.TimerStart()
		var wg sync.WaitGroup
		for i := 0; i < writersPerRound; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				app.persistTimerState()
			}()
		}
		app.TimerPause()
		wg.Wait()

		stored, err := app.store.LoadTimerState()
		if err != nil || stored == nil {
			t.Fatalf("第 %d 轮读取落盘计时状态失败: %v", round, err)
		}
		if stored.Mode != types.TimerModePaused {
			t.Fatalf("第 %d 轮暂停后落盘模式 = %q，期望 paused（旧 running 快照覆盖了暂停状态）", round, stored.Mode)
		}
		app.TimerReset()
	}
}

// #endregion
