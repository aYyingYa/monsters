import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

// #region 采集镜像去 ClearType 灰度抗锯齿 CSS 规则静态契约测试

describe("采集镜像灰度抗锯齿合成层 CSS 规则", () => {
  it("镜像 body 使用 0.999 透明度与 translateZ(0) 强制非透明离屏层，且绿幕规则位于深底规则之后", () => {
    const lessText = readFileSync(resolve(process.cwd(), "src", "index.less"), "utf-8");
    const darkIndex = lessText.indexOf("background: #12141a");
    const greenIndex = lessText.indexOf("background: #00ff00");
    expect(lessText).toContain("background: #12141a");
    expect(lessText).toContain("background: #00ff00");
    expect(
      /body\.floating-capture-mirror\s*\{[^}]*opacity:\s*0\.999;[^}]*transform:\s*translateZ\(0\);[^}]*\}/u.test(lessText),
    ).toBe(true);
    expect(greenIndex).toBeGreaterThan(darkIndex);
  });
});

// #endregion
