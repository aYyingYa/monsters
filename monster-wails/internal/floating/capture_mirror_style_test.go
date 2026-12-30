package floating

import (
	"testing"
	"time"
)

// #region 采集镜像窗口双态样式与门控协议纯函数测试

// TestCaptureMirrorExStyles 验证放行态与隐藏态互斥满足 WGC Alt+Tab 资格与隐藏工具窗要求
func TestCaptureMirrorExStyles(t *testing.T) {
	if wsExTransparent != 0x00000020 || wsExLayered != 0x00080000 || wsExNoRedirectionBitmap != 0x00200000 || wsExNoActivate != 0x08000000 {
		t.Fatalf("Win32 扩展样式位常量值异常，请核对 ABI 定义")
	}
	dirtyExStyle := wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow |
		wsExToolWindow | wsExNoActivate | wsExTopMost

	readyStyle := captureMirrorWgcReadyExStyle(dirtyExStyle)
	// WGC 建项放行态：绝不含 TOOLWINDOW / NOACTIVATE / LAYERED / TRANSPARENT / NOREDIR / APPWINDOW
	readyForbidden := wsExToolWindow | wsExNoActivate | wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow
	if readyStyle&readyForbidden != 0 {
		t.Errorf("WGC 放行态残留禁用扩展位: 0x%x", readyStyle&readyForbidden)
	}
	if readyStyle&wsExTopMost == 0 {
		t.Errorf("WGC 放行态不应误删无关扩展位（如 TOPMOST 扰动位）: 0x%x", readyStyle)
	}

	hiddenStyle := captureMirrorHiddenExStyle(dirtyExStyle)
	// 隐藏稳态：必须含 TOOLWINDOW + NOACTIVATE，且不含 LAYERED / TRANSPARENT / NOREDIR / APPWINDOW
	hiddenMustHave := wsExToolWindow | wsExNoActivate
	if hiddenStyle&hiddenMustHave != hiddenMustHave {
		t.Errorf("隐藏态缺少 TOOLWINDOW/NOACTIVATE: 实得 0x%x", hiddenStyle)
	}
	hiddenForbidden := wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow
	if hiddenStyle&hiddenForbidden != 0 {
		t.Errorf("隐藏态残留分层/穿透/无重定向/AppWindow 位: 0x%x", hiddenStyle&hiddenForbidden)
	}
}

// TestCaptureMirrorStyle 验证镜像窗普通样式保留 WS_POPUP 与 WS_VISIBLE 且不含任何边框样式位
func TestCaptureMirrorStyle(t *testing.T) {
	dirtyStyle := wsBorder | wsDlgFrame | wsCaption | wsThickFrame | wsSysMenu | wsMinimizeBox | wsMaximizeBox | wsVisible
	got := captureMirrorStyle(dirtyStyle)
	if got&wsPopup == 0 || got&wsVisible == 0 {
		t.Errorf("镜像窗普通样式应含 WS_POPUP 与 WS_VISIBLE，实得 0x%x", got)
	}
	if got&wsFrameMask != 0 {
		t.Errorf("镜像窗普通样式不应残留边框样式位: 0x%x", got&wsFrameMask)
	}
}

// TestCaptureMirrorOffscreenPosition 验证离屏坐标为负数、避开最小化坐标且零像素接触常规主屏区域
func TestCaptureMirrorOffscreenPosition(t *testing.T) {
	const minimizedVirtualCoordinate = -32000
	if CaptureMirrorOffscreenX >= 0 || CaptureMirrorOffscreenY >= 0 {
		t.Errorf("离屏坐标必须为负数: (%d, %d)", CaptureMirrorOffscreenX, CaptureMirrorOffscreenY)
	}
	if CaptureMirrorOffscreenX == minimizedVirtualCoordinate || CaptureMirrorOffscreenY == minimizedVirtualCoordinate {
		t.Errorf("离屏坐标不得等于最小化虚拟坐标 %d", minimizedVirtualCoordinate)
	}
	const windowWidth = 340
	const windowHeight = 240
	if CaptureMirrorOffscreenX+windowWidth >= 0 || CaptureMirrorOffscreenY+windowHeight >= 0 {
		t.Errorf("窗口右下边界必须仍小于 0，确保零像素接触主屏/常规正坐标副屏")
	}
}

// TestCaptureMirrorGateEventNames 验证与 GameCast C++ 端约定的命名事件与租约互斥体名逐字一致
func TestCaptureMirrorGateEventNames(t *testing.T) {
	const hwnd uintptr = 0x270d72
	if got := captureMirrorGateOpenEventName(hwnd); got != `Local\WgcCaptureGate.Open.270d72` {
		t.Errorf("放行事件名不一致: %q", got)
	}
	if got := captureMirrorGateAckEventName(hwnd); got != `Local\WgcCaptureGate.Ack.270d72` {
		t.Errorf("应答事件名不一致: %q", got)
	}
	if got := captureMirrorGateLeaseMutexName(hwnd); got != `Local\WgcCaptureGate.Lease.270d72` {
		t.Errorf("会话租约互斥体名不一致: %q", got)
	}
	if got := captureMirrorGateLeaseMutexName(0xABCDEF01); got != `Local\WgcCaptureGate.Lease.abcdef01` {
		t.Errorf("租约互斥体名应输出小写十六进制: %q", got)
	}
}

// TestShouldInvokeTaskbarDelete 验证任务栏抑制首次立即执行、后续每 2 拍一次且非法计数不执行
func TestShouldInvokeTaskbarDelete(t *testing.T) {
	if shouldInvokeTaskbarDelete(0) {
		t.Error("计数 0 不应执行 DeleteTab")
	}
	if !shouldInvokeTaskbarDelete(1) || shouldInvokeTaskbarDelete(2) || !shouldInvokeTaskbarDelete(3) {
		t.Error("应从第 1 次起奇数次执行（首次立即、后续约 200ms 一次）")
	}
}

// TestDecideCaptureMirrorGateOpen 验证会话租约优先、崩溃遗弃立即收门与旧客户端 3s 兜底三类分支
func TestDecideCaptureMirrorGateOpen(t *testing.T) {
	const maxLegacy = 3 * time.Second
	base := time.Date(2026, 12, 30, 14, 0, 0, 0, time.UTC)

	// 1. 会话租约被持有：即使 Open 事件信号短暂抖动也保持放行，持续 30 分钟绝不触发 3s 强关
	for _, openSig := range []bool{true, false} {
		open, force, nextAt := decideCaptureMirrorGateOpen(openSig, captureMirrorLeaseHeldByConsumer, base, base.Add(30*time.Minute), maxLegacy)
		if !open || force || !nextAt.IsZero() {
			t.Errorf("持租约态应持续放行且不强关: open=%v force=%v nextAt=%v", open, force, nextAt)
		}
	}

	// 2. 消费端崩溃租约被遗弃：即使 Open 因窗口进程持有句柄仍卡住有信号，也必须强复位 Open 并立即关门
	open, force, nextAt := decideCaptureMirrorGateOpen(true, captureMirrorLeaseAbandoned, time.Time{}, base.Add(50*time.Millisecond), maxLegacy)
	if open || !force || !nextAt.IsZero() {
		t.Errorf("遗弃租约应立即复位 Open 并关门: open=%v force=%v", open, force)
	}

	// 3. 旧客户端（无租约）：Open 置位未超 3s 放行，超过 3s 强关；Open 复位立即关门不等超时
	open, force, openedAt := decideCaptureMirrorGateOpen(true, captureMirrorLeaseNone, time.Time{}, base, maxLegacy)
	if !open || force || !openedAt.Equal(base) {
		t.Errorf("旧客户端首次开门应记录起点并放行: open=%v force=%v openedAt=%v", open, force, openedAt)
	}
	open, force, openedAt = decideCaptureMirrorGateOpen(true, captureMirrorLeaseNone, base, base.Add(2*time.Second), maxLegacy)
	if !open || force {
		t.Errorf("旧客户端 2s 内不应强关: open=%v force=%v", open, force)
	}
	open, force, nextAt = decideCaptureMirrorGateOpen(true, captureMirrorLeaseNone, base, base.Add(3100*time.Millisecond), maxLegacy)
	if open || !force || !nextAt.IsZero() {
		t.Errorf("旧客户端超 3s 应强关并复位计时: open=%v force=%v", open, force)
	}
	open, force, nextAt = decideCaptureMirrorGateOpen(false, captureMirrorLeaseNone, base, base.Add(100*time.Millisecond), maxLegacy)
	if open || force || !nextAt.IsZero() {
		t.Errorf("Open 复位应立即关门: open=%v force=%v", open, force)
	}

	// 4. 会话租约正常释放（互斥体空闲回到 None）且 Open 已先复位：下一拍立即关门，无 3s 延迟
	open, force, nextAt = decideCaptureMirrorGateOpen(false, captureMirrorLeaseNone, time.Time{}, base.Add(5*time.Second), maxLegacy)
	if open || force {
		t.Errorf("租约释放且 Open 复位后应立即关门: open=%v force=%v", open, force)
	}
}

// #endregion
