package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sync"
	"testing"
	"time"

	"monster-wails/internal/domain"
	"monster-wails/internal/framebus"
	"monster-wails/internal/storage"
)

// #region 测试替身与构造辅助

// fakeFrameWriter 记录写入参数的内存假写入器（不触碰 OS 共享内存或子进程）
type fakeFrameWriter struct {
	// mu 保护字段读写
	mu sync.Mutex
	// width 最近一次写入宽度
	width int
	// height 最近一次写入高度
	height int
	// pixels 最近一次写入的预乘像素副本
	pixels []byte
	// writeCalls 写入调用次数
	writeCalls int
	// closeCalls 关闭调用次数
	closeCalls int
	// heartbeatCalls 存活心跳调用次数
	heartbeatCalls int
	// writeErr 模拟写入失败时返回的错误
	writeErr error
}

// Heartbeat 累计存活心跳调用次数
func (f *fakeFrameWriter) Heartbeat() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.heartbeatCalls++
	return nil
}

// WriteFrame 记录写入参数并支持模拟错误
func (f *fakeFrameWriter) WriteFrame(width, height int, premulRgba []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writeCalls++
	if f.writeErr != nil {
		return f.writeErr
	}
	f.width = width
	f.height = height
	f.pixels = append([]byte(nil), premulRgba...)
	return nil
}

// Close 累计关闭次数
func (f *fakeFrameWriter) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closeCalls++
	return nil
}

// overrideFrameWriterFactory 替换包级写入器工厂并在测试结束后恢复
func overrideFrameWriterFactory(t *testing.T, factory func(channel string) (framebus.FrameWriter, error)) {
	t.Helper()
	original := frameWriterFactory
	frameWriterFactory = factory
	t.Cleanup(func() {
		frameWriterFactory = original
	})
}

// newFrameTestApp 构造带默认设置、独立停止通道与临时存储的主进程测试实例
func newFrameTestApp(t *testing.T) *App {
	t.Helper()
	app := newTestApp(t)
	app.settings = domain.DefaultSettings()
	app.stopSync = make(chan struct{})
	if err := app.store.SaveSettings(app.settings); err != nil {
		t.Fatalf("预置默认设置失败: %v", err)
	}
	t.Cleanup(func() {
		app.closeFrameWriter()
	})
	return app
}

// encodeBase64 编码测试像素为 Base64 字符串
func encodeBase64(pixels []byte) string {
	return base64.StdEncoding.EncodeToString(pixels)
}

// #endregion

// #region SetFrameStreamEnabled 开关持久化与回滚测试

func TestSetFrameStreamEnabledPersistsWithoutProcess(t *testing.T) {
	app := newFrameTestApp(t)
	fake := &fakeFrameWriter{}
	factoryCalls := 0
	overrideFrameWriterFactory(t, func(channel string) (framebus.FrameWriter, error) {
		factoryCalls++
		if channel != frameBusChannelName {
			t.Errorf("写入器工厂收到通道名 %q，期望 %q", channel, frameBusChannelName)
		}
		return fake, nil
	})

	next, err := app.SetFrameStreamEnabled(true)
	if err != nil || !next.FrameStreamEnabled || !app.currentSettings().FrameStreamEnabled {
		t.Fatalf("开启采集帧直出失败: next=%+v, err=%v", next, err)
	}
	stored, loadErr := app.store.LoadSettings()
	if loadErr != nil || stored == nil || !stored.FrameStreamEnabled {
		t.Fatalf("磁盘设置未持久化 frameStreamEnabled=true: (%+v, %v)", stored, loadErr)
	}
	if factoryCalls != 0 || app.floatingCmd != nil {
		t.Errorf("开启开关不应拉起子进程或预先创建写入器: factoryCalls=%d, floatingCmd=%v", factoryCalls, app.floatingCmd)
	}

	// 开启后真实推一帧触发懒创建写入器，随后关闭开关应立即关闭写入器释放映射
	pixels := []byte{255, 0, 128, 128}
	if err := app.PushCaptureFrame(1, 1, encodeBase64(pixels)); err != nil {
		t.Fatalf("开启后推帧失败: %v", err)
	}
	if factoryCalls != 1 || app.frameWriter == nil {
		t.Fatalf("推帧后应懒创建 1 个写入器，实得 factoryCalls=%d", factoryCalls)
	}

	next, err = app.SetFrameStreamEnabled(false)
	if err != nil || next.FrameStreamEnabled || app.currentSettings().FrameStreamEnabled {
		t.Fatalf("关闭采集帧直出失败: next=%+v, err=%v", next, err)
	}
	if fake.closeCalls != 1 || app.frameWriter != nil {
		t.Errorf("关闭开关应关闭并清空写入器: closeCalls=%d, writerNil=%v", fake.closeCalls, app.frameWriter == nil)
	}
	stored, _ = app.store.LoadSettings()
	if stored == nil || stored.FrameStreamEnabled {
		t.Errorf("关闭后磁盘设置应为 false: %+v", stored)
	}
}

func TestSetFrameStreamEnabledRollbackOnSaveFailure(t *testing.T) {
	app := newFrameTestApp(t)
	failDir := t.TempDir()
	failStore, err := storage.NewStore(failDir)
	if err != nil {
		t.Fatalf("创建失败注入存储失败: %v", err)
	}
	// 预置同名目录占用临时文件路径，使 writeJSON 写临时文件立即失败（跨平台且不受 root 权限影响）
	if err := os.Mkdir(filepath.Join(failDir, "settings.json.tmp"), 0o755); err != nil {
		t.Fatalf("预置占用目录失败: %v", err)
	}
	app.store = failStore

	_, err = app.SetFrameStreamEnabled(true)
	if err == nil {
		t.Fatal("磁盘保存失败时 SetFrameStreamEnabled 应返回错误")
	}
	if app.currentSettings().FrameStreamEnabled {
		t.Error("磁盘保存失败后内存设置应回滚为 false")
	}
	if app.frameWriter != nil {
		t.Error("保存失败回滚不应留下写入器")
	}
}

// #endregion

// #region PushCaptureFrame 像素预乘、边界与错误恢复测试

func TestPushCaptureFramePremultiplyAndValidation(t *testing.T) {
	app := newFrameTestApp(t)
	fake := &fakeFrameWriter{}
	overrideFrameWriterFactory(t, func(string) (framebus.FrameWriter, error) {
		return fake, nil
	})

	// 开关关闭时推帧：直接返回 nil、不创建写入器，并顺带关闭已存在的写入器
	app.frameWriter = fake
	if err := app.PushCaptureFrame(1, 1, encodeBase64([]byte{1, 2, 3, 4})); err != nil {
		t.Fatalf("关闭开关时推帧应返回 nil，实得 %v", err)
	}
	if fake.writeCalls != 0 || fake.closeCalls != 1 || app.frameWriter != nil {
		t.Errorf("关闭开关分支行为异常: writeCalls=%d, closeCalls=%d, writerNil=%v", fake.writeCalls, fake.closeCalls, app.frameWriter == nil)
	}

	if _, err := app.SetFrameStreamEnabled(true); err != nil {
		t.Fatalf("开启开关失败: %v", err)
	}
	rgba := []byte{255, 0, 128, 128, 200, 100, 50, 0}
	if err := app.PushCaptureFrame(2, 1, encodeBase64(rgba)); err != nil {
		t.Fatalf("合法帧写入失败: %v", err)
	}
	wantPremul := []byte{128, 0, 64, 128, 0, 0, 0, 0}
	if fake.width != 2 || fake.height != 1 || !bytes.Equal(fake.pixels, wantPremul) {
		t.Errorf("写入器收到像素 = (%dx%d, %v)，期望 (2x1, %v)", fake.width, fake.height, fake.pixels, wantPremul)
	}

	invalidCases := []struct {
		name   string
		width  int
		height int
		b64    string
	}{
		{name: "非法Base64", width: 1, height: 1, b64: "@@非法@@"},
		{name: "字节长度不匹配", width: 2, height: 2, b64: encodeBase64(rgba)},
		{name: "宽为0", width: 0, height: 1, b64: encodeBase64([]byte{1, 2, 3, 4})},
		{name: "宽超上限", width: framebus.MaxFrameWidth + 1, height: 1, b64: encodeBase64([]byte{1, 2, 3, 4})},
		{name: "高为0", width: 1, height: 0, b64: encodeBase64([]byte{1, 2, 3, 4})},
		{name: "高超上限", width: 1, height: framebus.MaxFrameHeight + 1, b64: encodeBase64([]byte{1, 2, 3, 4})},
	}
	for _, item := range invalidCases {
		t.Run(item.name, func(t *testing.T) {
			if err := app.PushCaptureFrame(item.width, item.height, item.b64); err == nil {
				t.Errorf("非法参数 %s 应返回错误", item.name)
			}
		})
	}
	if fake.writeCalls != 1 {
		t.Errorf("非法参数不应触发底层写入，writeCalls=%d，期望 1", fake.writeCalls)
	}
}

func TestPushCaptureFrameSkipsInFloatingProcess(t *testing.T) {
	app := newFrameTestApp(t)
	app.floatingOnly = true
	app.settings.FrameStreamEnabled = true
	factoryCalls := 0
	overrideFrameWriterFactory(t, func(string) (framebus.FrameWriter, error) {
		factoryCalls++
		return &fakeFrameWriter{}, nil
	})

	if err := app.PushCaptureFrame(1, 1, encodeBase64([]byte{10, 20, 30, 255})); err != nil {
		t.Errorf("浮窗进程推帧应直接返回 nil，实得 %v", err)
	}
	if err := app.PushCaptureFrame(0, 0, "!!!"); err != nil {
		t.Errorf("浮窗进程应在参数校验前直接返回 nil，实得 %v", err)
	}
	if factoryCalls != 0 || app.frameWriter != nil {
		t.Errorf("浮窗进程不应创建共享内存写入器: factoryCalls=%d", factoryCalls)
	}
}

func TestPushCaptureFrameErrorRecovery(t *testing.T) {
	app := newFrameTestApp(t)
	app.settings.FrameStreamEnabled = true

	badWriter := &fakeFrameWriter{writeErr: errors.New("模拟共享内存写入失败")}
	goodWriter := &fakeFrameWriter{}
	writers := []framebus.FrameWriter{badWriter, goodWriter}
	factoryCalls := 0
	overrideFrameWriterFactory(t, func(string) (framebus.FrameWriter, error) {
		current := writers[factoryCalls]
		factoryCalls++
		return current, nil
	})

	frameB64 := encodeBase64([]byte{10, 20, 30, 255})
	if err := app.PushCaptureFrame(1, 1, frameB64); err == nil {
		t.Fatal("底层写入失败时 PushCaptureFrame 应返回错误")
	}
	if badWriter.closeCalls != 1 || app.frameWriter != nil {
		t.Errorf("写入失败后应关闭旧 writer 并置 nil: closeCalls=%d, writerNil=%v", badWriter.closeCalls, app.frameWriter == nil)
	}

	// 下一次推帧自动重开新 writer 并成功写入
	if err := app.PushCaptureFrame(1, 1, frameB64); err != nil {
		t.Fatalf("重开新 writer 后推帧应成功，实得 %v", err)
	}
	if factoryCalls != 2 || goodWriter.writeCalls != 1 || app.frameWriter != goodWriter {
		t.Errorf("重开逻辑异常: factoryCalls=%d, goodWrites=%d", factoryCalls, goodWriter.writeCalls)
	}
	app.closeFrameWriter()
	if goodWriter.closeCalls != 1 {
		t.Errorf("主动 closeFrameWriter 应关闭当前 writer，closeCalls=%d", goodWriter.closeCalls)
	}

	// 工厂返回错误时 PushCaptureFrame 返回错误且不残留 writer，下次推帧继续重试
	overrideFrameWriterFactory(t, func(string) (framebus.FrameWriter, error) {
		factoryCalls++
		return nil, errors.New("模拟 CreateFileMappingW 失败")
	})
	if err := app.PushCaptureFrame(1, 1, frameB64); err == nil {
		t.Fatal("工厂创建失败时 PushCaptureFrame 应返回错误")
	}
	if app.frameWriter != nil {
		t.Error("工厂创建失败后 app.frameWriter 应为 nil")
	}

	// 工厂返回空实例同样视为错误且不 panic
	overrideFrameWriterFactory(t, func(string) (framebus.FrameWriter, error) {
		return nil, nil
	})
	if err := app.PushCaptureFrame(1, 1, frameB64); !errors.Is(err, errFrameWriterNil) {
		t.Errorf("空实例工厂 err = %v，期望 errFrameWriterNil", err)
	}
}

func TestPushCaptureFrameEndToEndMemoryBuffer(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("跨平台内存后备单测仅在非 Windows 运行，避免触碰真实 OS 命名映射")
	}
	app := newFrameTestApp(t)
	app.settings.FrameStreamEnabled = true
	var realWriter *framebus.Writer
	overrideFrameWriterFactory(t, func(channel string) (framebus.FrameWriter, error) {
		created, err := framebus.NewPlatformWriter(channel)
		if err != nil {
			return nil, err
		}
		realWriter = created.(*framebus.Writer)
		return created, nil
	})

	frames := [][]byte{
		{255, 128, 0, 128, 0, 0, 0, 0},
		{10, 20, 30, 255, 40, 50, 60, 64},
	}
	for _, rgba := range frames {
		if err := app.PushCaptureFrame(2, 1, encodeBase64(rgba)); err != nil {
			t.Fatalf("端到端推帧失败: %v", err)
		}
	}
	width, height, pixels, seq, err := framebus.ReadLatestFrameFromBuffer(realWriter.Buffer())
	if err != nil {
		t.Fatalf("从共享缓冲读回失败: %v", err)
	}
	wantPixels := framebus.PremultiplyRGBA(frames[len(frames)-1])
	// 槽位 seq 按各自写入次数 +2 递增：首帧写槽 1（seq=2），第二帧交替写槽 0（该槽首次写 seq=2）
	if width != 2 || height != 1 || seq != 2 || !bytes.Equal(pixels, wantPixels) {
		t.Errorf("端到端读回不一致: (%dx%d, seq=%d, pixels=%v)，期望 (2x1, seq=2, %v)", width, height, seq, pixels, wantPixels)
	}
}

// #endregion

// #region 窗口模式与节拍循环测试

func TestGetWindowModeOnlyFloatingAndVersion(t *testing.T) {
	for _, floatingOnly := range []bool{false, true} {
		app := newFrameTestApp(t)
		app.floatingOnly = floatingOnly
		mode := app.GetWindowMode()
		if mode.Floating != floatingOnly || mode.Version != appVersion {
			t.Errorf("GetWindowMode = %+v，期望 Floating=%v, Version=%s", mode, floatingOnly, appVersion)
		}
		encoded, err := json.Marshal(mode)
		if err != nil {
			t.Fatalf("序列化 WindowModeInfo 失败: %v", err)
		}
		fields := map[string]json.RawMessage{}
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatalf("反序列化窗口模式字段失败: %v", err)
		}
		if len(fields) != 2 || fields["floating"] == nil || fields["version"] == nil {
			t.Errorf("WindowModeInfo JSON 字段应仅含 floating 与 version，实得 %s", encoded)
		}
	}
}

func TestStartFrameTickLoopStopsOnSignal(t *testing.T) {
	app := newFrameTestApp(t)
	// ctx 保持 nil 且开关开启，让节拍至少触发一次以覆盖 a.ctx != nil 防御分支
	app.settings.FrameStreamEnabled = true

	done := make(chan struct{})
	go func() {
		defer close(done)
		app.startFrameTickLoop()
	}()

	// 等待超过一个节拍确认循环正常空转不 panic，再关闭 stopSync 验证立即退出
	time.Sleep(frameTickInterval + 60*time.Millisecond)
	close(app.stopSync)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("startFrameTickLoop 未在 2 秒内响应 stopSync 退出")
	}
}

// #endregion

// #region 存活心跳推进测试

// TestTouchFrameHeartbeat 验证开关开启时节拍心跳仅作用于已存在的 writer，nil 时安全跳过
func TestTouchFrameHeartbeat(t *testing.T) {
	app := newFrameTestApp(t)
	app.touchFrameHeartbeat()

	fake := &fakeFrameWriter{}
	app.frameWriterMu.Lock()
	app.frameWriter = fake
	app.frameWriterMu.Unlock()

	app.touchFrameHeartbeat()
	app.touchFrameHeartbeat()
	if fake.heartbeatCalls != 2 {
		t.Errorf("writer 已挂载时心跳次数 = %d，期望 2", fake.heartbeatCalls)
	}
	app.closeFrameWriter()
	app.touchFrameHeartbeat()
	if fake.heartbeatCalls != 2 {
		t.Errorf("writer 关闭后不应再调用旧 writer 心跳，实得 %d", fake.heartbeatCalls)
	}
}

// #endregion
