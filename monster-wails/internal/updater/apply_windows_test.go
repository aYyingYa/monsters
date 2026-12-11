//go:build windows

package updater

import (
	"strings"
	"testing"
)

// #region Windows 替换脚本回归测试

func TestWindowsApplyScript(t *testing.T) {
	for _, required := range []string{"WaitForExit", "Copy-Item", "Start-Process", "Get-Process", "update-bak", "monster-update.log"} {
		if !strings.Contains(windowsApplyScript, required) {
			t.Errorf("PowerShell 替换脚本缺少关键步骤 %s", required)
		}
	}
	for _, forbidden := range []string{"findstr", "timeout", "tasklist"} {
		if strings.Contains(windowsApplyScript, forbidden) {
			t.Errorf("替换脚本不应再依赖控制台命令 %s（避免无控制台环境下弹黑框或卡死）", forbidden)
		}
	}
	if createNoWindow != 0x08000000 {
		t.Errorf("createNoWindow 应为 CREATE_NO_WINDOW (0x08000000)，得到 %#x", createNoWindow)
	}
}

// #endregion
