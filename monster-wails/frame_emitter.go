package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"monster-wails/internal/framebus"
	"monster-wails/internal/types"
)

// #region 应用帧直出常量、错误与工厂

const (
	// frameBusChannelName 采集帧共享内存通道名（Monster 固定使用 default，与 GameCast 约定一致）
	frameBusChannelName = "default"
	// frameTickInterval 向主进程前端推送采集帧捕获节拍事件的间隔
	frameTickInterval = 200 * time.Millisecond
	// frameTickEventName 采集帧捕获节拍事件名（须与前端 settingsConst.ts 的 EVENT_CAPTURE_FRAME_TICK 完全一致）
	frameTickEventName = "app:capture-frame-tick"
)

var (
	// errCaptureFrameSize 采集帧宽高超出协议范围
	errCaptureFrameSize = errors.New("采集帧宽高超出允许范围")
	// errCaptureFrameDecode 采集帧 Base64 字符串解码失败
	errCaptureFrameDecode = errors.New("采集帧 Base64 解码失败")
	// errCaptureFrameLength 解码后字节长度与宽高乘积不一致
	errCaptureFrameLength = errors.New("采集帧字节长度与宽高不匹配")
	// errFrameWriterNil 写入器工厂返回空实例
	errFrameWriterNil = errors.New("共享内存写入器工厂返回空实例")
	// frameWriterFactory 创建指定通道的共享内存写入器（包级变量便于单测替换为假写入器或内存写入器）
	frameWriterFactory = framebus.NewPlatformWriter
)

// #endregion

// #region 应用帧直出开关设置（仅持久化，不创建窗口）

// SetFrameStreamEnabled 设置是否启用应用帧直出（主进程前端渲染透明 RGBA 帧写共享内存供外部工具采集，不创建任何窗口）。
// 保存磁盘失败时恢复原内存设置；关闭开关时顺带关闭共享内存写入器释放映射句柄。
func (a *App) SetFrameStreamEnabled(enabled bool) (types.Settings, error) {
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	previous := a.settings
	a.settings.FrameStreamEnabled = enabled
	next := a.settings
	a.settingsMu.Unlock()
	if err := a.store.SaveSettings(next); err != nil {
		a.settingsMu.Lock()
		a.settings = previous
		a.settingsMu.Unlock()
		return types.Settings{}, err
	}
	if !enabled {
		a.closeFrameWriter()
	}
	return next, nil
}

// #endregion

// #region 采集帧写入与生命周期管理

// decodeCaptureRGBA 校验宽高与 Base64 像素长度并解码预乘，失败返回具体错误
func decodeCaptureRGBA(width, height int, rgbaBase64 string) ([]byte, error) {
	if width < framebus.MinFrameDimension || width > framebus.MaxFrameWidth ||
		height < framebus.MinFrameDimension || height > framebus.MaxFrameHeight {
		return nil, fmt.Errorf("%w: 宽=%d（1~%d），高=%d（1~%d）", errCaptureFrameSize, width, framebus.MaxFrameWidth, height, framebus.MaxFrameHeight)
	}
	rawPixels, err := base64.StdEncoding.DecodeString(rgbaBase64)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errCaptureFrameDecode, err)
	}
	expectedBytes := width * height * framebus.BytesPerPixel
	if len(rawPixels) != expectedBytes {
		return nil, fmt.Errorf("%w: 实得 %d，期望 %d", errCaptureFrameLength, len(rawPixels), expectedBytes)
	}
	return framebus.PremultiplyRGBA(rawPixels), nil
}

// PushCaptureFrame 接收主进程前端推送的非预乘 RGBA Base64 帧，预乘后写入命名共享内存供 GameCast 读取。
// 非主进程或开关关闭时不写入（开关关闭顺带释放共享内存写入器）。
func (a *App) PushCaptureFrame(width int, height int, rgbaBase64 string) error {
	if a.floatingOnly {
		return nil
	}
	if !a.currentSettings().FrameStreamEnabled {
		a.closeFrameWriter()
		return nil
	}
	premulPixels, err := decodeCaptureRGBA(width, height, rgbaBase64)
	if err != nil {
		return err
	}
	return a.writeCaptureFrame(width, height, premulPixels)
}

// writeCaptureFrame 加锁懒创建写入器并写入预乘帧；写入失败时关闭并清空旧 writer 供下次重开
func (a *App) writeCaptureFrame(width, height int, premulPixels []byte) error {
	a.frameWriterMu.Lock()
	defer a.frameWriterMu.Unlock()
	if a.frameWriter == nil {
		writer, err := frameWriterFactory(frameBusChannelName)
		if err != nil {
			return fmt.Errorf("创建采集帧共享内存写入器失败: %w", err)
		}
		if writer == nil {
			return errFrameWriterNil
		}
		a.frameWriter = writer
		logStartup("capture frame writer ready (channel=%s)", frameBusChannelName)
	}
	if err := a.frameWriter.WriteFrame(width, height, premulPixels); err != nil {
		_ = a.frameWriter.Close()
		a.frameWriter = nil
		return fmt.Errorf("写入采集帧共享内存失败: %w", err)
	}
	return nil
}

// closeFrameWriter 加锁幂等关闭采集帧共享内存写入器并释放句柄
func (a *App) closeFrameWriter() {
	a.frameWriterMu.Lock()
	defer a.frameWriterMu.Unlock()
	if a.frameWriter != nil {
		_ = a.frameWriter.Close()
		a.frameWriter = nil
	}
}

// startFrameTickLoop 周期向主进程前端发送采集帧捕获节拍事件（仅在开关开启且运行上下文就绪时发送，收到 stopSync 即退出）
func (a *App) startFrameTickLoop() {
	ticker := time.NewTicker(frameTickInterval)
	defer ticker.Stop()
	for {
		select {
		case <-a.stopSync:
			return
		case <-ticker.C:
			// 开关开启时先推进共享内存存活心跳（前端像素未变不重传帧时也能证明源存活），再发捕获节拍
			if a.currentSettings().FrameStreamEnabled {
				a.touchFrameHeartbeat()
				if a.ctx != nil {
					runtime.EventsEmit(a.ctx, frameTickEventName)
				}
			}
		}
	}
}

// touchFrameHeartbeat 在写入器已存在时推进一次存活心跳（与写帧/关闭互斥串行化）
func (a *App) touchFrameHeartbeat() {
	a.frameWriterMu.Lock()
	defer a.frameWriterMu.Unlock()
	if a.frameWriter != nil {
		_ = a.frameWriter.Heartbeat()
	}
}

// #endregion
