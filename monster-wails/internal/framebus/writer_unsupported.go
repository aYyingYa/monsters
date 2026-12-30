//go:build !windows

package framebus

// #region 非 Windows 内存后备实现

// openPlatformMapping 非 Windows 平台使用堆内存字节切片模拟共享映射（供单测与跨平台调试）
func openPlatformMapping(w *Writer) error {
	w.buf = make([]byte, TotalMapBytes)
	return nil
}

// closePlatformMapping 非 Windows 平台无 OS 句柄需释放（切片由 Writer.Close 置 nil 交由 GC 回收）
func closePlatformMapping(_ *Writer) error {
	return nil
}

// #endregion
