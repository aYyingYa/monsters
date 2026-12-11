import React from "react";
import type { MarkdownNotesProps } from "./type";
import styles from "./index.module.less";
import { renderMarkdown } from "../../utils/markdown";

// #region Markdown 安全渲染组件

/**
 * 安全 Markdown 渲染组件：直接生成 React 节点（不经过 HTML 字符串注入，原生防 XSS）
 * @param props 组件属性
 * @returns Markdown 渲染结果
 */
const MarkdownNotes: React.FC<MarkdownNotesProps> = (props) => {
  const { content, emptyText = "" } = props;
  if (!content.trim()) {
    return <span>{emptyText}</span>;
  }
  return <div className={styles.markdown}>{renderMarkdown(content)}</div>;
};

export default MarkdownNotes;
// #endregion
