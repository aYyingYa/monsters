import { toCanvas } from "html-to-image";
import {
  FRAME_CAPTURE_CSS_HEIGHT,
  FRAME_CAPTURE_CSS_WIDTH,
  FRAME_CAPTURE_PIXEL_RATIO,
  FRAME_ERROR_LOG_THROTTLE_MS,
  FRAME_SETTINGS_POLL_INTERVAL_MS,
} from "../../configs";
import FloatingPanel from "../FloatingPanel";
import React, { useEffect, useRef, useState } from "react";
import styles from "./index.module.less";
import { fnv1aHashBytes, uint8BytesToBase64 } from "./frameUtils";
import { formatDebugError, reportDebugLog } from "../../utils/debugLogger";
import { getSettings, onCaptureFrameTick, pushCaptureFrame } from "../../services/wailsBridge";

// #region 类型定义与常量

/** 单帧采集负载（像素哈希与 Base64 编码） */
interface FramePayload {
  /** 非预乘 RGBA 像素字节 Base64 编码 */
  base64: string;
  /** 像素字节 FNV-1a 32 位哈希 */
  hash: number;
  /** 帧高度（物理像素） */
  height: number;
  /** 帧宽度（物理像素） */
  width: number;
}

/** 节拍回调所需的运行期可变引用集合（全部从 ref 实时读取，避免闭包过期） */
interface TickContext {
  /** 最新开关状态引用 */
  enabledRef: { current: boolean };
  /** 单帧在途互斥标记引用 */
  inFlightRef: { current: boolean };
  /** 上次错误日志时间戳引用 */
  lastErrorAtRef: { current: number };
  /** 上次成功推送哈希引用 */
  lastHashRef: { current: number | null };
  /** 离屏捕获目标 DOM 引用 */
  targetRef: { current: HTMLDivElement | null };
}

// #endregion

// #region 模块级捕获辅助函数

const
  /** 坐标与宽高零偏移常量 */
  ZERO = 0,
  /** Canvas 2D 上下文类型名 */
  CANVAS_CONTEXT_2D = "2d",
  /** 日志告警级别 */
  LOG_LEVEL_WARN = "WARN",
  /**
   * 调用 html-to-image 将目标节点渲染为带原生 Alpha 透明通道的画布
   * @param target 目标 DOM 节点
   * @returns 渲染完成的画布
   */
  renderTargetCanvas = (target: HTMLElement): Promise<HTMLCanvasElement> =>
    toCanvas(target, {
      height: FRAME_CAPTURE_CSS_HEIGHT,
      pixelRatio: FRAME_CAPTURE_PIXEL_RATIO,
      skipFonts: true,
      style: {
        height: `${FRAME_CAPTURE_CSS_HEIGHT}px`,
        left: "0px",
        margin: "0px",
        position: "static",
        top: "0px",
        transform: "none",
        width: `${FRAME_CAPTURE_CSS_WIDTH}px`,
      },
      width: FRAME_CAPTURE_CSS_WIDTH,
    }),
  /**
   * 从画布提取像素负载（RGBA 字节、FNV-1a 哈希与 Base64）
   * @param canvas 源画布
   * @returns 帧负载；2D 上下文不可用时返回 null
   */
  extractFramePayload = (canvas: HTMLCanvasElement): FramePayload | null => {
    const ctx = canvas.getContext(CANVAS_CONTEXT_2D);
    if (ctx !== null) {
      const { data: pixelBytes } = ctx.getImageData(ZERO, ZERO, canvas.width, canvas.height);
      return {
        base64: uint8BytesToBase64(pixelBytes),
        hash: fnv1aHashBytes(pixelBytes),
        height: canvas.height,
        width: canvas.width,
      };
    }
    return null;
  },
  /**
   * 渲染目标节点并提取帧负载
   * @param target 目标 DOM 节点
   * @returns 帧负载或 null
   */
  captureTargetPayload = async (target: HTMLElement): Promise<FramePayload | null> => {
    const canvas = await renderTargetCanvas(target);
    return extractFramePayload(canvas);
  },
  /**
   * 按节流间隔输出采集帧失败日志（间隔达到阈值才上报并刷新时间戳）
   * @param lastErrorAtRef 上次错误日志时间戳引用
   * @param error 捕获到的异常
   */
  reportThrottledFrameError = (lastErrorAtRef: { current: number }, error: unknown): void => {
    const nowMs = Date.now();
    if (nowMs - lastErrorAtRef.current >= FRAME_ERROR_LOG_THROTTLE_MS) {
      lastErrorAtRef.current = nowMs;
      reportDebugLog(LOG_LEVEL_WARN, `采集帧直出推送失败（${FRAME_ERROR_LOG_THROTTLE_MS}ms 节流）：${formatDebugError(error)}`);
    }
  },
  /**
   * 当帧负载有效且像素哈希与上次成功推送不同（或未推送过）时推送至 Go 侧并更新哈希基准
   * @param payload 帧负载（null 表示画布上下文不可用）
   * @param lastHashRef 上次成功推送哈希引用
   */
  pushFrameIfChanged = (
    payload: FramePayload | null,
    lastHashRef: { current: number | null },
  ): Promise<void> => {
    if (payload === null || payload.hash === lastHashRef.current) {
      return Promise.resolve();
    }
    const frame = payload;
    return pushCaptureFrame(frame.width, frame.height, frame.base64).then(() => {
      lastHashRef.current = frame.hash;
    });
  },
  /**
   * 执行一次采集节拍：开关关闭、上一帧在途或无目标节点时直接跳过；像素哈希未变化不重复推送
   * @param context 运行期引用集合
   */
  runCaptureTick = async (context: TickContext): Promise<void> => {
    const
      { enabledRef, inFlightRef, lastErrorAtRef, lastHashRef } = context,
      { current: target } = context.targetRef;
    if (target === null || !enabledRef.current || inFlightRef.current) {
      return;
    }
    inFlightRef.current = true;
    try {
      await pushFrameIfChanged(await captureTargetPayload(target), lastHashRef);
    } catch (error) {
      reportThrottledFrameError(lastErrorAtRef, error);
    } finally {
      inFlightRef.current = false;
    }
  },
  /**
   * 采集帧直出组件：仅在主进程挂载，于屏幕外正常排版隐藏宿主内渲染同一 FloatingPanel 并按节拍直出透明 RGBA 帧
   * @returns 开关开启时渲染离屏宿主，关闭时返回 null
   */
  FrameEmitter: React.FC = () => {
    const
      /** 采集帧直出开关状态（控制隐藏面板挂载与卸载） */
      [enabled, setEnabled] = useState(false),
      /** 离屏捕获目标 DOM 引用 */
      targetRef = useRef<HTMLDivElement | null>(null),
      /** 最新开关状态引用（供节拍事件回调同步读取） */
      enabledRef = useRef(false),
      /** 单帧在途互斥标记引用（防并发重入） */
      inFlightRef = useRef(false),
      /** 上次成功推送帧的 FNV-1a 哈希（null 表示尚未成功推送，保证首帧必发） */
      lastHashRef = useRef<number | null>(null),
      /** 上次输出推送错误日志的时间戳（毫秒） */
      lastErrorAtRef = useRef(ZERO);

    // 挂载时立即读取一次设置并周期轮询同步（外部 SaveSettings 改动也能在轮询周期内自动启停）
    useEffect(() => {
      const
        /** 同步开关状态；从关闭切到开启时重置哈希基准确保首帧必发 */
        applyEnabled = (nextEnabled: boolean): void => {
          if (!enabledRef.current && nextEnabled) {
            lastHashRef.current = null;
          }
          enabledRef.current = nextEnabled;
          setEnabled(nextEnabled);
        },
        /** 拉取一次设置并应用到本地状态（失败静默等待下轮） */
        pollSettings = (): void => {
          getSettings()
            .then((settings) => {
              applyEnabled(settings.frameStreamEnabled);
            })
            .catch((): void => {
              // 读取设置失败静默下轮重试
            });
        },
        pollTimerId = window.setInterval(pollSettings, FRAME_SETTINGS_POLL_INTERVAL_MS);
      pollSettings();
      return (): void => {
        window.clearInterval(pollTimerId);
      };
    }, []);

    // 订阅主进程捕获节拍事件（开关状态经 ref 读取，仅需订阅一次）
    useEffect(() => {
      const tickContext: TickContext = { enabledRef, inFlightRef, lastErrorAtRef, lastHashRef, targetRef };
      return onCaptureFrameTick(() => {
        runCaptureTick(tickContext).catch((error: unknown) => {
          reportThrottledFrameError(lastErrorAtRef, error);
        });
      });
    }, []);

    if (!enabled) {
      return null;
    }
    return (
      <div className={styles.host}>
        <div className={styles.captureBox} ref={targetRef}>
          <FloatingPanel />
        </div>
      </div>
    );
  };

// #endregion

export default FrameEmitter;
