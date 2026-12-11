package windowutil

import (
	"os"
	"testing"
)

// #region 进程存活检测测试

func TestIsProcessAlive(t *testing.T) {
	if !IsProcessAlive(os.Getpid()) {
		t.Error("当前进程 PID 应判定为存活")
	}
	if IsProcessAlive(0) || IsProcessAlive(-1) {
		t.Error("非正数 PID 应判定为不存活")
	}
	if IsProcessAlive(99999999) {
		t.Error("不存在的超大 PID 应判定为不存活")
	}
}

// #endregion
