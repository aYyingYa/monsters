//go:build darwin

package notify

import (
	"fmt"
	"os/exec"
	"time"
)

// notifyPlatform macOS：osascript 系统通知（展示时长由系统通知中心控制，忽略 duration）
func notifyPlatform(title string, message string, _ time.Duration) error {
	script := fmt.Sprintf("display notification %q with title %q", message, title)
	if err := exec.Command("osascript", "-e", script).Run(); err != nil {
		return fmt.Errorf("osascript 发送通知失败: %w", err)
	}
	return nil
}
