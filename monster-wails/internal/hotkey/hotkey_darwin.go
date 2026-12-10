//go:build darwin

package hotkey

/*
#cgo LDFLAGS: -framework Carbon
#include <Carbon/Carbon.h>
#include <stdint.h>

extern void goHotkeyHandler(uintptr_t actionId);

// hotkeyHandler Carbon 热键事件回调：提取动作 ID 转发给 Go
static OSStatus hotkeyHandler(EventHandlerCallRef nextHandler, EventRef event, void *userData) {
	EventHotKeyID hotKeyID;
	OSStatus err = GetEventParameter(event, kEventParamDirectObject, typeEventHotKeyID,
		NULL, sizeof(EventHotKeyID), NULL, &hotKeyID);
	if (err == noErr) {
		goHotkeyHandler((uintptr_t)hotKeyID.id);
	}
	return noErr;
}

// installHotkeyHandler 安装全局键盘事件处理器（幂等，首次调用生效）
static OSStatus installHotkeyHandler(void) {
	static EventHandlerRef handler = NULL;
	if (handler != NULL) {
		return noErr;
	}
	EventTypeSpec spec;
	spec.eventClass = kEventClassKeyboard;
	spec.eventKind = kEventHotKeyPressed;
	return InstallEventHandler(GetApplicationEventTarget(),
		NewEventHandlerUPP(hotkeyHandler), 1, &spec, NULL, &handler);
}

// registerCarbonHotkey 注册单个 Carbon 热键
static OSStatus registerCarbonHotkey(uint16_t keyCode, uint32_t modifiers, uintptr_t actionId, EventHotKeyRef *outRef) {
	EventHotKeyID hotKeyID;
	hotKeyID.signature = 'mstr';
	hotKeyID.id = (UInt32)actionId;
	return RegisterEventHotKey((UInt32)keyCode, modifiers, hotKeyID,
		GetApplicationEventTarget(), 0, outRef);
}
*/
import "C"

import (
	"errors"
	"fmt"
	"sync"
)

// #region macOS 管理器实现（Carbon 事件热键）

// darwinManager Carbon 热键管理器（回调发生在主运行循环线程，经通道转到派发 goroutine）
type darwinManager struct {
	// dispatch 动作派发通道（回调线程 → 消费 goroutine）
	dispatch chan uint32
	// mu 注册表互斥
	mu sync.Mutex
	// refs 动作 ID 到 Carbon 热键引用的映射
	refs map[uint32]C.EventHotKeyRef
}

// newPlatformManager 创建 macOS 管理器
func newPlatformManager(onAction func(actionID uint32)) Manager {
	manager := &darwinManager{dispatch: make(chan uint32, 16), refs: map[uint32]C.EventHotKeyRef{}}
	go func() {
		for actionID := range manager.dispatch {
			onAction(actionID)
		}
	}()
	activeDarwinManager = manager
	return manager
}

// activeDarwinManager 当前管理器（C 回调按动作 ID 路由到派发通道）
var activeDarwinManager *darwinManager

//export goHotkeyHandler
func goHotkeyHandler(actionID C.uintptr_t) {
	manager := activeDarwinManager
	if manager == nil {
		return
	}
	// 非阻塞投递：通道满时丢弃，避免阻塞 Carbon 事件循环
	select {
	case manager.dispatch <- uint32(actionID):
	default:
	}
}

// Register 注册热键（先注销旧注册）
func (m *darwinManager) Register(bindings map[uint32]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unregisterAllLocked()
	if len(bindings) == 0 {
		return nil
	}
	if err := C.installHotkeyHandler(); err != C.noErr {
		return errors.New("安装全局热键处理器失败")
	}
	for actionID, combo := range bindings {
		mainKey, modifiers, err := comboParts(combo)
		if err != nil {
			return err
		}
		var ref C.EventHotKeyRef
		mods := C.uint32_t(platformModifiers(modifiers, true))
		status := C.registerCarbonHotkey(C.uint16_t(keyTable[mainKey].Mac), mods, C.uintptr_t(actionID), &ref)
		if status != C.noErr {
			m.unregisterAllLocked()
			return fmt.Errorf("注册快捷键失败：%s（OSStatus=%d）", combo, int32(status))
		}
		m.refs[actionID] = ref
	}
	return nil
}

// unregisterAllLocked 注销全部已注册热键（持锁调用）
func (m *darwinManager) unregisterAllLocked() {
	for actionID, ref := range m.refs {
		C.UnregisterEventHotKey(ref)
		delete(m.refs, actionID)
	}
}

// Close 注销全部热键
func (m *darwinManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unregisterAllLocked()
	return nil
}

// #endregion
