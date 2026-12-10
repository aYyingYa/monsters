//go:build darwin

package notify

import (
	"fmt"
	"os/exec"
)

// notifyPlatform macOS：osascript 系统通知（无需签名/权限配置，通知中心展示）
func notifyPlatform(title string, message string) {
	script := fmt.Sprintf("display notification %q with title %q", message, title)
	// 通知失败不阻塞业务（如用户关闭脚本通知权限）
	_ = exec.Command("osascript", "-e", script).Run()
}
