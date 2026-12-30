//go:build !windows

package floating

import "time"

// #region 非 Windows 平台采集镜像窗口与门控占位实现

// CaptureMirrorGate 非 Windows 平台空门控占位结构（方法均安全空实现）
type CaptureMirrorGate struct{}

// EnsureCaptureMirrorGate 非 Windows 平台无需 Win32 门控事件（返回 nil，后续方法对 nil 安全空实现）
func EnsureCaptureMirrorGate(current *CaptureMirrorGate) (*CaptureMirrorGate, error) {
	return current, nil
}

// IsOpen 非 Windows 平台门控恒为关闭
func (g *CaptureMirrorGate) IsOpen() bool {
	return false
}

// AckOpen 非 Windows 平台空实现
func (g *CaptureMirrorGate) AckOpen() {}

// ResetAck 非 Windows 平台空实现
func (g *CaptureMirrorGate) ResetAck() {}

// CloseGateSignal 非 Windows 平台空实现
func (g *CaptureMirrorGate) CloseGateSignal() {}

// ResolveOpenState 非 Windows 平台门控恒关闭且不触发强关（跨平台看门狗编译占位）
func (g *CaptureMirrorGate) ResolveOpenState(maxLegacyOpenDuration time.Duration) (bool, bool) {
	return false, false
}

// SuppressTaskbarButton 非 Windows 平台空实现
func (g *CaptureMirrorGate) SuppressTaskbarButton() error {
	return nil
}

// Close 非 Windows 平台空实现
func (g *CaptureMirrorGate) Close() {}

// ConfigureCaptureMirrorWindow 非 Windows 平台无需 Win32 离屏样式配置（跨平台编译占位）
func ConfigureCaptureMirrorWindow(gateOpen bool) error {
	return nil
}

// #endregion
