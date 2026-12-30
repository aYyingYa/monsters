//go:build windows

package framebus

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

// #region Windows 命名文件映射常量与 API

const (
	// pageReadWrite 映射页保护属性 PAGE_READWRITE
	pageReadWrite uintptr = 0x04
	// fileMapRead 映射视图读访问权限 FILE_MAP_READ
	fileMapRead uintptr = 0x0004
	// fileMapWrite 映射视图写访问权限 FILE_MAP_WRITE
	fileMapWrite uintptr = 0x0002
	// mapDesiredAccess 映射视图读写访问权限组合
	mapDesiredAccess = fileMapRead | fileMapWrite
	// nullHandle 空指针/空句柄参数
	nullHandle uintptr = 0
	// mapOffsetHigh 映射文件偏移高位（32 位部分，固定为 0）
	mapOffsetHigh uintptr = 0
	// mapOffsetLow 映射文件偏移低位（从 0 开始映射整个映射对象）
	mapOffsetLow uintptr = 0
	// sizeHighDword 映射总大小高 32 位（16MB 小于 4GB 故为 0）
	sizeHighDword uintptr = 0
	// winZeroReturn UnmapViewOfFile / CloseHandle 返回 0 表示失败的哨兵值
	winZeroReturn uintptr = 0
)

var (
	// kernel32DLL Windows kernel32 动态库懒加载句柄
	kernel32DLL = syscall.NewLazyDLL("kernel32.dll")
	// procCreateFileMappingW CreateFileMappingW 过程地址
	procCreateFileMappingW = kernel32DLL.NewProc("CreateFileMappingW")
	// procMapViewOfFile MapViewOfFile 过程地址
	procMapViewOfFile = kernel32DLL.NewProc("MapViewOfFile")
	// procUnmapViewOfFile UnmapViewOfFile 过程地址
	procUnmapViewOfFile = kernel32DLL.NewProc("UnmapViewOfFile")
	// procCloseHandle CloseHandle 过程地址
	procCloseHandle = kernel32DLL.NewProc("CloseHandle")
)

// #endregion

// #region Windows 映射生命周期实现

// winCallErr 将 syscall 调用的 error 返回值归一化为真实错误（成功时 Call 也可能返回 Errno(0)）
func winCallErr(apiName string, callErr error) error {
	if errno, ok := callErr.(syscall.Errno); ok && errno != 0 {
		return fmt.Errorf("%s 失败: %w", apiName, errno)
	}
	return errors.New(apiName + " 失败（未知系统错误）")
}

// openPlatformMapping 创建或打开 Windows 命名文件映射并将视图包装为 Writer.buf
func openPlatformMapping(w *Writer) error {
	namePtr, err := syscall.UTF16PtrFromString(w.mappingName)
	if err != nil {
		return fmt.Errorf("映射名称转 UTF16 失败: %w", err)
	}
	invalidHandleValue := ^uintptr(0)
	handle, _, callErr := procCreateFileMappingW.Call(
		invalidHandleValue,
		nullHandle,
		pageReadWrite,
		sizeHighDword,
		uintptr(TotalMapBytes),
		uintptr(unsafe.Pointer(namePtr)),
	)
	if handle == 0 {
		return winCallErr("CreateFileMappingW", callErr)
	}

	viewAddr, _, viewCallErr := procMapViewOfFile.Call(
		handle,
		mapDesiredAccess,
		mapOffsetHigh,
		mapOffsetLow,
		uintptr(TotalMapBytes),
	)
	if viewAddr == 0 {
		_, _, _ = procCloseHandle.Call(handle)
		return winCallErr("MapViewOfFile", viewCallErr)
	}

	w.mappingHandle = handle
	// 通过同宽内存重解释取得 unsafe.Pointer，保证 GC 与 checkptr 均能识别该指针
	viewPointer := *(*unsafe.Pointer)(unsafe.Pointer(&viewAddr))
	w.viewPointer = viewPointer
	w.buf = unsafe.Slice((*byte)(w.viewPointer), TotalMapBytes)
	return nil
}

// closePlatformMapping 解除映射视图并关闭文件映射内核句柄
func closePlatformMapping(w *Writer) error {
	var firstErr error
	if w.viewPointer != nil {
		unmapRet, _, unmapErr := procUnmapViewOfFile.Call(uintptr(w.viewPointer))
		if unmapRet == winZeroReturn && firstErr == nil {
			firstErr = winCallErr("UnmapViewOfFile", unmapErr)
		}
		w.viewPointer = nil
	}
	if w.mappingHandle != 0 {
		closeRet, _, closeErr := procCloseHandle.Call(w.mappingHandle)
		if closeRet == winZeroReturn && firstErr == nil {
			firstErr = winCallErr("CloseHandle", closeErr)
		}
		w.mappingHandle = 0
	}
	return firstErr
}

// #endregion
