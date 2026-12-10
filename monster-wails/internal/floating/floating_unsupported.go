//go:build !darwin && !windows

package floating

import "errors"

// #region 未支持平台的浮窗兜底实现

// SetClickThrough 当前平台不支持鼠标穿透
func SetClickThrough(enabled bool) error {
	return errors.New("当前平台暂不支持浮窗鼠标穿透")
}

// ConfigureWindow 当前平台无需额外浮窗配置
func ConfigureWindow() {}

// GetWindowPosition 当前平台不支持原生浮窗坐标读取
func GetWindowPosition() (int, int, error) {
	return 0, 0, errors.New("当前平台暂不支持原生浮窗定位")
}

// SetWindowPosition 当前平台不支持原生浮窗移动
func SetWindowPosition(x, y int) error {
	return errors.New("当前平台暂不支持原生浮窗定位")
}

// CenterWindow 当前平台不支持原生浮窗居中
func CenterWindow() error {
	return errors.New("当前平台暂不支持原生浮窗定位")
}

// #endregion
