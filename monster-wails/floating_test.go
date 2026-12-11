package main

import "testing"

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
