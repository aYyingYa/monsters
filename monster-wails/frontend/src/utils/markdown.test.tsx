import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import MarkdownNotes from "../components/MarkdownNotes";

// #region Markdown 安全渲染测试

const TWO_ITEMS = 2;

describe("renderMarkdown", () => {
  it("渲染标题、无序/有序列表、行内代码与加粗，不保留原始 Markdown 符号", () => {
    const
      { container } = render(
        <MarkdownNotes
          content={"### 优化\n- 拆分 `HTTP` 超时\n- 支持 **自动回退**\n\n1. 第一项\n2. 第二项"}
        />,
      ),
      heading = container.querySelector('[data-level="3"]');
    expect(heading?.textContent).toBe("优化");
    expect(container.querySelectorAll("ul > li")).toHaveLength(TWO_ITEMS);
    expect(container.querySelectorAll("ol > li")).toHaveLength(TWO_ITEMS);
    expect(container.querySelector("code")?.textContent).toBe("HTTP");
    expect(container.querySelector("strong")?.textContent).toBe("自动回退");
    expect(screen.queryByText(/###/u)).not.toBeInTheDocument();
  });

  it("渲染 HTTPS 链接为带安全属性的新窗口链接", () => {
    render(<MarkdownNotes content="详见 [更新文档](https://gitee.com/zeng-linrong/monsters/releases)" />);
    const link = screen.getByRole("link", { name: "更新文档" });
    expect(link).toHaveAttribute("href", "https://gitee.com/zeng-linrong/monsters/releases");
    expect(link).toHaveAttribute("target", "_blank");
    expect(link).toHaveAttribute("rel", "noopener noreferrer");
  });

  it("恶意 HTML 与脚本按纯文本转义，不生成可执行 DOM", () => {
    const { container } = render(
      <MarkdownNotes content={'<img src=x onerror="alert(1)">\n<script>alert(2)</script>'} />,
    );
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("script")).toBeNull();
    expect(container.textContent).toContain("<script>alert(2)</script>");
  });

  it("空内容时展示占位文案", () => {
    render(<MarkdownNotes content="   " emptyText="暂无更新说明" />);
    expect(screen.getByText("暂无更新说明")).toBeInTheDocument();
  });
});

// #endregion
