import { describe, expect, it } from "vitest";
import { filterMonsterByName } from "./monsterFilter";

// #region 名称模糊筛选纯函数测试

describe("filterMonsterByName", () => {
  it("支持子串模糊匹配与完整匹配", () => {
    expect(filterMonsterByName("浊水幻灵", "浊水")).toBe(true);
    expect(filterMonsterByName("浊水幻灵", "幻灵")).toBe(true);
    expect(filterMonsterByName("浊水幻灵", "浊水幻灵")).toBe(true);
    expect(filterMonsterByName("浊水幻灵", "月铁")).toBe(false);
  });

  it("忽略首尾空格与大小写，空关键字命中全部", () => {
    expect(filterMonsterByName("Elite Slime", "  elite ")).toBe(true);
    expect(filterMonsterByName("浊水幻灵", "")).toBe(true);
    expect(filterMonsterByName("浊水幻灵", "   ")).toBe(true);
  });
});

// #endregion
