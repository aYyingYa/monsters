// #region 采集帧哈希与 Base64 纯函数工具

const
  /** FNV-1a 32 位偏移基准值 */
  FNV_OFFSET_BASIS = 2166136261,
  /** FNV-1a 32 位质数乘子 */
  FNV_PRIME = 16777619,
  /** Uint32 无符号取模周期（2^32） */
  UINT32_MODULUS = 4294967296,
  /** 单字节基数（2^8） */
  BYTE_RADIX = 256,
  /** 二进制基数 */
  RADIX_TWO = 2,
  /** 单字节比特位数 */
  BITS_PER_BYTE = 8,
  /** 数值零常量 */
  ZERO = 0,
  /** 数值一步进常量 */
  ONE = 1,
  /** Base64 单次分块转换字节数（避免 String.fromCharCode 展开参数超限） */
  BASE64_CHUNK_SIZE = 32768,
  /**
   * 将整数归一化为 [0, 2^32) 无符号 32 位整数（纯算术实现，避免位运算）
   * @param value 任意整数输入
   * @returns 无符号 32 位整数
   */
  toUnsigned32 = (value: number): number =>
    ((value % UINT32_MODULUS) + UINT32_MODULUS) % UINT32_MODULUS,
  /**
   * 计算两个 0~255 字节的异或值（逐比特算术求和，不使用位运算符）
   * @param leftByte 左字节（0~255）
   * @param rightByte 右字节（0~255）
   * @returns 两字节异或结果（0~255）
   */
  xorByteDirect = (leftByte: number, rightByte: number): number => {
    let result = ZERO, place = ONE;
    for (let bitIndex = ZERO; bitIndex < BITS_PER_BYTE; bitIndex += ONE) {
      const leftBit = Math.floor(leftByte / place) % RADIX_TWO, rightBit = Math.floor(rightByte / place) % RADIX_TWO;
      result += (leftBit + rightBit) % RADIX_TWO * place;
      place *= RADIX_TWO;
    }
    return result;
  },
  /**
   * 构建 256×256 字节异或查找表（模块加载时生成一次，哈希热路径零查表构建开销）
   * @returns 扁平化字节异或查找表（索引 left * 256 + right）
   */
  buildByteXorTable = (): number[] => {
    const table: number[] = [];
    for (let left = ZERO; left < BYTE_RADIX; left += ONE) {
      for (let right = ZERO; right < BYTE_RADIX; right += ONE) {
        table.push(xorByteDirect(left, right));
      }
    }
    return table;
  },
  /** 预计算的 8 位异或查找表（避免 ESLint no-bitwise 限制下高频逐比特计算） */
  BYTE_XOR_TABLE = buildByteXorTable(),
  /**
   * 计算字节序列的 FNV-1a 32 位无符号哈希（与逐字节 XOR 后乘 FNV_PRIME 的标准 FNV-1a 完全一致）
   * @param bytes 输入字节序列（Uint8Array 或 Uint8ClampedArray）
   * @returns [0, 2^32) 区间的无符号 32 位哈希
   */
  fnv1aHashBytes = (bytes: Uint8Array | Uint8ClampedArray): number => {
    let hash = FNV_OFFSET_BASIS;
    for (let index = ZERO; index < bytes.length; index += ONE) {
      const
        lowByte = hash % BYTE_RADIX,
        mixed = hash - lowByte + BYTE_XOR_TABLE[lowByte * BYTE_RADIX + bytes[index]];
      hash = toUnsigned32(Math.imul(mixed, FNV_PRIME));
    }
    return hash;
  },
  /**
   * 将字节序列分块转换为二进制字符串后经 window.btoa 编码为 Base64（避免大数组展开栈溢出）
   * @param bytes 输入字节序列（Uint8Array 或 Uint8ClampedArray）
   * @returns Base64 编码字符串
   */
  uint8BytesToBase64 = (bytes: Uint8Array | Uint8ClampedArray): string => {
    const parts: string[] = [];
    for (let offset = ZERO; offset < bytes.length; offset += BASE64_CHUNK_SIZE) {
      parts.push(String.fromCharCode(...bytes.subarray(offset, offset + BASE64_CHUNK_SIZE)));
    }
    return window.btoa(parts.join(""));
  };

// #endregion

export { fnv1aHashBytes, uint8BytesToBase64 };
