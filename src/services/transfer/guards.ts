import {
  type HighlightRuleType,
  TRANSFER_APP_NAME,
  TRANSFER_FORMAT_VERSION,
  TRANSFER_KIND_CHUDI,
  TRANSFER_KIND_GUAJIDI,
  TRANSFER_KIND_LABELS,
  type TransferKind,
  ZERO,
} from "../../configs";

// #region 数值常量、类型守卫与信封解析（模块级单链）

const
  /** 校验规则：高亮星期下界（0=周日） */
  WEEKDAY_MINIMUM = 0,
  /** 校验规则：高亮星期上界（6=周六） */
  WEEKDAY_MAXIMUM = 6,
  /** 导出 JSON 序列化缩进宽度 */
  JSON_INDENT_WIDTH = 2,
  /** 日期键格式：YYYY-MM-DD */
  DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/u,
  /**
   * 判断值是否为纯对象（排除数组与 null）
   * @param value 待判定值
   * @returns 是否为纯对象
   */
  isRecord = (value: unknown): value is Record<string, unknown> =>
    typeof value === "object" && value !== null && !Array.isArray(value),
  /**
   * 判断值是否为非空字符串
   * @param value 待判定值
   * @returns 是否为非空字符串
   */
  isNonEmptyString = (value: unknown): value is string =>
    typeof value === "string" && value.trim().length > ZERO,
  /**
   * 判断值是否为字符串数组
   * @param value 待判定值
   * @returns 是否为字符串数组
   */
  isStringArray = (value: unknown): value is string[] =>
    Array.isArray(value) && value.every((item) => typeof item === "string"),
  /**
   * 判断值是否为合法日期字符串（YYYY-MM-DD 且可解析）
   * @param value 待判定值
   * @returns 是否为合法日期字符串
   */
  isValidDateString = (value: unknown): value is string => {
    if (typeof value !== "string" || !DATE_PATTERN.test(value)) {
      return false;
    }
    return !Number.isNaN(Date.parse(value));
  },
  /**
   * 判断值是否为非负有限数
   * @param value 待判定值
   * @returns 是否为非负有限数
   */
  isNonNegativeFiniteNumber = (value: unknown): value is number =>
    typeof value === "number" && Number.isFinite(value) && value >= ZERO,
  /**
   * 判断值是否为合法高亮规则
   * @param value 待判定值
   * @returns 是否为合法高亮规则
   */
  isHighlightRule = (value: unknown): value is HighlightRuleType =>
    value === "today" || value === "tomorrow" || value === "weekday",
  /**
   * 判断值是否为合法高亮星期（0-6 整数）
   * @param value 待判定值
   * @returns 是否为合法高亮星期
   */
  isValidWeekday = (value: unknown): boolean =>
    typeof value === "number" &&
    Number.isInteger(value) &&
    value >= WEEKDAY_MINIMUM &&
    value <= WEEKDAY_MAXIMUM,
  /**
   * 抛出带定位路径的校验失败错误
   * @param path 出错字段路径
   * @returns 不返回，直接抛出
   */
  throwInvalid = (path: string): never => {
    throw new Error(`文件内容校验失败：${path}`);
  },
  /**
   * 解析 JSON 文本，解析失败时抛出中文错误
   * @param text 文件文本内容
   * @returns 解析结果
   */
  readJsonText = (text: string): unknown => {
    try {
      return JSON.parse(text);
    } catch {
      throw new Error("文件解析失败：不是有效的 JSON");
    }
  },
  /**
   * 解析信封基础结构：必须是对象
   * @param text 文件文本内容
   * @returns 信封对象
   */
  parseEnvelopeJson = (text: string): Record<string, unknown> => {
    const parsed: unknown = readJsonText(text);
    if (!isRecord(parsed)) {
      throw new Error("文件解析失败：顶层结构必须是 JSON 对象");
    }
    return parsed;
  },
  /**
   * 校验信封元信息（应用标识、数据域、格式版本），返回原始数据体
   * @param envelope 信封对象
   * @param expectedKind 期望的数据域类型
   * @returns 原始数据体
   */
  validateEnvelopeMeta = (envelope: Record<string, unknown>, expectedKind: TransferKind): unknown => {
    if (envelope.app !== TRANSFER_APP_NAME) {
      throw new Error("文件解析失败：不是 Monster 导出文件");
    }
    if (envelope.kind !== TRANSFER_KIND_CHUDI && envelope.kind !== TRANSFER_KIND_GUAJIDI) {
      throw new Error("文件解析失败：数据域类型无法识别");
    }
    if (envelope.kind !== expectedKind) {
      const actualLabel = TRANSFER_KIND_LABELS[envelope.kind];
      throw new Error(`文件类型不匹配：该文件是「${actualLabel}」数据，请在对应页面导入`);
    }
    if (envelope.version !== TRANSFER_FORMAT_VERSION) {
      throw new Error(`文件版本不受支持（当前支持 v${TRANSFER_FORMAT_VERSION}）`);
    }
    return envelope.data;
  },
  /**
   * 解析并校验导出文件信封，返回原始数据体
   * @param text 文件文本内容
   * @param expectedKind 期望的数据域类型
   * @returns 原始数据体（Record，由调用方继续按域校验）
   */
  parseEnvelope = (text: string, expectedKind: TransferKind): Record<string, unknown> => {
    const
      envelope = parseEnvelopeJson(text),
      rawData = validateEnvelopeMeta(envelope, expectedKind);
    if (!isRecord(rawData)) {
      return throwInvalid("data 必须是对象");
    }
    return rawData;
  };

// #endregion

export {
  isHighlightRule,
  isNonEmptyString,
  isNonNegativeFiniteNumber,
  isRecord,
  isStringArray,
  isValidDateString,
  isValidWeekday,
  JSON_INDENT_WIDTH,
  parseEnvelope,
  throwInvalid,
};
