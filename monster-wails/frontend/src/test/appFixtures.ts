import type { AppSettings } from "../types/settings";
import type { HistoryState, SummaryResult, TimerState } from "../types/App";

// #region App 级测试共享夹具（避免单测试文件超出行数限制）

export const
  /** 默认应用设置夹具 */
  SETTINGS_FIXTURE: AppSettings = {
    autoCheckUpdate: true,
    closeAction: "tray",
    floatingCaptureMirror: false,
    floatingClickThrough: false,
    floatingMode: true,
    hotkeys: { timerStart: "F1", timerStop: "F2" },
    ignoredUpdateVersion: "",
    notifyDurationMs: 800,
    notifyOnHotkey: true,
    notifyOnLimitReached: true,
    notifyOnTimerEnd: true,
    rememberCloseAction: false,
  },
  /** 空闲计时状态夹具 */
  IDLE_TIMER_FIXTURE: TimerState = {
    elapsedMs: 0,
    mode: "idle",
    snapshotAt: 0,
  },
  /** 统计卡片夹具 */
  CARD_STUB_FIXTURE = {
    active: false,
    carText: "",
    count: 0,
    inWorldNames: [] as string[],
    limit: 400,
    limitWarningText: "",
    notInWorldText: "本世界已无：",
    progressText: "0/400",
    remainingText: "",
    title: "精英怪",
  },
  /** 统计摘要夹具 */
  SUMMARY_STUB_FIXTURE: SummaryResult = {
    default: { ...CARD_STUB_FIXTURE, limit: 2000, progressText: "0/2000", title: "小怪" },
    elite: CARD_STUB_FIXTURE,
  },
  /** 空历史状态夹具 */
  EMPTY_HISTORY_FIXTURE: HistoryState = {
    dishItems: [],
    dishRowTitle: "可点菜：",
    formDefaults: { countByName: {}, nameByType: {} },
    nameMonsterMap: {},
    nameOrder: [],
  };

// #endregion
