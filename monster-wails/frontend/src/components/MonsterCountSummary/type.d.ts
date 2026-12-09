import type { SummaryResult } from "../../types/App";

/**
 * 组件MonsterCountSummary的属性
 */
export interface MonsterCountSummaryProps {
  /**
   * 统计摘要（Go 侧构建；为 null 表示尚未加载完成）
   */
  summary: SummaryResult | null;
}
