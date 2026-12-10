import React, { useCallback, useEffect, useRef, useState } from "react";
import type { WindowPosition } from "../../types/settings";
import { toErrorMessage } from "../../utils/error";
import {
  getWindowPosition,
  setWindowPosition,
  updateFloatingPosition,
} from "../../services/wailsBridge";

// #region 常量与拖拽状态类型

/** 手动拖拽会话（记录屏幕起点与窗口起点，位移经 requestAnimationFrame 合帧下发） */
interface DragSession {
  /** 待执行的动画帧 ID（null 表示空闲） */
  frameId: number | null;
  /** 最近一次计算的目标横坐标 */
  latestX: number;
  /** 最近一次计算的目标纵坐标 */
  latestY: number;
  /** 按下时窗口左上角横坐标（未返回前为 null） */
  originX: number | null;
  /** 按下时窗口左上角纵坐标（未返回前为 null） */
  originY: number | null;
  /** 按下时鼠标屏幕横坐标 */
  startMouseX: number;
  /** 按下时鼠标屏幕纵坐标 */
  startMouseY: number;
}

/** 浮窗拖拽 Hook 返回值 */
interface UseFloatingDragResult {
  /** 是否正在拖拽 */
  dragging: boolean;
  /** 左键按下处理函数 */
  handleMouseDown: (event: React.MouseEvent<HTMLDivElement>) => void;
}

const
  /** 鼠标左键按键码 */
  PRIMARY_MOUSE_BUTTON = 0,
  /** 零坐标 */
  ZERO_POSITION = 0,
  /**
   * 按动画帧合帧下发窗口移动（避免高频 mousemove 造成 IPC 洪泛）
   * @param session 当前拖拽会话
   */
  scheduleWindowMove = (session: DragSession): void => {
    if (session.frameId !== null) {
      return;
    }
    session.frameId = window.requestAnimationFrame((): void => {
      session.frameId = null;
      setWindowPosition(session.latestX, session.latestY).catch((): void => {
        // 拖动中移动失败不打断交互，松手时会统一持久化
      });
    });
  },
  /**
   * 松手后持久化最终浮窗位置（未取到起点或未发生位移时不写盘）
   * @param session 已结束的拖拽会话
   * @param onError 错误提示回调
   */
  persistDragPosition = (
    session: DragSession,
    onError: (content: string) => void
  ): void => {
    if (session.frameId !== null) {
      window.cancelAnimationFrame(session.frameId);
      session.frameId = null;
    }
    if (session.originX === null || session.originY === null) {
      return;
    }
    if (session.latestX === session.originX && session.latestY === session.originY) {
      return;
    }
    updateFloatingPosition(session.latestX, session.latestY).catch((error: unknown) => {
      onError(toErrorMessage(error));
    });
  },
  /**
   * 浮窗手动拖拽 Hook：左键按住实时移动窗口，松手持久化位置
   * @param onError 错误提示回调
   * @returns 拖拽状态与鼠标按下处理函数
   */
  useFloatingDrag = (onError: (content: string) => void): UseFloatingDragResult => {
    const
      [dragging, setDragging] = useState(false),
      dragSessionRef = useRef<DragSession | null>(null),
      endDrag = useCallback((): void => {
        const session = dragSessionRef.current;
        if (session === null) {
          return;
        }
        dragSessionRef.current = null;
        setDragging(false);
        persistDragPosition(session, onError);
      }, [onError]),
      handleMouseMove = useCallback((event: MouseEvent): void => {
        const session = dragSessionRef.current;
        if (session === null || session.originX === null || session.originY === null) {
          return;
        }
        session.latestX = session.originX + Math.round(event.screenX - session.startMouseX);
        session.latestY = session.originY + Math.round(event.screenY - session.startMouseY);
        scheduleWindowMove(session);
      }, []),
      handleMouseUp = useCallback((): void => {
        endDrag();
      }, [endDrag]),
      handleMouseDown = (event: React.MouseEvent<HTMLDivElement>): void => {
        if (event.button !== PRIMARY_MOUSE_BUTTON || dragSessionRef.current !== null) {
          return;
        }
        event.preventDefault();
        const session: DragSession = {
          frameId: null,
          latestX: ZERO_POSITION,
          latestY: ZERO_POSITION,
          originX: null,
          originY: null,
          startMouseX: event.screenX,
          startMouseY: event.screenY,
        };
        dragSessionRef.current = session;
        setDragging(true);
        window.addEventListener("mousemove", handleMouseMove);
        window.addEventListener("mouseup", handleMouseUp);
        getWindowPosition()
          .then((position: WindowPosition) => {
            if (dragSessionRef.current === session) {
              session.originX = position.x;
              session.originY = position.y;
              session.latestX = position.x;
              session.latestY = position.y;
            }
          })
          .catch((error: unknown) => {
            onError(toErrorMessage(error));
          });
      };

    useEffect(() => (): void => {
      window.removeEventListener("mousemove", handleMouseMove);
      window.removeEventListener("mouseup", handleMouseUp);
    }, [handleMouseMove, handleMouseUp]);

    return { dragging, handleMouseDown };
  };

// #endregion

export default useFloatingDrag;
