import type { HighlightRuleType } from "../configs";

// #region 账号记录

/**
 * 呱唧地账号记录
 */
export interface AccountRecord {
  /**
   * 记录id
   */
  id: string;
  /**
   * 游戏uid（9位数字）
   */
  uid: string;
  /**
   * 账号名
   */
  accountName: string;
  /**
   * 账号（手机号或邮箱，展示时需脱敏）
   */
  account: string;
  /**
   * 密码
   */
  password: string;
  /**
   * 额外信息（选填）
   */
  extraInfo?: string;
  /**
   * 额外信息高亮规则（选填，不填则不高亮）
   */
  highlightRule?: HighlightRuleType;
  /**
   * 高亮星期（高亮规则为每周指定星期时生效，值为 dayjs 的 day()：0=周日 … 6=周六）
   */
  highlightWeekdays?: number[];
  /**
   * 最近保存时间戳（高亮窗口锚点，每次保存时刷新）
   */
  updatedAt?: number;
}

/**
 * 呱唧地账号表单数据
 */
export interface AccountFormValues {
  /**
   * 游戏uid（9位数字）
   */
  uid: string;
  /**
   * 账号名
   */
  accountName: string;
  /**
   * 账号（手机号或邮箱）
   */
  account: string;
  /**
   * 密码
   */
  password: string;
  /**
   * 额外信息（选填）
   */
  extraInfo?: string;
  /**
   * 额外信息高亮规则（选填，不填则不高亮）
   */
  highlightRule?: HighlightRuleType;
  /**
   * 高亮星期（高亮规则为每周指定星期时生效，值为 dayjs 的 day()：0=周日 … 6=周六）
   */
  highlightWeekdays?: number[];
}

/**
 * 账号卡片视图（与 Go types.AccountView 对应，脱敏与高亮已在 Go 侧算好）
 */
export interface AccountView {
  /**
   * 原始记录（编辑回显用）
   */
  record: AccountRecord;
  /**
   * 脱敏后的账号
   */
  maskedAccount: string;
  /**
   * 额外信息当前是否命中高亮规则
   */
  extraHighlighted: boolean;
}

// #endregion
