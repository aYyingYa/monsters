//go:build !windows && !darwin

package notify

import "time"

// notifyPlatform 不支持平台：静默忽略
func notifyPlatform(_ string, _ string, _ time.Duration) error { return nil }
