import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

// #region 采集镜像去 ClearType 灰度抗锯齿 CSS 规则静态契约测试

describe("采集镜像灰度抗锯齿合成层 CSS 规则", () => {
  it("实色背景仅在 body 上，#root 透明背景加 0.999 与 translateZ(0) 强制非不透明合成层", () => {
    const lessText = readFileSync(resolve(process.cwd(), "src", "index.less"), "utf-8");
    const darkIndex = lessText.indexOf("background: #12141a");
    const greenIndex = lessText.indexOf("background: #00ff00");

    expect(darkIndex).toBeGreaterThanOrEqual(0);
    expect(greenIndex).toBeGreaterThan(darkIndex);

    // 禁止把 #root 与 body 合并刷实色背景（否则 #root 被标记 contents_opaque，ClearType 不会关闭）
    expect(
      /body\.floating-capture-mirror(?:-green)?\s*,\s*body\.floating-capture-mirror(?:-green)?\s+#root/u.test(lessText),
    ).toBe(false);

    // 文字所在的 #root 层必须自身背景透明 + opacity<1 + 独立合成层，且声明顺序固定便于契约核对
    expect(
      /body\.floating-capture-mirror\s+#root\s*\{[^}]*background:\s*transparent;[^}]*opacity:\s*0\.999;[^}]*transform:\s*translateZ\(0\);[^}]*\}/u.test(lessText),
    ).toBe(true);
  });
});

// #endregion
