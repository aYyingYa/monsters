import type {
  AccountFormValues,
  AccountView,
  CascadeResult,
  DishItem,
  HistoryState,
  Monster,
  MonsterFormValues,
  RecordResult,
  SummaryFormQuery,
  SummaryResult,
  TimerState,
  UpdateInfo,
} from "../../types/App";
import type {
  ChudiImportPreview,
  ChudiTransferData,
  GuajidiImportPreview,
  GuajidiTransferData,
} from "../../types/transfer";
import type {
  AppSettings,
  TimerFormSnapshot,
  WindowModeInfo,
  WindowPosition,
} from "../../types/settings";
import type { MonsterType } from "../../configs";

// #region 绑定接口声明（与 Go app.go 暴露的方法一一对应）

/**
 * Wails 注入 window.go.main.App 的绑定方法集
 */
interface WailsAppBindings {
  // 日期与怪物记录
  GetGameDate: () => Promise<string>;
  ListDates: () => Promise<string[]>;
  EnsureDate: (date: string) => Promise<void>;
  LoadMonsters: (date: string) => Promise<Monster[]>;
  ConfirmTimedRecord: (date: string, values: MonsterFormValues) => Promise<RecordResult>;
  InsertNoTimeRecord: (date: string, values: MonsterFormValues) => Promise<RecordResult>;
  UpdateMonster: (date: string, id: string, values: MonsterFormValues) => Promise<RecordResult>;
  DeleteMonster: (date: string, id: string) => Promise<void>;
  // 历史与级联
  LoadHistory: () => Promise<HistoryState>;
  SaveDishConfig: (rowTitle: string, items: DishItem[]) => Promise<HistoryState>;
  SetDefaultName: (monsterType: MonsterType, name: string) => Promise<HistoryState>;
  SetDefaultCount: (name: string, count: string) => Promise<HistoryState>;
  UpdateMonsterRecord: (oldName: string, name: string, counts: string[]) => Promise<HistoryState>;
  RemoveMonsterRecord: (name: string) => Promise<HistoryState>;
  UpdateCount: (name: string, oldCount: string, newCount: string) => Promise<HistoryState>;
  RemoveCount: (name: string, count: string) => Promise<HistoryState>;
  CascadeOnTypeChange: (monsterType: MonsterType) => Promise<CascadeResult>;
  CascadeOnNameSelect: (name: string) => Promise<CascadeResult>;
  // 统计摘要
  GetSummary: (date: string, query: SummaryFormQuery) => Promise<SummaryResult>;
  // 计时器
  TimerStart: () => Promise<TimerState>;
  TimerPause: () => Promise<TimerState>;
  TimerResume: () => Promise<TimerState>;
  TimerStop: () => Promise<TimerState>;
  TimerReset: () => Promise<TimerState>;
  TimerGetState: () => Promise<TimerState>;
  // 账号管理
  ListAccounts: () => Promise<AccountView[]>;
  AddAccount: (values: AccountFormValues) => Promise<void>;
  UpdateAccount: (id: string, values: AccountFormValues) => Promise<void>;
  DeleteAccount: (id: string) => Promise<void>;
  // 剪贴板
  CopyText: (text: string) => Promise<boolean>;
  CopyImage: (pngBase64: string) => Promise<boolean>;
  // 数据导入导出
  ExportChudiData: () => Promise<string>;
  PreviewChudiImport: () => Promise<ChudiImportPreview>;
  ApplyChudiImport: (data: ChudiTransferData) => Promise<string>;
  ExportGuajidiData: () => Promise<string>;
  PreviewGuajidiImport: () => Promise<GuajidiImportPreview>;
  ApplyGuajidiImport: (data: GuajidiTransferData) => Promise<string>;
  // 设置与窗口模式
  GetSettings: () => Promise<AppSettings>;
  SaveSettings: (settings: AppSettings) => Promise<AppSettings>;
  GetWindowMode: () => Promise<WindowModeInfo>;
  SetFloatingMode: (enabled: boolean) => Promise<string>;
  /** 设置是否启用应用帧直出（主进程前端渲染透明 RGBA 帧写共享内存供外部工具采集） */
  SetFrameStreamEnabled: (enabled: boolean) => Promise<AppSettings>;
  /** 推送一帧非预乘 RGBA8 像素（Base64）到主进程写入共享内存 */
  PushCaptureFrame: (width: number, height: number, rgbaBase64: string) => Promise<void>;
  SetFloatingClickThrough: (enabled: boolean) => Promise<AppSettings>;
  HideMainWindow: (remember: boolean) => Promise<void>;
  ConfirmQuit: (remember: boolean) => Promise<void>;
  ResetFloatingPosition: () => Promise<void>;
  GetWindowPosition: () => Promise<WindowPosition>;
  SetWindowPosition: (posX: number, posY: number) => Promise<void>;
  UpdateFloatingPosition: (posX: number, posY: number) => Promise<void>;
  SetTimerFormSnapshot: (snapshot: MonsterFormValues | null) => Promise<void>;
  SetActiveDate: (date: string) => Promise<void>;
  GetFormSnapshot: () => Promise<TimerFormSnapshot>;
  TimerStartBySnapshot: () => Promise<TimerState>;
  TimerStopBySnapshot: () => Promise<RecordResult>;
  // 自动更新
  CheckForUpdate: (manual: boolean) => Promise<UpdateInfo>;
  IgnoreUpdateVersion: (version: string) => Promise<void>;
  DownloadAndApplyUpdate: () => Promise<void>;
  // 调试日志
  ReportFrontendLog: (level: string, message: string) => Promise<void>;
  GetDebugLogPath: () => Promise<string>;
}

declare global {
  interface Window {
    /**
     * Wails 运行时注入的绑定命名空间（纯浏览器环境不存在）
     */
    go?: {
      main?: {
        App?: WailsAppBindings;
      };
    };
  }
}

// #endregion

// #region 桥接访问

/** 桥接不可用错误提示（在纯浏览器中打开时给出明确指引） */
const BRIDGE_UNAVAILABLE_MESSAGE = "Wails 桥接不可用：请通过 wails dev / wails build 启动应用",
  /**
   * 获取绑定方法集，桥接缺失时抛出明确错误
   * @returns 绑定方法集
   */
  getBindings = (): WailsAppBindings => {
    const bindings = window.go?.main?.App;
    if (!bindings) {
      throw new Error(BRIDGE_UNAVAILABLE_MESSAGE);
    }
    return bindings;
  };

export { getBindings };
export type { WailsAppBindings };
// #endregion
