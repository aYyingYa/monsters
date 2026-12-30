package framebus

import (
	"fmt"
	"sync"
	"unsafe"
)

// #region 共享内存帧写入器接口与跨平台结构

// FrameWriter 采集帧写入器接口（Windows 写命名共享内存，非 Windows 写内存后备切片）
type FrameWriter interface {
	// WriteFrame 写入一帧已预乘的 RGBA 像素并发布到共享内存双缓冲
	WriteFrame(width, height int, premulRgba []byte) error
	// Heartbeat 仅推进存活心跳计数（不重复写像素），供前端像素去重不重传帧时维持源存活证明
	Heartbeat() error
	// Close 释放底层映射视图与句柄（幂等，可重复调用）
	Close() error
}

// Writer 采集帧共享内存写入器实现
type Writer struct {
	// mappingName 完整命名映射对象名
	mappingName string
	// mu 串行化写帧与关闭，避免句柄释放与写入并发竞争
	mu sync.Mutex
	// buf 像素写入目标字节切片（Windows 指向 MapViewOfFile 映射视图，非 Windows 为内存后备切片）
	buf []byte
	// closed 是否已关闭
	closed bool
	// mappingHandle Windows 文件映射内核句柄（非 Windows 保持 0）
	mappingHandle uintptr
	// viewPointer Windows MapViewOfFile 映射视图起始指针（非 Windows 保持 nil）
	viewPointer unsafe.Pointer
}

// 编译期断言 Writer 实现 FrameWriter 接口
var _ FrameWriter = (*Writer)(nil)

// NewPlatformWriter 创建平台对应的共享内存写入器（Windows 创建真实命名映射，其他平台使用内存后备切片）
func NewPlatformWriter(channel string) (FrameWriter, error) {
	if !IsValidChannel(channel) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidChannel, channel)
	}
	writer := &Writer{mappingName: BuildMappingName(channel)}
	if err := openPlatformMapping(writer); err != nil {
		return nil, err
	}
	return writer, nil
}

// MappingName 返回写入器绑定的完整命名映射对象名
func (w *Writer) MappingName() string {
	return w.mappingName
}

// Buffer 返回底层字节切片（供跨平台单测直接读取验证；Windows 上即映射视图切片，调用方勿越界修改）
func (w *Writer) Buffer() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	return w.buf
}

// WriteFrame 加锁将预乘 RGBA 像素写入双缓冲协议槽位
func (w *Writer) WriteFrame(width, height int, premulRgba []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || len(w.buf) < TotalMapBytes {
		return ErrWriterClosed
	}
	return WriteFrameToBuffer(w.buf, width, height, premulRgba)
}

// Heartbeat 加锁推进存活心跳计数（不修改槽位像素与序号）
func (w *Writer) Heartbeat() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || len(w.buf) < TotalMapBytes {
		return ErrWriterClosed
	}
	return HeartbeatBuffer(w.buf)
}

// Close 幂等关闭写入器并释放操作系统映射资源
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	closeErr := closePlatformMapping(w)
	w.buf = nil
	w.closed = true
	return closeErr
}

// #endregion
