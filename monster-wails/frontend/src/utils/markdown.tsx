import React from "react";
import styles from "../components/MarkdownNotes/index.module.less";

// #region 类型定义

/** 标题块 */
interface HeadingBlock {
  level: number;
  text: string;
  type: "heading";
}

/** 列表块 */
interface ListBlock {
  items: string[];
  ordered: boolean;
  type: "list";
}

/** 段落块 */
interface ParagraphBlock {
  lines: string[];
  type: "paragraph";
}

type MarkdownBlock = HeadingBlock | ListBlock | ParagraphBlock;

interface ListItemMatch {
  ordered: boolean;
  text: string;
}

// #endregion

// #region Markdown 安全解析与渲染（直接生成 React 节点，不使用 HTML 注入，原生防 XSS）

const
  /** 最大支持标题层级 */
  MAX_HEADING_LEVEL = 4,
  /** 首个数组元素下标 */
  FIRST_INDEX = 0,
  /** 末尾元素偏移 */
  LAST_INDEX = -1,
  /** 行内代码反引号长度 */
  CODE_DELIMITER_LENGTH = 1,
  /** 加粗星号长度 */
  BOLD_DELIMITER_LENGTH = 2,
  /** 链接标签起始下标 */
  LINK_LABEL_START = 1,
  /** 链接 URL 相对 `](` 的偏移量 */
  LINK_URL_OFFSET = 2,
  /** 标题正则（支持 1~4 级 ATX 标题） */
  HEADING_REGEX = /^(?<hashes>#{1,4})\s+(?<title>.+)$/u,
  /** 无序列表正则 */
  UNORDERED_REGEX = /^\s*[-*+]\s+(?<item>.+)$/u,
  /** 有序列表正则 */
  ORDERED_REGEX = /^\s*\d+\.\s+(?<item>.+)$/u,
  /** 行内元素全局正则：行内代码、加粗、链接、斜体（按优先级匹配） */
  INLINE_REGEX_GLOBAL = /(?<code>`[^`]+`)|(?<bold>\*\*[^*]+\*\*|__[^_]+__)|(?<link>\[[^\]]+\]\(https?:\/\/[^\s)]+\))|(?<italic>\*[^*\s][^*]*\*)/gu,
  /**
   * 渲染单个行内标记
   * @param token 匹配到的原始标记
   * @param groups 命名捕获组
   * @param key React 节点 key
   * @returns React 节点
   */
  renderInlineToken = (token: string, groups: Record<string, string> | undefined, key: string): React.ReactNode => {
    if (groups?.code) {
      return <code className={styles.inlineCode} key={key}>{token.slice(CODE_DELIMITER_LENGTH, LAST_INDEX)}</code>;
    }
    if (groups?.bold) {
      return <strong key={key}>{token.slice(BOLD_DELIMITER_LENGTH, LAST_INDEX * BOLD_DELIMITER_LENGTH)}</strong>;
    }
    if (groups?.link) {
      const
        closeIndex = token.indexOf("]("),
        label = token.slice(LINK_LABEL_START, closeIndex),
        href = token.slice(closeIndex + LINK_URL_OFFSET, LAST_INDEX);
      return (
        <a className={styles.link} href={href} key={key} rel="noopener noreferrer" target="_blank">
          {label}
        </a>
      );
    }
    if (groups?.italic) {
      return <em key={key}>{token.slice(CODE_DELIMITER_LENGTH, LAST_INDEX)}</em>;
    }
    return token;
  },
  /**
   * 迭代解析行内 Markdown（代码、加粗、链接、斜体）
   * @param text 行内文本
   * @param keyPrefix 节点 key 前缀
   * @returns React 节点数组
   */
  renderInline = (text: string, keyPrefix: string): React.ReactNode[] => {
    const nodes: React.ReactNode[] = [];
    let cursor = FIRST_INDEX;
    for (const match of text.matchAll(INLINE_REGEX_GLOBAL)) {
      if (match.index > cursor) {
        nodes.push(text.slice(cursor, match.index));
      }
      nodes.push(renderInlineToken(match[FIRST_INDEX], match.groups, `${keyPrefix}-${match.index}`));
      cursor = match.index + match[FIRST_INDEX].length;
    }
    if (cursor < text.length) {
      nodes.push(text.slice(cursor));
    }
    return nodes;
  },
  /**
   * 匹配 ATX 标题
   * @param line 行文本
   * @returns 标题匹配结果或 null
   */
  matchHeading = (line: string): Omit<HeadingBlock, "type"> | null => {
    const match = HEADING_REGEX.exec(line);
    if (!match?.groups) {
      return null;
    }
    return { level: match.groups.hashes.length, text: match.groups.title.trim() };
  },
  /**
   * 匹配列表项
   * @param line 行文本
   * @returns 列表项匹配结果或 null
   */
  matchListItem = (line: string): ListItemMatch | null => {
    const
      unordered = UNORDERED_REGEX.exec(line),
      ordered = ORDERED_REGEX.exec(line);
    if (unordered?.groups) {
      return { ordered: false, text: unordered.groups.item.trim() };
    }
    if (ordered?.groups) {
      return { ordered: true, text: ordered.groups.item.trim() };
    }
    return null;
  },
  /**
   * 追加列表项（连续同类列表合并到同一列表块）
   * @param blocks 块列表
   * @param item 列表项
   */
  appendListItem = (blocks: MarkdownBlock[], item: ListItemMatch): void => {
    const last = blocks.at(LAST_INDEX);
    if (last?.type === "list" && last.ordered === item.ordered) {
      last.items.push(item.text);
      return;
    }
    blocks.push({ items: [item.text], ordered: item.ordered, type: "list" });
  },
  /**
   * 追加段落行（连续普通文本合并为同一段落）
   * @param blocks 块列表
   * @param line 行文本
   */
  appendParagraphLine = (blocks: MarkdownBlock[], line: string): void => {
    const last = blocks.at(LAST_INDEX);
    if (last?.type === "paragraph") {
      last.lines.push(line);
      return;
    }
    blocks.push({ lines: [line], type: "paragraph" });
  },
  /**
   * 将单行文本追加到块列表
   * @param blocks 块列表
   * @param line 去除首尾空白后的行文本
   */
  appendLine = (blocks: MarkdownBlock[], line: string): void => {
    if (!line) {
      return;
    }
    const
      heading = matchHeading(line),
      listItem = matchListItem(line);
    if (heading) {
      blocks.push({ ...heading, type: "heading" });
      return;
    }
    if (listItem) {
      appendListItem(blocks, listItem);
      return;
    }
    appendParagraphLine(blocks, line);
  },
  /**
   * 将 Markdown 文本解析为块结构
   * @param text Markdown 源文本
   * @returns 块列表
   */
  parseBlocks = (text: string): MarkdownBlock[] => {
    const blocks: MarkdownBlock[] = [];
    for (const rawLine of text.replace(/\r\n?/gu, "\n").split("\n")) {
      appendLine(blocks, rawLine.trim());
    }
    return blocks;
  },
  /**
   * 渲染单个块节点
   * @param block 块结构
   * @param index 块下标
   * @returns React 节点
   */
  renderBlock = (block: MarkdownBlock, index: number): React.ReactNode => {
    if (block.type === "heading") {
      return (
        <div className={styles.heading} data-level={Math.min(block.level, MAX_HEADING_LEVEL)} key={`h-${index}`}>
          {renderInline(block.text, `h-${index}`)}
        </div>
      );
    }
    if (block.type === "list") {
      let ListTag: "ol" | "ul" = "ul";
      if (block.ordered) {
        ListTag = "ol";
      }
      return (
        <ListTag className={styles.list} key={`l-${index}`}>
          {block.items.map((item, itemIndex) => (
            <li key={`l-${index}-${itemIndex}`}>{renderInline(item, `l-${index}-${itemIndex}`)}</li>
          ))}
        </ListTag>
      );
    }
    return (
      <p className={styles.paragraph} key={`p-${index}`}>
        {renderInline(block.lines.join(" "), `p-${index}`)}
      </p>
    );
  },
  /**
   * 将 Markdown 文本渲染为安全的 React 节点树
   * @param text Markdown 源文本
   * @returns React 节点数组
   */
  renderMarkdown = (text: string): React.ReactNode[] =>
    parseBlocks(text).map(renderBlock);

export { renderMarkdown };
// #endregion
