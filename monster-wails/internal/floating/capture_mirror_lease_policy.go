package floating

import "time"

// #region 采集镜像会话租约门控纯决策逻辑（跨平台可测，无 Win32 依赖）

// captureMirrorLeaseProbe 租约互斥体非阻塞探测结果分类（纯枚举便于单测驱动决策函数）
type captureMirrorLeaseProbe int

const (
	// captureMirrorLeaseNone 租约未被消费端持有（互斥体未创建/空闲/探测失败，走旧版 Open 事件兜底）
	captureMirrorLeaseNone captureMirrorLeaseProbe = iota
	// captureMirrorLeaseHeldByConsumer 租约互斥体正被存活消费端线程持有（会话级保持放行，不受 3s 强关限制）
	captureMirrorLeaseHeldByConsumer
	// captureMirrorLeaseAbandoned 租约互斥体被遗弃（消费端进程/持有线程异常终止，立即收回隐藏态并复位卡死的 Open）
	captureMirrorLeaseAbandoned
)

// decideCaptureMirrorGateOpen 计算本拍门控开关与是否需要强制复位 Open 事件（纯函数）。
// 参数：
//   - openSignaled：门控 Open 命名事件当前是否有信号
//   - lease：租约互斥体探测结果（持有租约的消费端表示整个 WGC 会话需要保持放行）
//   - openedAt：本轮旧版 Open 放行起始时刻（零值表示尚未计时）
//   - now：当前时间
//   - maxLegacyOpenDuration：未持会话租约的旧版客户端最长放行兜底时长（<=0 表示不启用时长强关）
//
// 返回：gateOpen 本拍是否应放行 WGC 样式；forceCloseOpen 是否需复位 Open 事件；
// nextOpenedAt 更新后的旧版放行计时起点。
func decideCaptureMirrorGateOpen(
	openSignaled bool,
	lease captureMirrorLeaseProbe,
	openedAt time.Time,
	now time.Time,
	maxLegacyOpenDuration time.Duration,
) (gateOpen bool, forceCloseOpen bool, nextOpenedAt time.Time) {
	switch lease {
	case captureMirrorLeaseAbandoned:
		// 消费端崩溃未执行关门析构：Open 事件因窗口进程持有句柄仍保持有信号，必须主动复位并立即收样式
		return false, true, time.Time{}
	case captureMirrorLeaseHeldByConsumer:
		// 会话租约存活期间持续放行；清零旧版计时器，避免租约释放瞬间残留旧计时导致误判
		return true, false, time.Time{}
	default:
		if !openSignaled {
			return false, false, time.Time{}
		}
		if openedAt.IsZero() {
			openedAt = now
		}
		if maxLegacyOpenDuration > 0 && now.Sub(openedAt) > maxLegacyOpenDuration {
			// 兼容未实现会话租约的旧客户端：保留原最长开门时长兜底防永久挂起
			return false, true, time.Time{}
		}
		return true, false, openedAt
	}
}

// #endregion
