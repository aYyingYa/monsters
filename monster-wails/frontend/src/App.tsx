import { GUAJIDI_PATH, HOME_PATH, SETTINGS_PATH, resolveRoutePath, useHashPath } from "./router/hashRouter";
import BottomNav from "./components/BottomNav";
import CloseConfirmModal from "./components/CloseConfirmModal";
import FloatingPanel from "./components/FloatingPanel";
import GuajidiPage from "./pages/GuajidiPage";
import HomePage from "./pages/HomePage";
import React, { useEffect, useState } from "react";
import SettingsPage from "./pages/SettingsPage";
import styles from "./App.module.less";
import UpdateModal from "./components/UpdateModal";
import type { WindowModeInfo } from "./types/settings";
import { getWindowMode, onCaptureMirrorGreenScreen, onCloseRequested } from "./services/wailsBridge";
import { reportDebugLog } from "./utils/debugLogger";

// #region 路由容器工具

const
  /** 窗口模式读取超时时间（毫秒）：超时后按主窗口模式继续渲染，避免桥接卡死导致永久黑屏 */
  WINDOW_MODE_TIMEOUT_MS = 3000,
  /**
   * 计算锄地页保活容器类名（非锄地路由仅隐藏不卸载，保留表单、表格分页与计时状态）
   * @param path 当前路由路径
   * @returns 容器类名
   */
  resolveHomePaneClassName = (path: string): string => {
    if (path === HOME_PATH) {
      return styles.pagePane;
    }
    return `${styles.pagePane} ${styles.pageHidden}`;
  },
  /**
   * 合并镜像绿幕开关到窗口模式状态（非镜像窗口或空状态原样返回）
   * @param prev 当前窗口模式
   * @param enabled 最新绿幕开关
   * @returns 更新后的窗口模式
   */
  mergeMirrorGreenFlag = (
    prev: WindowModeInfo | null,
    enabled: boolean,
  ): WindowModeInfo | null => {
    if (prev === null || !prev.captureMirror) {
      return prev;
    }
    return { ...prev, captureMirrorGreenScreen: enabled };
  },
  /**
   * 应用主组件：按进程角色渲染浮窗或主界面（hash 路由 + 底部导航布局；锄地页保活隐藏不卸载）
   * @returns 应用根组件
   */
  App: React.FC = () => {
  // #region 路由解析、窗口模式与默认重定向
  const
    rawPath = useHashPath(),
    path = resolveRoutePath(rawPath),
    /** 窗口模式（null 为加载中，期间展示启动占位） */
    [windowMode, setWindowMode] = useState<WindowModeInfo | null>(null),
    /** 关闭行为确认弹窗是否打开 */
    [closeModalOpen, setCloseModalOpen] = useState(false);

  // 订阅 Go 侧关闭按钮拦截事件：未记住选择时弹出行为确认框（原浮窗与采集镜像子进程均不订阅）
  useEffect(() => {
    if (windowMode === null || windowMode.floating || Boolean(windowMode.captureMirror)) {
      return (): void => {
        // 加载中、浮窗或采集镜像进程无需订阅关闭事件
      };
    }
    return onCloseRequested(() => {
      setCloseModalOpen(true);
    });
  }, [windowMode]);

  // 根路径重定向到首页（替换 hash 触发重渲染）
  useEffect(() => {
    if (path !== rawPath) {
      window.location.replace(`#${path}`);
    }
  }, [path, rawPath]);

  // 启动时读取窗口模式并订阅绿幕开关事件（3 秒未返回则兜底进入主界面并记录日志）
  useEffect(() => {
    let settled = false;
    reportDebugLog("BOOT", "App 已挂载，开始调用 GetWindowMode");
    const
      timeoutId = window.setTimeout(() => {
        if (!settled) {
          reportDebugLog("WARN", `GetWindowMode ${WINDOW_MODE_TIMEOUT_MS}ms 未返回，兜底按主窗口渲染`);
          setWindowMode({ floating: false, version: "" });
        }
      }, WINDOW_MODE_TIMEOUT_MS),
      unsubscribeGreen = onCaptureMirrorGreenScreen((enabled) => {
        setWindowMode((prev) => mergeMirrorGreenFlag(prev, enabled));
      });
    getWindowMode()
      .then((mode) => {
        settled = true;
        window.clearTimeout(timeoutId);
        reportDebugLog("BOOT", `GetWindowMode 返回: floating=${mode.floating}, captureMirror=${Boolean(mode.captureMirror)}, version=${mode.version}`);
        setWindowMode(mode);
      })
      .catch((error: unknown) => {
        settled = true;
        window.clearTimeout(timeoutId);
        reportDebugLog("ERROR", `GetWindowMode 失败: ${String(error)}`);
        setWindowMode({ floating: false, version: "" });
      });
    return (): void => {
      unsubscribeGreen();
      window.clearTimeout(timeoutId);
    };
  }, []);

  // 原浮窗与采集镜像进程共用浮窗基础类；镜像按绿幕开关叠加 #12141a 深底或 #00FF00 绿幕底
  useEffect(() => {
    const
      floating = windowMode !== null && (windowMode.floating || Boolean(windowMode.captureMirror)),
      mirror = windowMode !== null && Boolean(windowMode.captureMirror),
      mirrorGreen = mirror && Boolean(windowMode?.captureMirrorGreenScreen);
    document.body.classList.toggle("floating-mode", floating);
    document.body.classList.toggle("floating-capture-mirror", mirror);
    document.body.classList.toggle("floating-capture-mirror-green", mirrorGreen);
    return (): void => {
      document.body.classList.remove("floating-mode");
      document.body.classList.remove("floating-capture-mirror");
      document.body.classList.remove("floating-capture-mirror-green");
    };
  }, [windowMode]);
  // #endregion

  // #region 渲染
  if (windowMode === null) {
    return <div className={styles.bootLoading} />;
  }
  if (windowMode.floating || windowMode.captureMirror) {
    return <FloatingPanel />;
  }
  return (
    <div className={styles.layout}>
      <main className={styles.content}>
        <div className={resolveHomePaneClassName(path)}>
          <HomePage />
        </div>
        {path === GUAJIDI_PATH && <GuajidiPage />}
        {path === SETTINGS_PATH && <SettingsPage />}
      </main>
      <BottomNav activePath={path} />
      <CloseConfirmModal
        onCancel={() => {
          setCloseModalOpen(false);
        }}
        open={closeModalOpen}
      />
      <UpdateModal />
    </div>
  );
  // #endregion
};

// #endregion

export default App;
