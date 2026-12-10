//go:build windows

package hotkey

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// #region Win32 常量与入口

const (
	// wmHotkey 全局热键消息
	wmHotkey = 0x0312
	// wmQuit 退出消息循环
	wmQuit = 0x0012
	// modNoRepeat 按住不重复触发
	modNoRepeat = 0x4000
)

// user32 系统调用入口
var user32 = syscall.NewLazyDLL("user32.dll")

var (
	procRegisterHotKey     = user32.NewProc("RegisterHotKeyW")
	procUnregisterHotKey   = user32.NewProc("UnregisterHotKey")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procPostThreadMessageW = user32.NewProc("PostThreadMessageW")
	procGetCurrentThreadId = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId")
)

// winMsg MSG 结构（GetMessageW 出参）
type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
	private uint32
}

// #endregion

// #region Windows 管理器实现

// windowsManager 基于 RegisterHotKey 的管理器（消息循环运行在独立线程）
type windowsManager struct {
	// onAction 动作回调
	onAction func(actionID uint32)
	// mu 注册表互斥
	mu sync.Mutex
	// actions 热键 ID 到动作的映射
	actions map[int32]uint32
	// threadID 消息循环线程 ID（0 表示未启动）
	threadID uint32
	// quit 关闭信号通道
	quit chan struct{}
}

// newPlatformManager 创建 Windows 管理器
func newPlatformManager(onAction func(actionID uint32)) Manager {
	return &windowsManager{onAction: onAction, actions: map[int32]uint32{}, quit: make(chan struct{})}
}

// Register 注册热键（先注销旧注册）
func (m *windowsManager) Register(bindings map[uint32]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unregisterAllLocked()
	if len(bindings) == 0 {
		return nil
	}
	if m.threadID == 0 {
		go m.messageLoop()
		// 等待线程就绪（threadID 由消息循环写入）
		for m.threadID == 0 {
			runtime.Gosched()
		}
	}
	for actionID, combo := range bindings {
		mainKey, modifiers, err := comboParts(combo)
		if err != nil {
			return err
		}
		hotkeyID := int32(actionID)
		mods := platformModifiers(modifiers, false) | modNoRepeat
		result, _, _ := procRegisterHotKey.Call(0, uintptr(hotkeyID), uintptr(mods), uintptr(keyTable[mainKey].Windows))
		if result == 0 {
			m.unregisterAllLocked()
			return errRegisterFailed(combo)
		}
		m.actions[hotkeyID] = actionID
	}
	return nil
}

// errRegisterFailed 构造注册失败错误（组合键可能已被其他程序占用）
func errRegisterFailed(combo string) error {
	return fmt.Errorf("注册快捷键失败（可能已被占用）：%s", combo)
}

// unregisterAllLocked 注销全部已注册热键（持锁调用）
func (m *windowsManager) unregisterAllLocked() {
	for hotkeyID := range m.actions {
		procUnregisterHotKey.Call(0, uintptr(hotkeyID))
		delete(m.actions, hotkeyID)
	}
}

// messageLoop 独立线程消息循环（热键消息投递到本线程队列）
func (m *windowsManager) messageLoop() {
	runtime.LockOSThread()
	m.mu.Lock()
	id, _, _ := procGetCurrentThreadId.Call()
	m.threadID = uint32(id)
	m.mu.Unlock()
	var msg winMsg
	for {
		result, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) <= 0 || msg.message == wmQuit {
			return
		}
		if msg.message != wmHotkey {
			continue
		}
		m.mu.Lock()
		actionID, ok := m.actions[int32(msg.wParam)]
		m.mu.Unlock()
		if ok {
			m.onAction(actionID)
		}
	}
}

// Close 注销全部热键并退出消息循环
func (m *windowsManager) Close() error {
	m.mu.Lock()
	m.unregisterAllLocked()
	threadID := m.threadID
	m.mu.Unlock()
	if threadID != 0 {
		procPostThreadMessageW.Call(uintptr(threadID), wmQuit, 0, 0)
	}
	return nil
}

// #endregion
