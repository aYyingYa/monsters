//go:build windows

package notify

import (
	"git.sr.ht/~jackmordaunt/go-toast/v2"
)

// notifyPlatform Windows：toast 通知
func notifyPlatform(title string, message string) {
	notification := toast.Notification{
		AppID: AppID,
		Title: title,
		Body:  message,
	}
	// 通知失败不阻塞业务
	_ = notification.Push()
}
