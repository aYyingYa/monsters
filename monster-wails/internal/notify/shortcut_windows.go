//go:build windows

package notify

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/go-ole/go-ole"
)

// #region COM 常量、GUID 与结构体

const (
	// coinitApartmentThreaded STA 线程模型
	coinitApartmentThreaded = 0x2
	// coinitDisableOLE1DDE 禁用 OLE1 DDE
	coinitDisableOLE1DDE = 0x4
	// rpcEChangedMode 线程已按其他模型初始化（如 WinRT MTA），可直接复用
	rpcEChangedMode = 0x80010106
	// stgmRead 只读打开持久化文件
	stgmRead = 0x0
	// vtLPWSTR PROPVARIANT 宽字符串类型
	vtLPWSTR = 0x1f
	// maxShortcutPath 快捷方式目标路径缓冲区长度
	maxShortcutPath = 260
	// shcneUpdateItem 通知 Shell 单项更新
	shcneUpdateItem = 0x2000
	// shcnfPathW 路径参数为 UTF-16 字符串
	shcnfPathW = 0x0005
	// keySetValue 注册表写权限
	keySetValue = 0x0002
	// hkeyCurrentUser 当前用户注册表根键
	hkeyCurrentUser = 0x80000001
)

var (
	// clsidShellLink Shell 快捷方式 COM 类 ID
	clsidShellLink = ole.NewGUID("{00021401-0000-0000-C000-000000000046}")
	// iidIShellLinkW IShellLinkW 接口 ID
	iidIShellLinkW = ole.NewGUID("{000214F9-0000-0000-C000-000000000046}")
	// iidIPropertyStore IPropertyStore 接口 ID
	iidIPropertyStore = ole.NewGUID("{886D8EEB-8CF2-4446-8D02-CDBA1DBDCF99}")
	// iidIPersistFile IPersistFile 接口 ID
	iidIPersistFile = ole.NewGUID("{0000010B-0000-0000-C000-000000000046}")
	// pkeyAppUserModelID PKEY_AppUserModel_ID（fmtid=9F4C2855-9F79-4B39-A8D0-E1D42DE1D5F3, pid=5）
	pkeyAppUserModelID = propertyKey{
		fmtID: ole.GUID{
			Data1: 0x9F4C2855,
			Data2: 0x9F79,
			Data3: 0x4B39,
			Data4: [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3},
		},
		pid: 5,
	}
	ole32DLL            = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx  = ole32DLL.NewProc("CoInitializeEx")
	procCoUninitialize  = ole32DLL.NewProc("CoUninitialize")
	shell32DLL          = syscall.NewLazyDLL("shell32.dll")
	procSHChangeNotify  = shell32DLL.NewProc("SHChangeNotify")
	advapi32DLL         = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW   = advapi32DLL.NewProc("RegOpenKeyExW")
	procRegDeleteValueW = advapi32DLL.NewProc("RegDeleteValueW")
	procRegCloseKey     = advapi32DLL.NewProc("RegCloseKey")
)

// propertyKey Win32 PROPERTYKEY 内存布局
type propertyKey struct {
	fmtID ole.GUID
	pid   uint32
}

// propVariant Win32 PROPVARIANT 内存布局（x64 为 24 字节，VT_LPWSTR 指针位于偏移 8）
type propVariant struct {
	vt       uint16
	reserved [3]uint16
	ptr      *uint16
	extra    [8]byte
}

// #endregion

// #region 快捷方式写入与回读校验

// ensureAppShortcut 确保开始菜单快捷方式存在且 System.AppUserModel.ID 与目标路径正确（自动修复旧版残缺快捷方式）
func ensureAppShortcut(lnkPath, exePath string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	initialized, err := initCOMThread()
	if err != nil {
		return err
	}
	if initialized {
		defer procCoUninitialize.Call()
	}
	if err := os.MkdirAll(filepath.Dir(lnkPath), 0o700); err != nil {
		return fmt.Errorf("创建开始菜单目录失败: %w", err)
	}
	target, appID, err := readShortcut(lnkPath)
	if err == nil && !needsShortcutRepair(target, appID, exePath, AppID) {
		return nil
	}
	if err := writeShortcut(lnkPath, exePath); err != nil {
		return err
	}
	target, appID, err = readShortcut(lnkPath)
	if err != nil {
		return fmt.Errorf("回读快捷方式失败: %w", err)
	}
	if needsShortcutRepair(target, appID, exePath, AppID) {
		return fmt.Errorf("快捷方式校验不一致 (target=%q, appID=%q)", target, appID)
	}
	notifyShellShortcutUpdated(lnkPath)
	return nil
}

// initCOMThread 初始化当前线程 COM；返回是否需要配对 CoUninitialize
func initCOMThread() (bool, error) {
	hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded|coinitDisableOLE1DDE)
	switch uint32(hr) {
	case 0, 1: // S_OK / S_FALSE
		return true, nil
	case rpcEChangedMode: // 已被 WinRT 初始化为 MTA，无需重复初始化
		return false, nil
	default:
		return false, fmt.Errorf("CoInitializeEx 失败: 0x%x", uint32(hr))
	}
}

// readShortcut 读取快捷方式的目标路径与 AppUserModel.ID（不存在时返回错误）
func readShortcut(lnkPath string) (string, string, error) {
	link, err := ole.CreateInstance(clsidShellLink, iidIShellLinkW)
	if err != nil {
		return "", "", fmt.Errorf("创建 ShellLink 失败: %w", err)
	}
	defer link.Release()
	persist, err := queryCOMInterface(link, iidIPersistFile)
	if err != nil {
		return "", "", err
	}
	defer persist.Release()
	lnkPtr, err := syscall.UTF16PtrFromString(lnkPath)
	if err != nil {
		return "", "", err
	}
	if hr := comCall(persist, 5, uintptr(unsafe.Pointer(lnkPtr)), stgmRead); hr != 0 {
		return "", "", fmt.Errorf("加载快捷方式失败: 0x%x", hr)
	}
	target, err := readShortcutTarget(link)
	if err != nil {
		return "", "", err
	}
	appID, err := readShortcutAppID(link)
	if err != nil {
		return "", "", err
	}
	return target, appID, nil
}

// writeShortcut 通过 IShellLinkW + IPropertyStore 写入快捷方式与 AppUserModel.ID 并保存
func writeShortcut(lnkPath, exePath string) error {
	link, err := ole.CreateInstance(clsidShellLink, iidIShellLinkW)
	if err != nil {
		return fmt.Errorf("创建 ShellLink 失败: %w", err)
	}
	defer link.Release()
	exePtr, err := syscall.UTF16PtrFromString(exePath)
	if err != nil {
		return err
	}
	workDirPtr, err := syscall.UTF16PtrFromString(filepath.Dir(exePath))
	if err != nil {
		return err
	}
	descPtr, err := syscall.UTF16PtrFromString(AppDisplayName)
	if err != nil {
		return err
	}
	if hr := comCall(link, 20, uintptr(unsafe.Pointer(exePtr))); hr != 0 {
		return fmt.Errorf("SetPath 失败: 0x%x", hr)
	}
	if hr := comCall(link, 9, uintptr(unsafe.Pointer(workDirPtr))); hr != 0 {
		return fmt.Errorf("SetWorkingDirectory 失败: 0x%x", hr)
	}
	if hr := comCall(link, 7, uintptr(unsafe.Pointer(descPtr))); hr != 0 {
		return fmt.Errorf("SetDescription 失败: 0x%x", hr)
	}
	if hr := comCall(link, 17, uintptr(unsafe.Pointer(exePtr)), 0); hr != 0 {
		return fmt.Errorf("SetIconLocation 失败: 0x%x", hr)
	}
	store, err := queryCOMInterface(link, iidIPropertyStore)
	if err != nil {
		return err
	}
	defer store.Release()
	appIDPtr, err := syscall.UTF16PtrFromString(AppID)
	if err != nil {
		return err
	}
	pv := propVariant{vt: vtLPWSTR, ptr: appIDPtr}
	if hr := comCall(store, 6, uintptr(unsafe.Pointer(&pkeyAppUserModelID)), uintptr(unsafe.Pointer(&pv))); hr != 0 {
		return fmt.Errorf("写入 AppUserModel.ID 失败: 0x%x", hr)
	}
	if hr := comCall(store, 7); hr != 0 {
		return fmt.Errorf("提交属性存储失败: 0x%x", hr)
	}
	persist, err := queryCOMInterface(link, iidIPersistFile)
	if err != nil {
		return err
	}
	defer persist.Release()
	lnkPtr, err := syscall.UTF16PtrFromString(lnkPath)
	if err != nil {
		return err
	}
	if hr := comCall(persist, 6, uintptr(unsafe.Pointer(lnkPtr)), 1); hr != 0 {
		return fmt.Errorf("保存快捷方式失败: 0x%x", hr)
	}
	return nil
}

// #endregion

// #region COM 底层调用与旧注册表清理

// readShortcutTarget 调用 IShellLinkW::GetPath 读取目标路径
func readShortcutTarget(link *ole.IUnknown) (string, error) {
	buffer := make([]uint16, maxShortcutPath)
	if hr := comCall(link, 3, uintptr(unsafe.Pointer(&buffer[0])), maxShortcutPath, 0, 0); hr != 0 {
		return "", fmt.Errorf("GetPath 失败: 0x%x", hr)
	}
	return utf16PtrToString(&buffer[0]), nil
}

// readShortcutAppID 调用 IPropertyStore::GetValue 读取 AppUserModel.ID
func readShortcutAppID(link *ole.IUnknown) (string, error) {
	store, err := queryCOMInterface(link, iidIPropertyStore)
	if err != nil {
		return "", err
	}
	defer store.Release()
	var pv propVariant
	if hr := comCall(store, 5, uintptr(unsafe.Pointer(&pkeyAppUserModelID)), uintptr(unsafe.Pointer(&pv))); hr != 0 {
		return "", fmt.Errorf("GetValue(AppUserModel.ID) 失败: 0x%x", hr)
	}
	if pv.vt != vtLPWSTR || pv.ptr == nil {
		return "", nil
	}
	defer ole.CoTaskMemFree(uintptr(unsafe.Pointer(pv.ptr)))
	return utf16PtrToString(pv.ptr), nil
}

// queryCOMInterface 查询 COM 对象的其他接口
func queryCOMInterface(unk *ole.IUnknown, iid *ole.GUID) (*ole.IUnknown, error) {
	var out *ole.IUnknown
	if hr := comCall(unk, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out))); hr != 0 {
		return nil, fmt.Errorf("QueryInterface 失败: 0x%x", hr)
	}
	if out == nil {
		return nil, errors.New("QueryInterface 返回空接口")
	}
	return out, nil
}

// comCall 按索引调用 COM vtable 方法（最多 4 个参数）
func comCall(unk *ole.IUnknown, index uintptr, args ...uintptr) uint32 {
	var method uintptr
	vt := (*[32]uintptr)(unsafe.Pointer(unk.RawVTable))
	method = vt[index]
	var a, b, c, d uintptr
	if len(args) > 0 {
		a = args[0]
	}
	if len(args) > 1 {
		b = args[1]
	}
	if len(args) > 2 {
		c = args[2]
	}
	if len(args) > 3 {
		d = args[3]
	}
	return comInvoke(method, uintptr(unsafe.Pointer(unk)), a, b, c, d, 0)
}

// utf16PtrToString 将空终止 UTF-16 指针转换为 Go 字符串
func utf16PtrToString(ptr *uint16) string {
	if ptr == nil {
		return ""
	}
	length := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(ptr), length*2)) != 0 {
		length++
	}
	return string(utf16.Decode(unsafe.Slice(ptr, length)))
}

// notifyShellShortcutUpdated 通知 Windows Shell 快捷方式已更新
func notifyShellShortcutUpdated(lnkPath string) {
	lnkPtr, err := syscall.UTF16PtrFromString(lnkPath)
	if err != nil {
		return
	}
	_, _, _ = procSHChangeNotify.Call(shcneUpdateItem, shcnfPathW, uintptr(unsafe.Pointer(lnkPtr)), 0)
}

// clearLegacyActivator 清理旧版 go-toast SetAppData 写入的 CustomActivator，避免干扰快捷方式 AUMID 识别
func clearLegacyActivator() {
	subKey, err := syscall.UTF16PtrFromString(`SOFTWARE\Classes\AppUserModelId\` + AppID)
	if err != nil {
		return
	}
	var keyHandle uintptr
	hr, _, _ := procRegOpenKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subKey)), 0, keySetValue, uintptr(unsafe.Pointer(&keyHandle)))
	if hr != 0 {
		return
	}
	defer procRegCloseKey.Call(keyHandle)
	valueName, err := syscall.UTF16PtrFromString("CustomActivator")
	if err != nil {
		return
	}
	_, _, _ = procRegDeleteValueW.Call(keyHandle, uintptr(unsafe.Pointer(valueName)))
}

// #endregion
