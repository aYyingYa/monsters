import { ZERO } from "../configs";

// #region 快捷键组合键工具（模块级单链）

const
  /** 修饰键规范化顺序 */
  MODIFIER_ORDER = ["Ctrl", "Alt", "Shift", "Meta"] as const,
  /** 功能键主键：F1-F12 */
  FUNCTION_KEY_PATTERN = /^F(?:[1-9]|1[0-2])$/u,
  /** 单字符主键：0-9 与 A-Z */
  MAIN_KEY_PATTERN = /^[0-9A-Z]$/u,
  /**
   * 解析主键：功能键原样返回，单字符键大写返回，不支持的键返回空串
   * @param key 键盘事件主键
   * @returns 规范化主键或空串
   */
  resolveMainKey = (key: string): string => {
    if (FUNCTION_KEY_PATTERN.test(key)) {
      return key;
    }
    const upper = key.toUpperCase();
    if (MAIN_KEY_PATTERN.test(upper)) {
      return upper;
    }
    return "";
  },
  /**
   * 收集按下的修饰键（按规范顺序之前的原始收集）
   * @param event 键盘事件
   * @returns 修饰键名称数组
   */
  collectModifiers = (event: KeyboardEvent): string[] => {
    const pressed: string[] = [];
    if (event.ctrlKey) {
      pressed.push("Ctrl");
    }
    if (event.altKey) {
      pressed.push("Alt");
    }
    if (event.shiftKey) {
      pressed.push("Shift");
    }
    if (event.metaKey) {
      pressed.push("Meta");
    }
    return pressed;
  },
  /**
   * 键盘事件转组合键字符串（与 Go domain 规范化规则一致：修饰键 Ctrl/Alt/Shift/Meta 序 + 主键大写）
   * 仅支持修饰键 + F1-F12 / 0-9 / A-Z；无修饰键或不支持的键返回 null
   * @param event 键盘事件
   * @returns 组合键字符串，不可用返回 null
   */
  comboFromKeyboardEvent = (event: KeyboardEvent): string | null => {
    const
      mainKey = resolveMainKey(event.key),
      modifiers = collectModifiers(event),
      ordered = MODIFIER_ORDER.filter((name) => modifiers.includes(name)),
      combo = [...ordered, mainKey].join("+");
    if (mainKey === "" || modifiers.length === ZERO) {
      return null;
    }
    return combo;
  };

// #endregion

export { comboFromKeyboardEvent };
