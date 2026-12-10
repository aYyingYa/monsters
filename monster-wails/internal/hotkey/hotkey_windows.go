//go:build windows

package hotkey

import (
	"errors"
	"fmt"
	"log"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// #region Win32 常量与入口

const (
	// wmHotkey 全局热键消息
	wmHotkey = 0x0312
	// wmQuit 退出消息循环
	wmQuit = 0x0012
	// wmAppSyncHotkeys 自定义消息：在消息循环线程上应用待处理的注册/注销请求
	wmAppSyncHotkeys = 0x8001
	// pmNoRemove PeekMessage 不移除消息标志（仅用于强制创建线程消息队列）
	pmNoRemove = 0x0000
	// modNoRepeat 按住不重复触发
	modNoRepeat = 0x4000
	// syncRequestBuffer 注册请求通道缓冲容量
	syncRequestBuffer = 8
	// registerTimeout 热键注册超时时间（防止消息循环异常时永久阻塞调用方）
	registerTimeout = 2 * time.Second
)

// user32 系统调用入口
var (
	user32                 = syscall.NewLazyDLL("user32.dll")
	procRegisterHotKey     = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey   = user32.NewProc("UnregisterHotKey")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procPostThreadMessageW = user32.NewProc("PostThreadMessageW")
	procPeekMessageW       = user32.NewProc("PeekMessageW")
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

// hotkeySyncRequest 待同步到消息循环线程的注册请求
type hotkeySyncRequest struct {
	// bindings 动作 ID 到组合键的映射（空表示全部注销）
	bindings map[uint32]string
	// done 执行结果回传通道（缓冲 1，消息循环线程不阻塞）
	done chan error
}

// #endregion

// #region Windows 管理器实现

// windowsManager 基于 RegisterHotKey 的管理器（注册/注销与消息循环严格运行在同一个锁定 OS 线程）
type windowsManager struct {
	// onAction 动作回调
	onAction func(actionID uint32)
	// mu 线程 ID 读写互斥锁（等待线程就绪或执行结果时绝不持锁，避免死锁）
	mu sync.Mutex
	// actions 已注册动作表（仅消息循环线程读写）
	actions map[int32]uint32
	// requests 待同步请求队列（消息循环线程串行消费）
	requests chan *hotkeySyncRequest
	// threadID 消息循环 OS 线程 ID（0 表示未启动，由 mu 保护）
	threadID uint32
	// startOnce 消息循环仅启动一次
	startOnce sync.Once
	// ready 消息循环线程就绪信号（关闭后 threadID 可读）
	ready chan struct{}
}

// newPlatformManager 创建 Windows 管理器
func newPlatformManager(onAction func(actionID uint32)) Manager {
	return &windowsManager{
		onAction: onAction,
		actions:  map[int32]uint32{},
		requests: make(chan *hotkeySyncRequest, syncRequestBuffer),
		ready:    make(chan struct{}),
	}
}

// Register 注册热键（投递到消息循环线程执行并等待结果，支持重复调用先注销旧注册）
func (m *windowsManager) Register(bindings map[uint32]string) error {
	req := &hotkeySyncRequest{bindings: bindings, done: make(chan error, 1)}
	m.startOnce.Do(func() {
		go m.messageLoop()
	})
	// 等待消息循环线程就绪（此处不持有 m.mu，避免与 messageLoop 启动互斥死锁）
	<-m.ready

	m.requests <- req
	m.mu.Lock()
	threadID := m.threadID
	m.mu.Unlock()

	// 唤醒消息循环线程处理请求；线程消息队列会唤醒阻塞中的 GetMessageW
	result, _, _ := procPostThreadMessageW.Call(uintptr(threadID), wmAppSyncHotkeys, 0, 0)
	if result == 0 {
		return errors.New("投递热键同步消息失败")
	}
	select {
	case err := <-req.done:
		return err
	case <-time.After(registerTimeout):
		return errors.New("热键注册超时")
	}
}

// Close 注销全部热键并退出消息循环
func (m *windowsManager) Close() error {
	m.mu.Lock()
	threadID := m.threadID
	m.mu.Unlock()
	if threadID == 0 {
		return nil
	}
	// 先在消息循环线程注销热键，再退出消息循环
	_ = m.Register(nil)
	procPostThreadMessageW.Call(uintptr(threadID), wmQuit, 0, 0)
	return nil
}

// applyBindings 在消息循环线程上执行注销旧热键并注册新热键（线程安全由单线程串行保证）
func (m *windowsManager) applyBindings(bindings map[uint32]string) error {
	for hotkeyID := range m.actions {
		procUnregisterHotKey.Call(0, uintptr(hotkeyID))
		delete(m.actions, hotkeyID)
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
			for registeredID := range m.actions {
				procUnregisterHotKey.Call(0, uintptr(registeredID))
				delete(m.actions, registeredID)
			}
			return errRegisterFailed(combo)
		}
		m.actions[hotkeyID] = actionID
	}
	return nil
}

// drainPending 依次取出并执行队列中的待处理请求（消息循环线程调用）
func (m *windowsManager) drainPending() {
	for {
		select {
		case req := <-m.requests:
			req.done <- m.applyBindings(req.bindings)
		default:
			return
		}
	}
}

// messageLoop 独立 OS 线程消息循环（RegisterHotKey 与 GetMessageW 同线程，确保 WM_HOTKEY 正确投递）
func (m *windowsManager) messageLoop() {
	// 兜底捕获热键线程 panic，防止后台异常导致整个应用闪退
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("热键消息循环异常恢复: %v", recovered)
		}
	}()
	runtime.LockOSThread()
	// 先调用一次 user32 的 PeekMessageW 强制创建本线程消息队列，避免 PostThreadMessageW 在队列创建前投递失败
	var initMsg winMsg
	procPeekMessageW.Call(uintptr(unsafe.Pointer(&initMsg)), 0, 0, 0, pmNoRemove)
	id, _, _ := procGetCurrentThreadId.Call()
	m.mu.Lock()
	m.threadID = uint32(id)
	m.mu.Unlock()
	close(m.ready)

	var msg winMsg
	for {
		result, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) <= 0 || msg.message == wmQuit {
			return
		}
		if msg.message == wmAppSyncHotkeys {
			m.drainPending()
			continue
		}
		if msg.message != wmHotkey {
			continue
		}
		if actionID, ok := m.actions[int32(msg.wParam)]; ok {
			m.onAction(actionID)
		}
	}
}

// errRegisterFailed 构造注册失败错误（组合键可能已被其他程序占用）
func errRegisterFailed(combo string) error {
	return fmt.Errorf("注册快捷键失败（可能已被占用）：%s", combo)
}

// #endregion
