import "./index.less";
import "dayjs/locale/zh-cn";
import { App as AntdApp, ConfigProvider, theme } from "antd";
import App from "./App.tsx";
import ErrorBoundary from "./components/ErrorBoundary";
import { createRoot } from "react-dom/client";
import dayjs from "dayjs";
import zhCN from "antd/locale/zh_CN";
import { installGlobalErrorHooks, reportDebugLog } from "./utils/debugLogger";

installGlobalErrorHooks();
dayjs.locale("zh-cn");

const
  root = document.getElementById("root"),
  { darkAlgorithm } = theme;

if (root) {
  createRoot(root).render(
    <ErrorBoundary>
      <AntdApp style={{ height: "100%", width: "100%" }}>
        <ConfigProvider locale={zhCN} theme={{ algorithm: darkAlgorithm }}>
          <App />
        </ConfigProvider>
      </AntdApp>
    </ErrorBoundary>
  );
  reportDebugLog("BOOT", "React createRoot().render() 已调用");
} else {
  reportDebugLog("ERROR", "未找到 #root 挂载节点");
}
