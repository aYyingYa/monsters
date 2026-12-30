package framebus

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

// #region 协议常量与通道名校验测试

func TestProtocolLayoutConstants(t *testing.T) {
	if HeaderBytes != 64 || SlotHeaderBytes != 24 {
		t.Fatalf("头部字节数不符: Header=%d, SlotHeader=%d", HeaderBytes, SlotHeaderBytes)
	}
	if MaxPayloadBytes != 8294400 || SlotStride != 8294424 || TotalMapBytes != 16588912 {
		t.Fatalf("协议尺寸常量不符: MaxPayload=%d, Stride=%d, Total=%d", MaxPayloadBytes, SlotStride, TotalMapBytes)
	}
	if MagicNumber != 0x46524231 || ProtocolVersion != 1 || PixelFormatPremulRGBA8 != 1 {
		t.Fatalf("协议标识常量不符: Magic=%#x, Version=%d, Format=%d", MagicNumber, ProtocolVersion, PixelFormatPremulRGBA8)
	}
	if got := BuildMappingName("default"); got != `Local\ExtRgbaBus.Map.default` {
		t.Errorf("默认通道映射名 = %q，期望 Local\\ExtRgbaBus.Map.default", got)
	}
}

func TestIsValidChannel(t *testing.T) {
	validList := []string{"default", "a", "Z", "0", "A_1-b", strings.Repeat("x", 64)}
	for _, channel := range validList {
		if !IsValidChannel(channel) {
			t.Errorf("合法通道名被拒绝: %q", channel)
		}
	}
	invalidList := []string{"", strings.Repeat("x", 65), "bad name", "中文通道", "a/b", "a.b", `a\b`, "a:b", "a\nb"}
	for _, channel := range invalidList {
		if IsValidChannel(channel) {
			t.Errorf("非法通道名被放行: %q", channel)
		}
	}
}

// #endregion

// #region 预乘转换测试

func TestPremultiplyRGBAPixels(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want []byte
	}{
		{name: "alpha为0清空RGB", in: []byte{255, 200, 100, 0}, want: []byte{0, 0, 0, 0}},
		{name: "alpha为255保持RGB", in: []byte{12, 34, 56, 255}, want: []byte{12, 34, 56, 255}},
		{name: "半透明128纯白", in: []byte{255, 255, 255, 128}, want: []byte{128, 128, 128, 128}},
		{name: "半透明128彩色", in: []byte{255, 128, 64, 128}, want: []byte{128, 64, 32, 128}},
		{name: "alpha为1极小值向下取整", in: []byte{200, 100, 50, 1}, want: []byte{1, 0, 0, 1}},
		{name: "alpha为254四舍五入边界", in: []byte{1, 2, 3, 254}, want: []byte{1, 2, 3, 254}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			inputCopy := append([]byte(nil), item.in...)
			got := PremultiplyRGBA(item.in)
			if !bytes.Equal(got, item.want) {
				t.Errorf("PremultiplyRGBA(%v) = %v，期望 %v", item.in, got, item.want)
			}
			if !bytes.Equal(item.in, inputCopy) {
				t.Errorf("PremultiplyRGBA 不应修改入参，实得 %v", item.in)
			}
			if len(item.in) > 0 {
				got[0] = 99
				if item.in[0] == 99 {
					t.Error("返回切片必须是新分配的独立切片")
				}
			}
		})
	}
}

func TestPremultiplyRGBAInvalidLength(t *testing.T) {
	if got := PremultiplyRGBA([]byte{1, 2, 3}); got != nil {
		t.Errorf("非 4 倍数长度应返回 nil，实得 %v", got)
	}
	if got := PremultiplyRGBA(nil); got == nil || len(got) != 0 {
		t.Errorf("空输入应返回非 nil 空切片，实得 %v", got)
	}
}

// #endregion

// #region 写帧校验与写读往返测试

// buildPremulPattern 生成确定性测试预乘像素序列
func buildPremulPattern(width, height int, seed byte) []byte {
	pixels := make([]byte, width*height*BytesPerPixel)
	for index := range pixels {
		pixels[index] = seed + byte(index%251)
	}
	return pixels
}

func TestWriteFrameToBufferValidation(t *testing.T) {
	validWidth, validHeight := 2, 3
	validPixels := buildPremulPattern(validWidth, validHeight, 1)
	cases := []struct {
		name   string
		buf    []byte
		width  int
		height int
		pixels []byte
		wantIs error
	}{
		{name: "缓冲过小", buf: make([]byte, TotalMapBytes-1), width: validWidth, height: validHeight, pixels: validPixels, wantIs: ErrBufferTooSmall},
		{name: "宽为0", buf: make([]byte, TotalMapBytes), width: 0, height: validHeight, pixels: validPixels, wantIs: ErrInvalidFrameSize},
		{name: "宽为负", buf: make([]byte, TotalMapBytes), width: -1, height: validHeight, pixels: validPixels, wantIs: ErrInvalidFrameSize},
		{name: "宽超1920", buf: make([]byte, TotalMapBytes), width: MaxFrameWidth + 1, height: 1, pixels: buildPremulPattern(1, 1, 0)[:4], wantIs: ErrInvalidFrameSize},
		{name: "高为0", buf: make([]byte, TotalMapBytes), width: validWidth, height: 0, pixels: validPixels, wantIs: ErrInvalidFrameSize},
		{name: "高超1080", buf: make([]byte, TotalMapBytes), width: 1, height: MaxFrameHeight + 1, pixels: make([]byte, (MaxFrameHeight+1)*4), wantIs: ErrInvalidFrameSize},
		{name: "像素长度偏短", buf: make([]byte, TotalMapBytes), width: validWidth, height: validHeight, pixels: validPixels[:len(validPixels)-1], wantIs: ErrPixelLengthMismatch},
		{name: "像素长度偏长", buf: make([]byte, TotalMapBytes), width: validWidth, height: validHeight, pixels: append(append([]byte(nil), validPixels...), 0), wantIs: ErrPixelLengthMismatch},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			err := WriteFrameToBuffer(item.buf, item.width, item.height, item.pixels)
			if !errors.Is(err, item.wantIs) {
				t.Errorf("err = %v，期望 errors.Is %v", err, item.wantIs)
			}
		})
	}

	t.Run("未对齐缓冲拒绝", func(t *testing.T) {
		raw := make([]byte, TotalMapBytes+uint32Alignment)
		unaligned := raw[1:]
		err := WriteFrameToBuffer(unaligned, 1, 1, []byte{10, 20, 30, 255})
		if !errors.Is(err, ErrBufferUnaligned) {
			t.Errorf("未对齐缓冲 err = %v，期望 ErrBufferUnaligned", err)
		}
	})
}

func TestWriteAndReadRoundTrip(t *testing.T) {
	buf := make([]byte, TotalMapBytes)
	width, height := 3, 2
	premul := buildPremulPattern(width, height, 7)
	premul[0], premul[1], premul[2], premul[3] = 0, 0, 0, 0

	if err := WriteFrameToBuffer(buf, width, height, premul); err != nil {
		t.Fatalf("首次写帧失败: %v", err)
	}

	if got := binary.LittleEndian.Uint32(buf[0:4]); got != MagicNumber {
		t.Errorf("魔数 = %#x，期望 %#x", got, MagicNumber)
	}
	if got := binary.LittleEndian.Uint32(buf[4:8]); got != ProtocolVersion {
		t.Errorf("版本 = %d，期望 %d", got, ProtocolVersion)
	}
	if got := binary.LittleEndian.Uint32(buf[8:12]); got != PixelFormatPremulRGBA8 {
		t.Errorf("像素格式 = %d，期望 %d", got, PixelFormatPremulRGBA8)
	}
	for index, value := range buf[headerReservedOffset:HeaderBytes] {
		if value != 0 {
			t.Fatalf("全局保留区第 %d 字节非 0: %d", index, value)
		}
	}
	if got := binary.LittleEndian.Uint32(buf[offsetHeartbeat:headerReservedOffset]); got != 1 {
		t.Errorf("首帧后心跳计数 = %d，期望 1", got)
	}
	// 初始 writeSlot=0，首帧交替写 target = 1-0 = 1
	if got := binary.LittleEndian.Uint32(buf[12:16]); got != 1 {
		t.Errorf("首帧后 writeSlot = %d，期望 1", got)
	}
	firstSlotBase := HeaderBytes + SlotStride
	if got := binary.LittleEndian.Uint32(buf[firstSlotBase : firstSlotBase+4]); got != 2 || got%2 != 0 {
		t.Errorf("首帧完成 seq = %d，期望偶数 2", got)
	}
	if got := binary.LittleEndian.Uint32(buf[firstSlotBase+12 : firstSlotBase+16]); got != uint32(width*BytesPerPixel) {
		t.Errorf("byteStride = %d，期望 %d", got, width*BytesPerPixel)
	}
	if got := binary.LittleEndian.Uint64(buf[firstSlotBase+16 : firstSlotBase+24]); got != 0 {
		t.Errorf("槽位 reserved 非 0: %d", got)
	}

	gotW, gotH, gotPixels, gotSeq, err := ReadLatestFrameFromBuffer(buf)
	if err != nil {
		t.Fatalf("读回最新帧失败: %v", err)
	}
	if gotW != width || gotH != height || gotSeq != 2 || !bytes.Equal(gotPixels, premul) {
		t.Errorf("读回帧不一致: w=%d h=%d seq=%d pixelsMatch=%v", gotW, gotH, gotSeq, bytes.Equal(gotPixels, premul))
	}
}

func TestWriteAlternatesSlotsAndReadConsistency(t *testing.T) {
	buf := make([]byte, TotalMapBytes)
	expectedWriteSlots := []uint32{1, 0, 1, 0, 1, 0}
	slotSeqMap := map[uint32]uint32{}

	for round := 0; round < len(expectedWriteSlots); round++ {
		width := 4 + round
		height := 2 + round
		premul := buildPremulPattern(width, height, byte(10*round+3))
		if err := WriteFrameToBuffer(buf, width, height, premul); err != nil {
			t.Fatalf("第 %d 帧写入失败: %v", round, err)
		}

		gotSlot := binary.LittleEndian.Uint32(buf[12:16])
		if gotSlot != expectedWriteSlots[round] {
			t.Errorf("第 %d 帧 writeSlot = %d，期望 %d", round, gotSlot, expectedWriteSlots[round])
		}
		slotBase := slotBaseOffset(gotSlot)
		slotSeq := binary.LittleEndian.Uint32(buf[slotBase : slotBase+4])
		if slotSeq != slotSeqMap[gotSlot]+2 || slotSeq%2 != 0 {
			t.Errorf("第 %d 帧槽位 seq = %d，期望 %d", round, slotSeq, slotSeqMap[gotSlot]+2)
		}
		slotSeqMap[gotSlot] = slotSeq

		gotW, gotH, gotPixels, gotSeq, err := ReadLatestFrameFromBuffer(buf)
		if err != nil || gotW != width || gotH != height || gotSeq != slotSeq || !bytes.Equal(gotPixels, premul) {
			t.Fatalf("第 %d 帧读回不一致: (%d,%d,seq=%d), err=%v", round, gotW, gotH, gotSeq, err)
		}
	}
}

func TestWriteRecoversFromOddResidueSeq(t *testing.T) {
	buf := make([]byte, TotalMapBytes)
	// 先写入一帧让 writeSlot=1，再手动将 writeSlot 指向槽 0 并制造奇数残留 seq=7
	if err := WriteFrameToBuffer(buf, 1, 1, []byte{1, 2, 3, 255}); err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint32(buf[12:16], 0)
	binary.LittleEndian.PutUint32(buf[HeaderBytes:HeaderBytes+4], 7)

	premul := []byte{50, 60, 70, 200}
	if err := WriteFrameToBuffer(buf, 1, 1, premul); err != nil {
		t.Fatalf("写入失败: %v", err)
	}
	// target = 1 - 0 = 1（未被污染），下一拍 target = 0 验证槽 0 的奇数残留恢复
	binary.LittleEndian.PutUint32(buf[12:16], 1)
	if err := WriteFrameToBuffer(buf, 1, 1, premul); err != nil {
		t.Fatalf("第二次写入失败: %v", err)
	}
	seqAfter := binary.LittleEndian.Uint32(buf[HeaderBytes : HeaderBytes+4])
	if seqAfter%2 != 0 || seqAfter < 8 {
		t.Errorf("奇数残留恢复后槽 0 seq = %d，应为不小于 8 的偶数", seqAfter)
	}
}

// #endregion

// #region 读取异常分支与平台 Writer 生命周期测试

func TestReadLatestFrameFromBufferErrors(t *testing.T) {
	t.Run("全局头魔数错误", func(t *testing.T) {
		buf := make([]byte, TotalMapBytes)
		if _, _, _, _, err := ReadLatestFrameFromBuffer(buf); !errors.Is(err, ErrInvalidHeader) {
			t.Errorf("全零缓冲 err = %v，期望 ErrInvalidHeader", err)
		}
	})
	t.Run("从未写入任何帧", func(t *testing.T) {
		buf := make([]byte, TotalMapBytes)
		binary.LittleEndian.PutUint32(buf[0:4], MagicNumber)
		binary.LittleEndian.PutUint32(buf[4:8], ProtocolVersion)
		binary.LittleEndian.PutUint32(buf[8:12], PixelFormatPremulRGBA8)
		if _, _, _, _, err := ReadLatestFrameFromBuffer(buf); !errors.Is(err, ErrFrameReadUnstable) {
			t.Errorf("seq 为 0 时 err = %v，期望 ErrFrameReadUnstable", err)
		}
	})
	t.Run("writeSlot非法", func(t *testing.T) {
		buf := make([]byte, TotalMapBytes)
		binary.LittleEndian.PutUint32(buf[0:4], MagicNumber)
		binary.LittleEndian.PutUint32(buf[4:8], ProtocolVersion)
		binary.LittleEndian.PutUint32(buf[8:12], PixelFormatPremulRGBA8)
		binary.LittleEndian.PutUint32(buf[12:16], 5)
		if _, _, _, _, err := ReadLatestFrameFromBuffer(buf); !errors.Is(err, ErrFrameReadUnstable) {
			t.Errorf("writeSlot=5 时 err = %v，期望 ErrFrameReadUnstable", err)
		}
	})
	t.Run("目标槽序号奇数拒绝", func(t *testing.T) {
		buf := make([]byte, TotalMapBytes)
		if err := WriteFrameToBuffer(buf, 1, 1, []byte{1, 2, 3, 4}); err != nil {
			t.Fatal(err)
		}
		// 当前 writeSlot=1，将槽 1 seq 改为奇数 3，读端必须拒绝而非读到半帧
		slotBase := HeaderBytes + SlotStride
		binary.LittleEndian.PutUint32(buf[slotBase:slotBase+4], 3)
		if _, _, _, _, err := ReadLatestFrameFromBuffer(buf); !errors.Is(err, ErrFrameReadUnstable) {
			t.Errorf("奇数 seq 时 err = %v，期望 ErrFrameReadUnstable", err)
		}
	})
}

func TestPlatformWriterLifecycle(t *testing.T) {
	if _, err := NewPlatformWriter("bad channel!"); !errors.Is(err, ErrInvalidChannel) {
		t.Errorf("非法通道创建写入器 err = %v，期望 ErrInvalidChannel", err)
	}

	writerIface, err := NewPlatformWriter("framebustest")
	if err != nil {
		t.Fatalf("创建平台写入器失败: %v", err)
	}
	writer, ok := writerIface.(*Writer)
	if !ok {
		t.Fatalf("平台写入器具体类型断言失败: %T", writerIface)
	}
	if writer.MappingName() != `Local\ExtRgbaBus.Map.framebustest` {
		t.Errorf("MappingName = %q，不符合约定", writer.MappingName())
	}

	premul := []byte{100, 50, 25, 128, 0, 0, 0, 0}
	if err := writer.WriteFrame(2, 1, premul); err != nil {
		t.Fatalf("Writer.WriteFrame 失败: %v", err)
	}
	gotW, gotH, gotPixels, _, err := ReadLatestFrameFromBuffer(writer.Buffer())
	if err != nil || gotW != 2 || gotH != 1 || !bytes.Equal(gotPixels, premul) {
		t.Errorf("Writer 写读往返不一致: (%d,%d), pixels=%v, err=%v", gotW, gotH, gotPixels, err)
	}

	if err := writer.Close(); err != nil {
		t.Errorf("首次 Close 失败: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Errorf("重复 Close 应幂等成功，实得 %v", err)
	}
	if writer.Buffer() != nil {
		t.Error("关闭后 Buffer 应为 nil")
	}
	if err := writer.WriteFrame(1, 1, []byte{0, 0, 0, 0}); !errors.Is(err, ErrWriterClosed) {
		t.Errorf("关闭后写入 err = %v，期望 ErrWriterClosed", err)
	}
}

// #endregion

// #region 心跳计数与像素序号分离测试

// TestHeartbeatKeepsPixelSeqAndWritesUnchanged 验证 Heartbeat 只递增心跳计数，不改变像素序号/槽位/像素内容
func TestHeartbeatKeepsPixelSeqAndWritesUnchanged(t *testing.T) {
	buf := make([]byte, TotalMapBytes)
	pixel := PremultiplyRGBA([]byte{255, 100, 50, 128})
	if err := WriteFrameToBuffer(buf, 1, 1, pixel); err != nil {
		t.Fatalf("首帧写入失败: %v", err)
	}
	writeSlotBefore := binary.LittleEndian.Uint32(buf[12:16])
	activeSlotBase := slotBaseOffset(writeSlotBefore)
	seqBefore := binary.LittleEndian.Uint32(buf[activeSlotBase : activeSlotBase+4])
	hbBefore := binary.LittleEndian.Uint32(buf[offsetHeartbeat:headerReservedOffset])

	const touchTimes = 5
	for index := 0; index < touchTimes; index++ {
		if err := HeartbeatBuffer(buf); err != nil {
			t.Fatalf("第 %d 次心跳失败: %v", index, err)
		}
	}

	hbAfter := binary.LittleEndian.Uint32(buf[offsetHeartbeat:headerReservedOffset])
	if hbAfter != hbBefore+touchTimes {
		t.Errorf("心跳计数 = %d，期望 %d", hbAfter, hbBefore+touchTimes)
	}
	if binary.LittleEndian.Uint32(buf[activeSlotBase:activeSlotBase+4]) != seqBefore ||
		binary.LittleEndian.Uint32(buf[12:16]) != writeSlotBefore {
		t.Errorf("心跳不应改变像素 seq 或 writeSlot: seq %d→%d, writeSlot %d→%d",
			seqBefore, binary.LittleEndian.Uint32(buf[activeSlotBase:activeSlotBase+4]),
			writeSlotBefore, binary.LittleEndian.Uint32(buf[12:16]))
	}

	width, height, rgba, seqRead, err := ReadLatestFrameFromBuffer(buf)
	if err != nil || width != 1 || height != 1 || seqRead != seqBefore || !bytes.Equal(rgba, pixel) {
		t.Errorf("心跳后读取像素帧不一致: w=%d h=%d seq=%d err=%v", width, height, seqRead, err)
	}
	if err := HeartbeatBuffer(make([]byte, 16)); err == nil {
		t.Error("缓冲过小时 HeartbeatBuffer 应返回错误")
	}
}

// TestWriterHeartbeatLifecycle 验证写入器 Heartbeat 在未关闭可用、关闭后返回 ErrWriterClosed
func TestWriterHeartbeatLifecycle(t *testing.T) {
	writer, err := NewPlatformWriter("heartbeat_check")
	if err != nil {
		t.Fatalf("创建写入器失败: %v", err)
	}
	if err := writer.Heartbeat(); err != nil {
		t.Fatalf("未关闭写入器心跳失败: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭写入器失败: %v", err)
	}
	if err := writer.Heartbeat(); !errors.Is(err, ErrWriterClosed) {
		t.Errorf("关闭后心跳应返回 ErrWriterClosed，实得 %v", err)
	}
}

// #endregion
