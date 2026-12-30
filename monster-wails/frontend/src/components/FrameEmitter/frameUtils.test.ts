import { describe, expect, it } from "vitest";
import { fnv1aHashBytes, uint8BytesToBase64 } from "./frameUtils";

// #region 已知基准向量常量与辅助函数

const
  /** FNV-1a("") 标准基准值 */
  FNV_EMPTY_HASH = 2166136261,
  /** FNV-1a("a") 标准基准值 */
  FNV_A_HASH = 3826002220,
  /** FNV-1a("abc") 标准基准值 */
  FNV_ABC_HASH = 440920331,
  /** FNV-1a("foobar") 标准基准值 */
  FNV_FOOBAR_HASH = 3214735720,
  /** FNV-1a([0,127,128,255,254,1]) 基准值（由标准位运算实现预计算） */
  FNV_BINARY_HASH = 1000699992,
  /** 测试分块大小（与实现内分块阈值一致，用于跨块边界测试） */
  TEST_CHUNK_SIZE = 32768,
  /** 跨块测试额外尾部长度 */
  TAIL_LENGTH = 17,
  /** 字节填充步长 */
  FILL_STEP = 37,
  /** 字节取模基数 */
  BYTE_MOD = 256,
  /** 字节值 127 */
  BYTE_127 = 127,
  /** 字节值 128 */
  BYTE_128 = 128,
  /** 字节值 254 */
  BYTE_254 = 254,
  /** 字节值 255 */
  BYTE_255 = 255,
  /** 数值零 */
  ZERO = 0,
  /** 数值一 */
  ONE = 1,
  /** 数值二 */
  TWO = 2,
  /** Base64 编码字符组长度（4 的倍数） */
  BASE64_GROUP_LENGTH = 4,
  /** 共享 UTF-8 编码器（生成无数字字面量的 ASCII 测试字节） */
  textEncoder = new TextEncoder(),
  /**
   * 构造确定性大字节序列（跨 Base64 分块边界）
   * @param length 目标字节长度
   * @returns 填充后的 Uint8Array
   */
  buildLargeBytes = (length: number): Uint8Array => {
    const bytes = new Uint8Array(length);
    for (let index = ZERO; index < length; index += ONE) {
      bytes[index] = (index * FILL_STEP) % BYTE_MOD;
    }
    return bytes;
  },
  /**
   * 将 Base64 字符串解码回字节数组（用于跨块往返一致性断言）
   * @param base64 Base64 字符串
   * @returns 解码后的 Uint8Array
   */
  base64ToBytes = (base64: string): Uint8Array => {
    const binary = window.atob(base64), decoded = new Uint8Array(binary.length);
    for (let index = ZERO; index < binary.length; index += ONE) {
      decoded[index] = binary.charCodeAt(index);
    }
    return decoded;
  };

// #endregion

describe("fnv1aHashBytes FNV-1a 32 位哈希", () => {
  it("与标准 FNV-1a 已知向量逐一吻合（含空输入、高位字节二进制输入）", () => {
    const binaryVec = new Uint8Array([ZERO, BYTE_127, BYTE_128, BYTE_255, BYTE_254, ONE]);
    expect(fnv1aHashBytes(new Uint8Array(ZERO))).toBe(FNV_EMPTY_HASH);
    expect(fnv1aHashBytes(textEncoder.encode("a"))).toBe(FNV_A_HASH);
    expect(fnv1aHashBytes(textEncoder.encode("abc"))).toBe(FNV_ABC_HASH);
    expect(fnv1aHashBytes(textEncoder.encode("foobar"))).toBe(FNV_FOOBAR_HASH);
    expect(fnv1aHashBytes(binaryVec)).toBe(FNV_BINARY_HASH);
  });

  it("同一输入哈希稳定，单字节变化对哈希敏感，且支持 Uint8ClampedArray", () => {
    const
      source = buildLargeBytes(TEST_CHUNK_SIZE),
      mutated = new Uint8Array(source),
      lastIndex = source.length - ONE,
      clampedA = new Uint8ClampedArray(textEncoder.encode("clamp-check")),
      clampedB = new Uint8ClampedArray(textEncoder.encode("clamp-checl"));
    mutated[lastIndex] = (mutated[lastIndex] + ONE) % BYTE_MOD;

    expect(fnv1aHashBytes(source)).toBe(fnv1aHashBytes(source));
    expect(fnv1aHashBytes(source)).not.toBe(fnv1aHashBytes(mutated));
    expect(fnv1aHashBytes(clampedA)).not.toBe(fnv1aHashBytes(clampedB));
  });
});

describe("uint8BytesToBase64 Base64 分块编码", () => {
  it("空输入与已知字符串编码结果一致", () => {
    expect(uint8BytesToBase64(new Uint8Array(ZERO))).toBe("");
    expect(uint8BytesToBase64(textEncoder.encode("hello world"))).toBe("aGVsbG8gd29ybGQ=");
  });

  it("跨多个 32768 分块边界的大字节数组编码与逐字节解码往返完全一致", () => {
    const largeBytes = buildLargeBytes(TEST_CHUNK_SIZE * TWO + TAIL_LENGTH), encoded = uint8BytesToBase64(largeBytes);
    expect(encoded.length % BASE64_GROUP_LENGTH).toBe(ZERO);
    expect(base64ToBytes(encoded)).toEqual(largeBytes);
  });
});
