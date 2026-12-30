package framebus

import (
	"encoding/binary"
	"errors"
	"fmt"
	"regexp"
	"sync/atomic"
	"unsafe"
)

// #region 共享内存协议常量

const (
	// HeaderBytes 全局头字节数
	HeaderBytes = 64
	// SlotHeaderBytes 单个槽位头部字节数
	SlotHeaderBytes = 24
	// MaxFrameWidth 支持的最大帧宽度（像素）
	MaxFrameWidth = 1920
	// MaxFrameHeight 支持的最大帧高度（像素）
	MaxFrameHeight = 1080
	// BytesPerPixel 预乘 RGBA8 单像素字节数
	BytesPerPixel = 4
	// SlotCount 双缓冲槽位数量
	SlotCount = 2
	// MinFrameDimension 合法帧宽高下限（像素）
	MinFrameDimension = 1
	// MaxPayloadBytes 单槽最大像素字节数（1920*1080*4 = 8294400）
	MaxPayloadBytes = MaxFrameWidth * MaxFrameHeight * BytesPerPixel
	// SlotStride 单个槽位总跨度（槽头 + 最大像素负载 = 8294424）
	SlotStride = SlotHeaderBytes + MaxPayloadBytes
	// TotalMapBytes 命名映射总字节数（64 + 2*8294424 = 16588912）
	TotalMapBytes = HeaderBytes + SlotCount*SlotStride
	// MagicNumber 全局头魔数（小端 uint32 值 0x46524231）
	MagicNumber uint32 = 0x46524231
	// ProtocolVersion 协议版本号
	ProtocolVersion uint32 = 1
	// PixelFormatPremulRGBA8 像素格式标识（1 = 预乘 RGBA8，字节序 R,G,B,A）
	PixelFormatPremulRGBA8 uint32 = 1
	// MappingNamePrefix Windows 命名映射对象名前缀
	MappingNamePrefix = "Local\\ExtRgbaBus.Map."

	// offsetMagic 全局头魔数偏移
	offsetMagic = 0
	// offsetVersion 全局头版本偏移
	offsetVersion = 4
	// offsetPixelFormat 全局头像素格式偏移
	offsetPixelFormat = 8
	// offsetWriteSlot 全局头最近完整槽位下标偏移
	offsetWriteSlot = 12
	// offsetHeartbeat 全局头生产者心跳计数偏移（与像素序号分离，源存活期间持续递增）
	offsetHeartbeat = 16
	// headerReservedOffset 全局头保留区起始偏移（字节区间 20..64）
	headerReservedOffset = 20

	// slotOffsetSeq 槽内序号字段相对偏移
	slotOffsetSeq = 0
	// slotOffsetWidth 槽内宽度字段相对偏移
	slotOffsetWidth = 4
	// slotOffsetHeight 槽内高度字段相对偏移
	slotOffsetHeight = 8
	// slotOffsetByteStride 槽内行字节数字段相对偏移
	slotOffsetByteStride = 12
	// slotOffsetReserved 槽内保留 uint64 字段相对偏移
	slotOffsetReserved = 16
	// slotReservedBytes 槽内保留字段字节数
	slotReservedBytes = 8

	// uint32Alignment uint32 原子操作要求的字节对齐边界
	uint32Alignment = 4
	// firstSlotIndex 第一个槽位下标
	firstSlotIndex uint32 = 0
	// secondSlotIndex 第二个槽位下标
	secondSlotIndex uint32 = 1
	// seqOddStep 写前序号步长（偶数变为奇数表示写入中）
	seqOddStep uint32 = 1
	// seqEvenStep 写后序号步长（奇数推进至完成偶数）
	seqEvenStep uint32 = 2
	// seqEvenDivisor 判断序号奇偶的除数
	seqEvenDivisor uint32 = 2

	// alphaOpaque 完全不透明 Alpha 值
	alphaOpaque = 255
	// premulRoundBias 预乘整数除法四舍五入补偿值
	premulRoundBias = 127
	// maxReadRetries seqlock 读取最大重试次数
	maxReadRetries = 4
)

// channelPattern 通道名合法正则（1~64 位字母、数字、下划线或连字符）
var channelPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// #endregion

// #region 协议错误定义

var (
	// ErrBufferTooSmall 共享内存缓冲字节数不足
	ErrBufferTooSmall = errors.New("共享内存缓冲字节数不足")
	// ErrBufferUnaligned 共享内存缓冲首地址未按 4 字节对齐
	ErrBufferUnaligned = errors.New("共享内存缓冲首地址未按 4 字节对齐")
	// ErrInvalidFrameSize 帧宽高超出合法范围
	ErrInvalidFrameSize = errors.New("帧宽高超出合法范围")
	// ErrPixelLengthMismatch 像素字节长度与宽高不匹配
	ErrPixelLengthMismatch = errors.New("像素字节长度与宽高不匹配")
	// ErrInvalidChannel 共享内存通道名不合法
	ErrInvalidChannel = errors.New("共享内存通道名不合法")
	// ErrInvalidHeader 全局头魔数、版本或像素格式不匹配
	ErrInvalidHeader = errors.New("共享内存全局头校验失败")
	// ErrInvalidSlotState 全局头槽位下标或槽位字段异常
	ErrInvalidSlotState = errors.New("共享内存槽位状态异常")
	// ErrFrameReadUnstable seqlock 重试耗尽仍未读到稳定完整帧
	ErrFrameReadUnstable = errors.New("帧数据写入中，重试后仍未能一致读取")
	// ErrWriterClosed 写入器已关闭
	ErrWriterClosed = errors.New("共享内存写入器已关闭")
)

// #endregion

// #region 通道名与帧参数纯函数

// IsValidChannel 校验通道名是否匹配 ^[A-Za-z0-9_-]{1,64}$
func IsValidChannel(channel string) bool {
	return channelPattern.MatchString(channel)
}

// BuildMappingName 按通道名构造 Windows 命名映射对象名（Local\ExtRgbaBus.Map.<channel>）
func BuildMappingName(channel string) string {
	return MappingNamePrefix + channel
}

// validateBuffer 校验缓冲长度与 4 字节对齐（供原子 uint32 指针访问使用）
func validateBuffer(buf []byte) error {
	if len(buf) < TotalMapBytes {
		return fmt.Errorf("%w: 实得 %d，要求至少 %d", ErrBufferTooSmall, len(buf), TotalMapBytes)
	}
	if uintptr(unsafe.Pointer(&buf[0]))%uint32Alignment != 0 {
		return ErrBufferUnaligned
	}
	return nil
}

// validateFrameParams 校验宽高范围与预乘像素字节长度
func validateFrameParams(width, height, pixelBytesLen int) error {
	if width < MinFrameDimension || width > MaxFrameWidth || height < MinFrameDimension || height > MaxFrameHeight {
		return fmt.Errorf("%w: 宽=%d（1~%d），高=%d（1~%d）", ErrInvalidFrameSize, width, MaxFrameWidth, height, MaxFrameHeight)
	}
	expectedBytes := width * height * BytesPerPixel
	if pixelBytesLen != expectedBytes {
		return fmt.Errorf("%w: 实得 %d，期望 %d（%dx%d*%d）", ErrPixelLengthMismatch, pixelBytesLen, expectedBytes, width, height, BytesPerPixel)
	}
	return nil
}

// uint32At 返回指定 4 字节对齐偏移处的 uint32 原子访问指针
func uint32At(buf []byte, offset int) *uint32 {
	return (*uint32)(unsafe.Pointer(&buf[offset]))
}

// slotBaseOffset 计算槽位 k 在映射缓冲中的起始字节偏移
func slotBaseOffset(slotIndex uint32) int {
	return HeaderBytes + int(slotIndex)*SlotStride
}

// #endregion

// #region 预乘转换与写帧实现

// PremultiplyRGBA 将非预乘 RGBA8 字节切片转换为预乘 RGBA8 新切片（不修改入参）。
// 公式：R' = (R*A + 127) / 255（向下取整），A == 0 时 R=G=B=0；长度非 4 倍数时返回 nil。
func PremultiplyRGBA(src []byte) []byte {
	if len(src)%BytesPerPixel != 0 {
		return nil
	}
	dst := make([]byte, len(src))
	for offset := 0; offset < len(src); offset += BytesPerPixel {
		alpha := uint32(src[offset+3])
		if alpha == 0 {
			continue
		}
		red := uint32(src[offset])
		green := uint32(src[offset+1])
		blue := uint32(src[offset+2])
		dst[offset] = byte((red*alpha + premulRoundBias) / alphaOpaque)
		dst[offset+1] = byte((green*alpha + premulRoundBias) / alphaOpaque)
		dst[offset+2] = byte((blue*alpha + premulRoundBias) / alphaOpaque)
		dst[offset+3] = src[offset+3]
	}
	return dst
}

// ensureHeader 幂等写入全局头魔数、版本、像素格式并清零保留字节
func ensureHeader(buf []byte) {
	binary.LittleEndian.PutUint32(buf[offsetMagic:offsetVersion], MagicNumber)
	binary.LittleEndian.PutUint32(buf[offsetVersion:offsetPixelFormat], ProtocolVersion)
	binary.LittleEndian.PutUint32(buf[offsetPixelFormat:offsetWriteSlot], PixelFormatPremulRGBA8)
	clear(buf[headerReservedOffset:HeaderBytes])
}

// WriteFrameToBuffer 按双缓冲 seqlock 协议把预乘 RGBA 帧写入共享内存字节切片。
// 写序：target 槽写奇数 seq → 写宽高/行字节数/像素 → 写完成偶数 seq → release 更新全局 writeSlot。
func WriteFrameToBuffer(buf []byte, width, height int, premulRgba []byte) error {
	if err := validateBuffer(buf); err != nil {
		return err
	}
	if err := validateFrameParams(width, height, len(premulRgba)); err != nil {
		return err
	}
	ensureHeader(buf)

	curWriteSlot := atomic.LoadUint32(uint32At(buf, offsetWriteSlot))
	if curWriteSlot != firstSlotIndex && curWriteSlot != secondSlotIndex {
		curWriteSlot = firstSlotIndex
	}
	targetSlot := secondSlotIndex - curWriteSlot
	slotBase := slotBaseOffset(targetSlot)
	seqAddr := uint32At(buf, slotBase+slotOffsetSeq)

	// 兼容上次异常退出残留的奇数 seq：先归一到偶数基准，确保完成态 seq 必为偶数
	oldSeq := atomic.LoadUint32(seqAddr)
	if oldSeq%seqEvenDivisor != 0 {
		oldSeq += seqOddStep
	}

	atomic.StoreUint32(seqAddr, oldSeq+seqOddStep)
	binary.LittleEndian.PutUint32(buf[slotBase+slotOffsetWidth:slotBase+slotOffsetHeight], uint32(width))
	binary.LittleEndian.PutUint32(buf[slotBase+slotOffsetHeight:slotBase+slotOffsetByteStride], uint32(height))
	binary.LittleEndian.PutUint32(buf[slotBase+slotOffsetByteStride:slotBase+slotOffsetReserved], uint32(width*BytesPerPixel))
	binary.LittleEndian.PutUint64(
		buf[slotBase+slotOffsetReserved:slotBase+slotOffsetReserved+slotReservedBytes],
		uint64(0),
	)
	pixelStart := slotBase + SlotHeaderBytes
	copy(buf[pixelStart:pixelStart+width*height*BytesPerPixel], premulRgba)
	atomic.StoreUint32(seqAddr, oldSeq+seqEvenStep)
	atomic.StoreUint32(uint32At(buf, offsetWriteSlot), targetSlot)
	atomic.AddUint32(uint32At(buf, offsetHeartbeat), 1)
	return nil
}

// HeartbeatBuffer 仅递增全局头生产者心跳计数（不改变像素槽位序号与像素内容），供源端空闲时维持存活证明
func HeartbeatBuffer(buf []byte) error {
	if err := validateBuffer(buf); err != nil {
		return err
	}
	ensureHeader(buf)
	atomic.AddUint32(uint32At(buf, offsetHeartbeat), 1)
	return nil
}

// #endregion

// #region seqlock 读取辅助实现

// readSlotCandidate 尝试读取指定槽位候选帧，仅当首尾序号一致且槽位未切换时返回成功
func readSlotCandidate(buf []byte, expectedSlot uint32) (width, height int, rgba []byte, seq uint32, ok bool) {
	slotBase := slotBaseOffset(expectedSlot)
	seqAddr := uint32At(buf, slotBase+slotOffsetSeq)
	seqStart := atomic.LoadUint32(seqAddr)
	if seqStart == 0 || seqStart%seqEvenDivisor != 0 {
		return 0, 0, nil, 0, false
	}

	widthVal := binary.LittleEndian.Uint32(buf[slotBase+slotOffsetWidth : slotBase+slotOffsetHeight])
	heightVal := binary.LittleEndian.Uint32(buf[slotBase+slotOffsetHeight : slotBase+slotOffsetByteStride])
	strideVal := binary.LittleEndian.Uint32(buf[slotBase+slotOffsetByteStride : slotBase+slotOffsetReserved])
	if widthVal < MinFrameDimension || widthVal > MaxFrameWidth ||
		heightVal < MinFrameDimension || heightVal > MaxFrameHeight ||
		strideVal != widthVal*BytesPerPixel {
		return 0, 0, nil, 0, false
	}

	payloadLen := int(heightVal) * int(strideVal)
	pixelStart := slotBase + SlotHeaderBytes
	rgba = make([]byte, payloadLen)
	copy(rgba, buf[pixelStart:pixelStart+payloadLen])

	seqEnd := atomic.LoadUint32(seqAddr)
	writeSlotEnd := atomic.LoadUint32(uint32At(buf, offsetWriteSlot))
	if seqEnd != seqStart || writeSlotEnd != expectedSlot {
		return 0, 0, nil, 0, false
	}
	return int(widthVal), int(heightVal), rgba, seqEnd, true
}

// ReadLatestFrameFromBuffer 按 seqlock 协议读取最近发布的完整预乘 RGBA 帧（最多重试 4 次）。
// 仅当全局头合法、目标槽序号非 0 且为偶数、读取前后 seq 与 writeSlot 均未变化时返回成功。
func ReadLatestFrameFromBuffer(buf []byte) (width, height int, rgba []byte, seq uint32, err error) {
	if err := validateBuffer(buf); err != nil {
		return 0, 0, nil, 0, err
	}
	if binary.LittleEndian.Uint32(buf[offsetMagic:offsetVersion]) != MagicNumber ||
		binary.LittleEndian.Uint32(buf[offsetVersion:offsetPixelFormat]) != ProtocolVersion ||
		binary.LittleEndian.Uint32(buf[offsetPixelFormat:offsetWriteSlot]) != PixelFormatPremulRGBA8 {
		return 0, 0, nil, 0, ErrInvalidHeader
	}

	for attempt := 0; attempt < maxReadRetries; attempt++ {
		writeSlot := atomic.LoadUint32(uint32At(buf, offsetWriteSlot))
		if writeSlot != firstSlotIndex && writeSlot != secondSlotIndex {
			continue
		}
		slotWidth, slotHeight, slotPixels, slotSeq, ok := readSlotCandidate(buf, writeSlot)
		if ok {
			return slotWidth, slotHeight, slotPixels, slotSeq, nil
		}
	}
	return 0, 0, nil, 0, ErrFrameReadUnstable
}

// #endregion
