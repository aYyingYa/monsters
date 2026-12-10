import { describe, expect, it } from "vitest";
import type { ChudiTransferData, GuajidiTransferData } from "./transfer/types";
import type { AccountRecord, Monster } from "../types/App";
import {
  TRANSFER_FORMAT_VERSION,
  TRANSFER_KIND_CHUDI,
  TRANSFER_KIND_GUAJIDI,
  type TransferKind,
} from "../configs";
import { buildTransferFileName, describeChudiData, describeGuajidiData } from "./transfer/file";
import { parseChudiTransferText } from "./transfer/parseChudi";
import { parseGuajidiTransferText } from "./transfer/parseGuajidi";

// #region 测试常量与数据工厂（模块级单链）

const
  /** 样例时间戳（导出时间与记录时间共用） */
  SAMPLE_TIMESTAMP = 1733812800000,
  /** 非法负数样例 */
  NEGATIVE_COUNT = -1,
  /** 不支持的格式版本 */
  UNSUPPORTED_VERSION = 2,
  /** 文件名测试用本地时间分量 */
  TEST_YEAR = 2026,
  TEST_MONTH_DECEMBER = 11,
  TEST_DAY = 10,
  TEST_HOUR = 15,
  TEST_MINUTE = 30,
  TEST_SECOND = 45,
  /** 数组首元素下标 */
  INDEX_FIRST = 0,
  /** 合法怪物记录样例 */
  sampleMonster: Monster = {
    count: 62,
    id: "m-1",
    isInCurrentWorld: true,
    name: "骷髅怪",
    time: SAMPLE_TIMESTAMP,
    type: "精英怪",
    usedTime: 1500,
  },
  /** 合法账号记录样例 */
  sampleAccount: AccountRecord = {
    account: "13800000000",
    accountName: "小号甲",
    id: "a-1",
    password: "pwd",
    uid: "123456789",
  },
  /** 空历史结构（减少重复字面量） */
  emptyHistory = {
    formDefaults: { countByName: {}, nameByType: {} },
    nameMonsterMap: {},
    nameOrder: [],
  },
  /**
   * 构建合法的锄地导出文件文本
   * @param overrides 信封字段覆盖
   * @returns JSON 文本
   */
  buildChudiText = (overrides: Record<string, unknown> = {}): string =>
    JSON.stringify({
      app: "monster",
      data: {
        dates: ["2026-12-01"],
        files: { "2026-12-01": [sampleMonster] },
        history: {
          formDefaults: { countByName: { 骷髅怪: "62" }, nameByType: { 精英怪: "骷髅怪" } },
          nameMonsterMap: { 骷髅怪: { counts: ["62"], type: "精英怪" } },
          nameOrder: ["骷髅怪"],
        },
      },
      exportedAt: SAMPLE_TIMESTAMP,
      kind: TRANSFER_KIND_CHUDI,
      version: TRANSFER_FORMAT_VERSION,
      ...overrides,
    }),
  /**
   * 构建合法的呱唧地导出文件文本
   * @param overrides 信封字段覆盖
   * @returns JSON 文本
   */
  buildGuajidiText = (overrides: Record<string, unknown> = {}): string =>
    JSON.stringify({
      app: "monster",
      data: { accounts: [sampleAccount] },
      exportedAt: SAMPLE_TIMESTAMP,
      kind: TRANSFER_KIND_GUAJIDI,
      version: TRANSFER_FORMAT_VERSION,
      ...overrides,
    });

// #endregion

// #region 解析：信封校验

describe("解析：信封校验", () => {
  it("拒绝非 JSON 文本", () => {
    expect(() => parseChudiTransferText("not-json{{")).toThrow("文件解析失败：不是有效的 JSON");
  });

  it("拒绝非 Monster 导出文件", () => {
    const text = buildChudiText({ app: "other-app" });
    expect(() => parseChudiTransferText(text)).toThrow("文件解析失败：不是 Monster 导出文件");
  });

  it("拒绝跨数据域导入", () => {
    const guajidiText = buildGuajidiText();
    expect(() => parseChudiTransferText(guajidiText)).toThrow("文件类型不匹配");
  });

  it("拒绝不支持的格式版本", () => {
    const text = buildChudiText({ version: UNSUPPORTED_VERSION });
    expect(() => parseChudiTransferText(text)).toThrow("文件版本不受支持");
  });
});

// #endregion

// #region 解析：锄地数据体校验

describe("解析：锄地数据体", () => {
  it("解析合法文件并保留全部数据", () => {
    const data = parseChudiTransferText(buildChudiText());
    expect(data.dates).toEqual(["2026-12-01"]);
    expect(data.files["2026-12-01"]).toEqual([sampleMonster]);
    expect(data.history.nameOrder).toEqual(["骷髅怪"]);
    expect(data.history.formDefaults.countByName).toEqual({ 骷髅怪: "62" });
  });

  it("索引与文件键取并集去重排序", () => {
    const
      text = buildChudiText({
        data: {
          dates: ["2026-12-02", "2026-12-01"],
          files: { "2026-12-01": [sampleMonster] },
          history: emptyHistory,
        },
      }),
      data = parseChudiTransferText(text);
    expect(data.dates).toEqual(["2026-12-01", "2026-12-02"]);
  });

  it("files 中有记录但索引缺失的日期被补进索引", () => {
    const
      text = buildChudiText({
        data: { dates: [], files: { "2026-12-03": [sampleMonster] }, history: emptyHistory },
      }),
      data = parseChudiTransferText(text);
    expect(data.dates).toEqual(["2026-12-03"]);
  });

  it("拒绝非法日期", () => {
    const text = buildChudiText({ data: { dates: ["2026-13-01"], files: {}, history: emptyHistory } });
    expect(() => parseChudiTransferText(text)).toThrow("dates 必须是 YYYY-MM-DD 日期数组");
  });

  it("拒绝怪物记录缺少 name", () => {
    const text = buildChudiText({
      data: {
        dates: ["2026-12-01"],
        files: { "2026-12-01": [{ ...sampleMonster, name: "" }] },
        history: emptyHistory,
      },
    });
    expect(() => parseChudiTransferText(text)).toThrow("files.2026-12-01[0].id 或 name 缺失或为空");
  });

  it("拒绝怪物 count 为负数", () => {
    const text = buildChudiText({
      data: {
        dates: ["2026-12-01"],
        files: { "2026-12-01": [{ ...sampleMonster, count: NEGATIVE_COUNT }] },
        history: emptyHistory,
      },
    });
    expect(() => parseChudiTransferText(text)).toThrow("files.2026-12-01[0].count 必须是非负整数");
  });

  it("拒绝怪物类型非法", () => {
    const text = buildChudiText({
      data: {
        dates: ["2026-12-01"],
        files: { "2026-12-01": [{ ...sampleMonster, type: "BOSS" as Monster["type"] }] },
        history: emptyHistory,
      },
    });
    expect(() => parseChudiTransferText(text)).toThrow("files.2026-12-01[0].type");
  });

  it("历史记录缺少 counts 数组时拒绝", () => {
    const text = buildChudiText({
      data: {
        dates: [],
        files: {},
        history: { ...emptyHistory, nameMonsterMap: { 骷髅怪: { type: "精英怪" } } },
      },
    });
    expect(() => parseChudiTransferText(text)).toThrow("history.nameMonsterMap.骷髅怪.counts");
  });

  it("nameOrder 缺失时按空键序容忍", () => {
    const
      text = buildChudiText({
        data: {
          dates: [],
          files: {},
          history: {
            formDefaults: emptyHistory.formDefaults,
            nameMonsterMap: { 骷髅怪: { counts: ["62"], type: "精英怪" } },
          },
        },
      }),
      data = parseChudiTransferText(text);
    expect(data.history.nameOrder).toEqual([]);
    expect(Object.keys(data.history.nameMonsterMap)).toEqual(["骷髅怪"]);
  });
});

// #endregion

// #region 解析：呱唧地数据体校验

describe("解析：呱唧地数据体", () => {
  it("解析合法文件并保留全部数据", () => {
    const data = parseGuajidiTransferText(buildGuajidiText());
    expect(data.accounts).toEqual([sampleAccount]);
  });

  it("拒绝账号缺少必填字段", () => {
    const text = buildGuajidiText({ data: { accounts: [{ ...sampleAccount, password: "" }] } });
    expect(() => parseGuajidiTransferText(text)).toThrow("accounts[0].password 缺失或为空");
  });

  it("拒绝非法高亮规则", () => {
    const text = buildGuajidiText({
      data: { accounts: [{ ...sampleAccount, highlightRule: "weekly" as AccountRecord["highlightRule"] }] },
    });
    expect(() => parseGuajidiTransferText(text)).toThrow("accounts[0].highlightRule 取值非法");
  });

  it("容忍可选字段缺省", () => {
    const
      text = buildGuajidiText({
        data: { accounts: [{ account: "13800000000", accountName: "小号甲", id: "a-1", password: "pwd", uid: "123456789" }] },
      }),
      data = parseGuajidiTransferText(text);
    expect(data.accounts[INDEX_FIRST].highlightRule).toBeUndefined();
  });
});

// #endregion

// #region 文件名与描述文案

describe("文件名与描述文案", () => {
  it("生成带中文数据域标签与时间戳的文件名", () => {
    const exportedAt = new Date(TEST_YEAR, TEST_MONTH_DECEMBER, TEST_DAY, TEST_HOUR, TEST_MINUTE, TEST_SECOND).getTime();
    expect(buildTransferFileName(TRANSFER_KIND_CHUDI as TransferKind, exportedAt)).toBe(
      "monster-锄地-20261210-153045.json"
    );
    expect(buildTransferFileName(TRANSFER_KIND_GUAJIDI as TransferKind, exportedAt)).toBe(
      "monster-呱唧地-20261210-153045.json"
    );
  });

  it("描述文案统计日期文件、记录与历史数量", () => {
    const data: ChudiTransferData = {
      dates: ["2026-12-01", "2026-12-02"],
      files: { "2026-12-01": [sampleMonster, sampleMonster], "2026-12-02": [sampleMonster] },
      history: { formDefaults: { countByName: {}, nameByType: {} }, nameMonsterMap: {}, nameOrder: ["骷髅怪"] },
    };
    expect(describeChudiData(data)).toBe("共 2 个日期文件、3 条怪物记录、1 条名称历史");
  });

  it("描述文案统计账号数量", () => {
    const data: GuajidiTransferData = { accounts: [sampleAccount, sampleAccount] };
    expect(describeGuajidiData(data)).toBe("共 2 个账号");
  });
});

// #endregion
