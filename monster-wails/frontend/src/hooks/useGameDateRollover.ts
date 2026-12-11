import { useEffect } from "react";
import { DATA_SYNC_INTERVAL } from "../configs";

// #region 游戏日期跨天监听 Hook

/**
 * 监听游戏日期跨天（凌晨 4 点换日）：按数据同步周期检查，并在窗口聚焦/恢复可见时立即检查
 * @param onCheck 游戏日期检查回调
 */
const useGameDateRollover = (onCheck: () => Promise<void>): void => {
  useEffect(() => {
    let isCancelled = false;
    const
      runCheck = (): void => {
        if (isCancelled) {
          return;
        }
        onCheck().catch((): void => {
          // 检查失败保持现状，等待下次周期或聚焦重试
        });
      },
      handleVisibilityChange = (): void => {
        if (document.visibilityState === "visible") {
          runCheck();
        }
      },
      intervalId = window.setInterval(runCheck, DATA_SYNC_INTERVAL);
    window.addEventListener("focus", runCheck);
    document.addEventListener("visibilitychange", handleVisibilityChange);
    return (): void => {
      isCancelled = true;
      window.clearInterval(intervalId);
      window.removeEventListener("focus", runCheck);
      document.removeEventListener("visibilitychange", handleVisibilityChange);
    };
  }, [onCheck]);
};

// #endregion

export default useGameDateRollover;
