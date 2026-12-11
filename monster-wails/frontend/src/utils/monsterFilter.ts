// #region 怪物名称模糊筛选

/**
 * 按关键字模糊匹配怪物名称（忽略首尾空格与大小写；空关键字视为全部命中）
 * @param name 怪物名称
 * @param keyword 筛选关键字
 * @returns 是否命中
 */
export const filterMonsterByName = (name: string, keyword: string): boolean => {
  const normalizedKeyword = keyword.trim().toLowerCase();
  if (normalizedKeyword === "") {
    return true;
  }
  return name.toLowerCase().includes(normalizedKeyword);
};

// #endregion
