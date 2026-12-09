import {
  COUNT_CARD_COPY_FAILURE_MESSAGE,
  COUNT_CARD_COPY_SUCCESS_PREFIX,
  COUNT_CARD_COPY_TITLE,
  COUNT_CARD_MARGIN_BOTTOM,
  SCREENSHOT_BUTTON_TITLE,
  SCREENSHOT_FAILURE_MESSAGE,
  SCREENSHOT_SUCCESS_MESSAGE,
} from "../../configs";
import { Button, Card, Col, Divider, Row, Space, Tooltip } from "antd";
import { CameraOutlined } from "@ant-design/icons";
import type { CountCardProps } from "./type";
import React, { useCallback, useRef, useState } from "react";
import { copyText } from "../../services/wailsBridge";
import useSafeMessage from "../../hooks/useSafeMessage";
import useScreenshot from "../../hooks/useScreenshot";

// #region 统计卡片
/**
 * 怪物统计卡片（纯渲染，展示数据全部来自 Go 侧）
 * @param props 组件属性
 * @returns 统计卡片控件
 */
const CountCard: React.FC<CountCardProps> = (props) => {
  // #region 解构属性与交互
  const
    { data } = props,
    cardRef = useRef<HTMLDivElement>(null),
    message = useSafeMessage(),
    { capture } = useScreenshot(),
    [screenshotLoading, setScreenshotLoading] = useState(false),
    /** 截图卡片并写入系统剪贴板 */
    handleScreenshot = useCallback(async (): Promise<void> => {
      if (!cardRef.current) {
        message.error(SCREENSHOT_FAILURE_MESSAGE);
        return;
      }
      setScreenshotLoading(true);
      const success = await capture(cardRef.current);
      setScreenshotLoading(false);
      if (success) {
        message.success(SCREENSHOT_SUCCESS_MESSAGE);
      } else {
        message.error(SCREENSHOT_FAILURE_MESSAGE);
      }
    }, [capture, message]),
    /** 复制数量进度文本（如 62/400）到剪贴板 */
    handleCopyProgress = async (): Promise<void> => {
      const isCopied = await copyText(data.progressText).catch(() => false);
      if (isCopied) {
        message.success(`${COUNT_CARD_COPY_SUCCESS_PREFIX}${data.progressText}`);
      } else {
        message.error(COUNT_CARD_COPY_FAILURE_MESSAGE);
      }
    };
  // #endregion

  // #region 渲染
  return (
    <div ref={cardRef}>
      <Card
        extra={
          <Tooltip title={COUNT_CARD_COPY_TITLE}>
            <div data-testid="count-card-progress" onClick={handleCopyProgress} style={{ cursor: "pointer" }}>
              <span style={{ fontSize: "24px" }}>{data.count}</span>\{data.limit}
            </div>
          </Tooltip>
        }
        style={{ marginBottom: COUNT_CARD_MARGIN_BOTTOM }}
        title={
          <Space align="center" size={8}>
            <span>{data.title}</span>
            <Tooltip title={SCREENSHOT_BUTTON_TITLE}>
              <Button
                data-screenshot-exclude
                icon={<CameraOutlined />}
                loading={screenshotLoading}
                onClick={handleScreenshot}
                size="small"
                type="text"
              />
            </Tooltip>
          </Space>
        }
        variant="borderless"
      >
        <Row gutter={8}>
          <Col span={12}>{data.remainingText}</Col>
          <Col span={12}>{data.active && data.carText}</Col>
        </Row>
        <Divider size="small" />
        <div>{data.notInWorldText}</div>
      </Card>
    </div>
  );
  // #endregion
};
// #endregion

export default CountCard;
