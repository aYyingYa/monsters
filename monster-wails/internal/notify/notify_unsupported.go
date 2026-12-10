//go:build !windows && !darwin

package notify

// notifyPlatform 不支持平台：静默忽略
func notifyPlatform(_ string, _ string) {}
