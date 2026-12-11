import { Component, type ErrorInfo, type ReactNode } from "react";
import { Button, Typography } from "antd";
import { formatDebugError, reportDebugLog } from "../../utils/debugLogger";
import { getBindings } from "../../services/bridge/bindings";

// #region 渲染错误兜底组件

interface ErrorBoundaryProps {
  children: ReactNode;
}

interface ErrorBoundaryState {
  error: Error | null;
  logPath: string;
}

/**
 * 全局渲染错误边界：捕获子树渲染异常并写入 monster-debug.log，避免黑屏无提示
 */
class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  state: ErrorBoundaryState = {
    error: null,
    logPath: "",
  };

  /**
   * 捕获渲染阶段异常
   * @param error 抛出的异常
   * @returns 更新后的状态
   */
  static getDerivedStateFromError(error: Error): Partial<ErrorBoundaryState> {
    return { error };
  }

  /**
   * 异常提交后上报组件堆栈并读取日志路径
   * @param error 抛出的异常
   * @param errorInfo React 组件堆栈信息
   */
  componentDidCatch(error: Error, errorInfo: ErrorInfo): void {
    reportDebugLog(
      "react-crash",
      `${formatDebugError(error)}\nComponentStack:\n${errorInfo.componentStack ?? ""}`
    );
    getBindings()
      .GetDebugLogPath()
      .then((logPath) => {
        this.setState({ logPath });
      })
      .catch((): void => {
        // 读取日志路径失败时仅展示错误详情
      });
  }

  /**
   * 渲染兜底错误面板或正常子树
   * @returns 页面节点
   */
  render(): ReactNode {
    const { error, logPath } = this.state;
    if (error === null) {
      return this.props.children;
    }
    return (
      <div style={{ background: "#1f1f1f", color: "#e8e8e8", minHeight: "100vh", padding: 32 }}>
        <Typography.Title level={4} style={{ color: "#ff7875" }}>
          页面渲染出现异常
        </Typography.Title>
        <Typography.Paragraph style={{ color: "#ffa39e", whiteSpace: "pre-wrap" }}>
          {formatDebugError(error)}
        </Typography.Paragraph>
        {logPath !== "" && (
          <Typography.Paragraph style={{ color: "#8c8c8c" }}>
            调试日志已写入：{logPath}
          </Typography.Paragraph>
        )}
        <Button type="primary" onClick={() => window.location.reload()}>
          重新加载
        </Button>
      </div>
    );
  }
}

// #endregion

export default ErrorBoundary;
