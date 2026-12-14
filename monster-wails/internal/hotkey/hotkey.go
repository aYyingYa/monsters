// Package hotkey 提供跨平台全局快捷键：Windows 走 RegisterHotKey（纯 Go），
// macOS 走 Carbon RegisterEventHotKey（CGO 仅限 darwin 构建，不影响 Windows 交叉编译）。
// 组合键格式："Ctrl+Alt+F3"，主键仅支持 F1-F12 / 0-9 / A-Z，至少一个修饰键。
package hotkey

import (
	"errors"
	"fmt"
	"strings"
)

// #region 动作标识

const (
	// ActionTimerStart 开始计时动作
	ActionTimerStart uint32 = 1
	// ActionTimerPauseResume 暂停/继续计时动作
	ActionTimerPauseResume uint32 = 2
	// ActionTimerStop 结束并记录动作
	ActionTimerStop uint32 = 3
	// ActionTimerReset 重置计时动作（归零并取消记录）
	ActionTimerReset uint32 = 4
	// ActionToggleWorld 切换是否在本世界动作
	ActionToggleWorld uint32 = 5
	// ActionToggleMainWindow 切换主窗口显示/隐藏动作（隐藏时缩小至托盘）
	ActionToggleMainWindow uint32 = 6
)

// #endregion

// #region 键码表（语义键 → 平台虚拟键码）

// keyDef 语义键的双平台键码
type keyDef struct {
	// Windows 虚拟键码（VK）
	Windows uint32
	// Mac Carbon 虚拟键码（kVK）
	Mac uint16
}

// keyTable 主键码表（F1-F12、0-9、A-Z）
var keyTable = map[string]keyDef{
	"F1": {0x70, 0x7A}, "F2": {0x71, 0x78}, "F3": {0x72, 0x63}, "F4": {0x73, 0x76},
	"F5": {0x74, 0x60}, "F6": {0x75, 0x61}, "F7": {0x76, 0x62}, "F8": {0x77, 0x64},
	"F9": {0x78, 0x65}, "F10": {0x79, 0x6D}, "F11": {0x7A, 0x67}, "F12": {0x7B, 0x6F},
	"0": {0x30, 0x1D}, "1": {0x31, 0x12}, "2": {0x32, 0x13}, "3": {0x33, 0x14},
	"4": {0x34, 0x15}, "5": {0x35, 0x17}, "6": {0x36, 0x16}, "7": {0x37, 0x1A},
	"8": {0x38, 0x1C}, "9": {0x39, 0x19},
	"A": {0x41, 0x00}, "B": {0x42, 0x0B}, "C": {0x43, 0x08}, "D": {0x44, 0x02},
	"E": {0x45, 0x0E}, "F": {0x46, 0x03}, "G": {0x47, 0x05}, "H": {0x48, 0x04},
	"I": {0x49, 0x22}, "J": {0x4A, 0x26}, "K": {0x4B, 0x28}, "L": {0x4C, 0x25},
	"M": {0x4D, 0x2E}, "N": {0x4E, 0x2D}, "O": {0x4F, 0x1F}, "P": {0x50, 0x23},
	"Q": {0x51, 0x0C}, "R": {0x52, 0x0F}, "S": {0x53, 0x01}, "T": {0x54, 0x11},
	"U": {0x55, 0x20}, "V": {0x56, 0x09}, "W": {0x57, 0x0D}, "X": {0x58, 0x07},
	"Y": {0x59, 0x10}, "Z": {0x5A, 0x06},
}

// modifierDef 修饰键的双平台键码
type modifierDef struct {
	// Windows RegisterHotKey 修饰位
	Windows uint32
	// Mac Carbon 修饰位
	Mac uint32
}

// modifierTable 修饰键码表（顺序即规范化输出顺序）
var modifierTable = map[string]modifierDef{
	"Ctrl":  {0x0002, 0x1000},
	"Alt":   {0x0001, 0x0800},
	"Shift": {0x0004, 0x0200},
	"Meta":  {0x0008, 0x0100},
}

// ErrUnknownKey 无法识别的组合键（domain 校验后的二次防线）
var ErrUnknownKey = errors.New("无法识别的快捷键")

// comboParts 拆分组合键为主键与修饰键集合（输入须已通过 domain 校验）
func comboParts(combo string) (string, map[string]struct{}, error) {
	parts := strings.Split(combo, "+")
	mainKey := parts[len(parts)-1]
	if _, ok := keyTable[mainKey]; !ok {
		return "", nil, fmt.Errorf("%w：%s", ErrUnknownKey, combo)
	}
	modifiers := map[string]struct{}{}
	for _, item := range parts[:len(parts)-1] {
		if _, ok := modifierTable[item]; !ok {
			return "", nil, fmt.Errorf("%w：%s", ErrUnknownKey, combo)
		}
		modifiers[item] = struct{}{}
	}
	return mainKey, modifiers, nil
}

// platformModifiers 汇总修饰键位（isMac 选择平台）
func platformModifiers(modifiers map[string]struct{}, isMac bool) uint32 {
	total := uint32(0)
	for name, def := range modifierTable {
		if _, ok := modifiers[name]; !ok {
			continue
		}
		if isMac {
			total |= def.Mac
			continue
		}
		total |= def.Windows
	}
	return total
}

// #endregion

// #region 管理器接口

// Manager 全局快捷键管理器（Register 重复调用时先注销旧注册）
type Manager interface {
	// Register 注册动作快捷键映射（actionID → 组合键，空串跳过）
	Register(bindings map[uint32]string) error
	// Close 注销全部快捷键并停止监听
	Close() error
}

// New 创建平台管理器；onAction 在快捷键触发时于独立 goroutine 回调
func New(onAction func(actionID uint32)) Manager {
	return newPlatformManager(onAction)
}

// #endregion
