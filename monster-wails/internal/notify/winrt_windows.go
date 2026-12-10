//go:build windows

package notify

import (
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
)

// #region WinRT Toast 常量与激活标识

const (
	// roInitMultiThreaded WinRT 多线程套间初始化模式
	roInitMultiThreaded = 1
	// xmlDocumentClass WinRT XML 文档运行时类名
	xmlDocumentClass = "Windows.Data.Xml.Dom.XmlDocument"
	// toastNotificationClass WinRT Toast 通知运行时类名
	toastNotificationClass = "Windows.UI.Notifications.ToastNotification"
	// toastManagerClass WinRT Toast 管理器运行时类名
	toastManagerClass = "Windows.UI.Notifications.ToastNotificationManager"
)

var (
	iidXmlDocumentIO        = ole.NewGUID("{6cd0e74e-ee65-4489-9ebf-ca43e87ba637}")
	iidToastFactory         = ole.NewGUID("{04124b20-82c6-4229-b109-fd9ed4662b53}")
	iidToastManagerStatics  = ole.NewGUID("{d6f5f569-d40d-407c-8989-88cab42cfd14}")
	iidToastManagerForUser  = ole.NewGUID("{79ab57f6-43fe-487b-8a7f-99567200ae94}")
	combaseDLL              = syscall.NewLazyDLL("combase.dll")
	procRoInitialize        = combaseDLL.NewProc("RoInitialize")
	procRoUninitialize      = combaseDLL.NewProc("RoUninitialize")
	procWindowsCreateString = combaseDLL.NewProc("WindowsCreateString")
	procWindowsDeleteString = combaseDLL.NewProc("WindowsDeleteString")
)

// #endregion

// #region WinRT 通知展示与定时收起

// showToastAndAutoHide 通过 WinRT COM 展示 Toast，保持引用 duration 后调用 Hide 自动收起
func showToastAndAutoHide(xml string, duration time.Duration) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	initialized, err := initWinRTThread()
	if err != nil {
		return err
	}
	if initialized {
		defer procRoUninitialize.Call()
	}
	xmlDoc, err := createXmlDocument(xml)
	if err != nil {
		return err
	}
	defer xmlDoc.Release()
	toastObj, err := createToastNotification(xmlDoc)
	if err != nil {
		return err
	}
	defer toastObj.Release()
	notifier, err := createToastNotifier(AppID)
	if err != nil {
		return err
	}
	defer notifier.Release()
	// IToastNotifier vtable: 0-5 IInspectable, 6=Show, 7=Hide
	if hr := comCallIns(notifier, 6, uintptr(unsafe.Pointer(toastObj))); hr != 0 {
		return fmt.Errorf("ToastNotifier.Show 失败: 0x%x", hr)
	}
	if duration > 0 {
		time.Sleep(duration)
		if hr := comCallIns(notifier, 7, uintptr(unsafe.Pointer(toastObj))); hr != 0 {
			logf("notify: ToastNotifier.Hide 返回 0x%x", uint32(hr))
		}
	}
	return nil
}

// createXmlDocument 激活 WinRT XmlDocument 并加载 Toast XML
func createXmlDocument(xml string) (*ole.IInspectable, error) {
	doc, err := ole.RoActivateInstance(xmlDocumentClass)
	if err != nil {
		return nil, fmt.Errorf("激活 XmlDocument 失败: %w", err)
	}
	io, err := queryInspectable(doc, iidXmlDocumentIO)
	if err != nil {
		doc.Release()
		return nil, err
	}
	defer io.Release()
	hStr, err := newHString(xml)
	if err != nil {
		doc.Release()
		return nil, err
	}
	defer deleteHString(hStr)
	// IXmlDocumentIO vtable: 6=LoadXml
	if hr := comCallIns(io, 6, uintptr(hStr)); hr != 0 {
		doc.Release()
		return nil, fmt.Errorf("XmlDocument.LoadXml 失败: 0x%x", hr)
	}
	return doc, nil
}

// createToastNotification 通过工厂创建 ToastNotification 实例
func createToastNotification(xmlDoc *ole.IInspectable) (*ole.IInspectable, error) {
	factory, err := ole.RoGetActivationFactory(toastNotificationClass, iidToastFactory)
	if err != nil {
		return nil, fmt.Errorf("获取 ToastNotification 工厂失败: %w", err)
	}
	defer factory.Release()
	var toastObj *ole.IInspectable
	// IToastNotificationFactory vtable: 6=CreateToastNotification
	if hr := comCallIns(factory, 6, uintptr(unsafe.Pointer(xmlDoc)), uintptr(unsafe.Pointer(&toastObj))); hr != 0 {
		return nil, fmt.Errorf("CreateToastNotification 失败: 0x%x", hr)
	}
	return toastObj, nil
}

// createToastNotifier 获取默认 ToastNotificationManager 并按 AppID 创建 ToastNotifier
func createToastNotifier(appID string) (*ole.IInspectable, error) {
	statics, err := ole.RoGetActivationFactory(toastManagerClass, iidToastManagerStatics)
	if err != nil {
		return nil, fmt.Errorf("获取 ToastNotificationManager 失败: %w", err)
	}
	defer statics.Release()
	var manager *ole.IInspectable
	// IToastNotificationManagerStatics vtable: 6=GetDefault（首参必须为工厂自身 this）
	if hr := comCallIns(statics, 6, uintptr(unsafe.Pointer(&manager))); hr != 0 {
		return nil, fmt.Errorf("ToastNotificationManager.GetDefault 失败: 0x%x", hr)
	}
	defer manager.Release()
	managerForUser, err := queryInspectable(manager, iidToastManagerForUser)
	if err != nil {
		return nil, err
	}
	defer managerForUser.Release()
	appIDHStr, err := newHString(appID)
	if err != nil {
		return nil, err
	}
	defer deleteHString(appIDHStr)
	var notifier *ole.IInspectable
	// IToastNotificationManagerForUser vtable: 6=CreateToastNotifier, 7=CreateToastNotifierWithId
	if hr := comCallIns(managerForUser, 7, uintptr(appIDHStr), uintptr(unsafe.Pointer(&notifier))); hr != 0 {
		return nil, fmt.Errorf("CreateToastNotifierWithId(%q) 失败: 0x%x", appID, hr)
	}
	return notifier, nil
}

// #endregion

// #region WinRT / COM 公共辅助函数

// initWinRTThread 在当前线程初始化 WinRT；返回是否需要配对 RoUninitialize
func initWinRTThread() (bool, error) {
	hr, _, _ := procRoInitialize.Call(roInitMultiThreaded)
	switch uint32(hr) {
	case 0, 1: // S_OK / S_FALSE
		return true, nil
	case rpcEChangedMode: // 线程已按 STA 初始化，可直接调用 WinRT
		return false, nil
	default:
		return false, fmt.Errorf("RoInitialize 失败: 0x%x", uint32(hr))
	}
}

// queryInspectable 查询 WinRT 对象的指定接口
func queryInspectable(ins *ole.IInspectable, iid *ole.GUID) (*ole.IInspectable, error) {
	var out *ole.IInspectable
	if hr := comCallIns(ins, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out))); hr != 0 {
		return nil, fmt.Errorf("WinRT QueryInterface 失败: 0x%x", hr)
	}
	if out == nil {
		return nil, fmt.Errorf("WinRT QueryInterface 返回空接口")
	}
	return out, nil
}

// newHString 按 UTF-16 code unit 长度创建 WinRT HString（支持中文与 emoji）
func newHString(value string) (uintptr, error) {
	u16 := syscall.StringToUTF16(value)
	var hStr uintptr
	hr, _, _ := procWindowsCreateString.Call(
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&hStr)),
	)
	if hr != 0 {
		return 0, fmt.Errorf("WindowsCreateString 失败: 0x%x", uint32(hr))
	}
	return hStr, nil
}

// deleteHString 释放 WinRT HString
func deleteHString(hStr uintptr) {
	if hStr != 0 {
		_, _, _ = procWindowsDeleteString.Call(hStr)
	}
}

// comCallIns 按索引调用 IInspectable vtable 方法（自动将 this 作为首参）
func comCallIns(ins *ole.IInspectable, index uintptr, args ...uintptr) uint32 {
	vt := (*[16]uintptr)(unsafe.Pointer(ins.RawVTable))
	allArgs := make([]uintptr, 0, len(args)+1)
	allArgs = append(allArgs, uintptr(unsafe.Pointer(ins)))
	allArgs = append(allArgs, args...)
	return comInvoke(vt[index], allArgs...)
}

// comInvoke 按 Win64 ABI 调用 COM/WinRT 函数指针（首参固定为接口 this 指针）
func comInvoke(fn uintptr, args ...uintptr) uint32 {
	hr, _, _ := syscall.SyscallN(fn, args...)
	return uint32(hr)
}

// #endregion
