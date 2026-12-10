//go:build !windows && !darwin

package hotkey

import "errors"

// noopManager 不支持平台的空实现（Linux 等）
type noopManager struct{}

// newPlatformManager 创建空实现管理器
func newPlatformManager(_ func(actionID uint32)) Manager {
	return &noopManager{}
}

// Register 空实现
func (m *noopManager) Register(_ map[uint32]string) error {
	return errors.New("当前平台不支持全局快捷键")
}

// Close 空实现
func (m *noopManager) Close() error {
	return nil
}
