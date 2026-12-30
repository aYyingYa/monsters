// #region 桥接桶文件（按域拆分，统一从这里导出；测试 mock 本模块即可替换全部桥接）
export {
  addAccount,
  deleteAccount,
  listAccounts,
  updateAccount,
} from "./bridge/accountBridge";
export {
  cascadeOnNameSelect,
  cascadeOnTypeChange,
  loadHistory,
  removeCount,
  removeMonsterRecord,
  saveDishConfig,
  setDefaultCount,
  setDefaultName,
  updateCount,
  updateMonsterRecord,
} from "./bridge/historyBridge";
export {
  confirmTimedRecord,
  deleteMonster,
  ensureDate,
  getGameDate,
  insertNoTimeRecord,
  listDates,
  loadMonsters,
  updateMonster,
} from "./bridge/monsterBridge";
export {
  copyImage,
  copyText,
  getSummary,
  timerGetState,
  timerPause,
  timerReset,
  timerResume,
  timerStart,
  timerStop,
} from "./bridge/systemBridge";
export {
  applyChudiImport,
  applyGuajidiImport,
  exportChudiData,
  exportGuajidiData,
  previewChudiImport,
  previewGuajidiImport,
} from "./bridge/transferBridge";
export {
  onCaptureMirrorGreenScreen,
  onCloseRequested,
  onUpdateAvailable,
  onUpdateProgress,
  onWorldToggled,
  openExternalURL,
} from "./bridge/runtimeBridge";
export {
  checkForUpdate,
  downloadAndApplyUpdate,
  ignoreUpdateVersion,
} from "./bridge/updateBridge";
export {
  confirmQuit,
  getFormSnapshot,
  getSettings,
  getWindowMode,
  getWindowPosition,
  hideMainWindow,
  resetFloatingPosition,
  saveSettings,
  setActiveDate,
  setFloatingCaptureMirror,
  setFloatingCaptureMirrorGreenScreen,
  setFloatingClickThrough,
  setFloatingMode,
  setTimerFormSnapshot,
  setWindowPosition,
  timerStartBySnapshot,
  timerStopBySnapshot,
  updateFloatingPosition,
} from "./bridge/settingsBridge";
export type {
  ChudiImportPreview,
  ChudiTransferData,
  GuajidiImportPreview,
  GuajidiTransferData,
} from "../types/transfer";
export type { AppSettings, HotkeyAction, WindowModeInfo, WindowPosition } from "../types/settings";
export type { UpdateInfo } from "../types/update";
// #endregion
