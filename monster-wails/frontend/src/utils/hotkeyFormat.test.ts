import { describe, expect, it } from "vitest";
import { comboFromKeyboardEvent } from "./hotkeyFormat";

// #region 键盘事件转组合键测试

/** 构造键盘事件（init 字典仅支持部分字段，修饰键通过 key 携带时不可靠，故直接构造） */
const buildEvent = (init: KeyboardEventInit): KeyboardEvent => new KeyboardEvent("keydown", init);

describe("键盘事件转组合键", () => {
  it("功能键 + 修饰键", () => {
    const event = buildEvent({ ctrlKey: true, key: "F1" });
    expect(comboFromKeyboardEvent(event)).toBe("Ctrl+F1");
  });

  it("多修饰键按规范序排序", () => {
    const event = buildEvent({ altKey: true, key: "a", shiftKey: true });
    expect(comboFromKeyboardEvent(event)).toBe("Alt+Shift+A");
  });

  it("字母主键大写", () => {
    const event = buildEvent({ ctrlKey: true, key: "q" });
    expect(comboFromKeyboardEvent(event)).toBe("Ctrl+Q");
  });

  it("无修饰键返回 null", () => {
    const event = buildEvent({ key: "F5" });
    expect(comboFromKeyboardEvent(event)).toBeNull();
  });

  it("不支持的主键返回 null", () => {
    const event = buildEvent({ ctrlKey: true, key: "Escape" });
    expect(comboFromKeyboardEvent(event)).toBeNull();
  });
});

// #endregion
