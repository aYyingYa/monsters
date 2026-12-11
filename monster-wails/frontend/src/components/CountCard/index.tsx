import {
  COUNT_CARD_COPY_FAILURE_MESSAGE,
  COUNT_CARD_COPY_SUCCESS_PREFIX,
  COUNT_CARD_COPY_TITLE,
  COUNT_CARD_NOT_IN_WORLD_PREFIX,
  DISH_EDITOR_TITLE_SUFFIX,
  EMPTY_NAME_LIST_TEXT,
  SCREENSHOT_BUTTON_TITLE,
  SCREENSHOT_FAILURE_MESSAGE,
  SCREENSHOT_SUCCESS_MESSAGE,
  ZERO,
} from "../../configs";
import { Button, Card, Col, Divider, Modal, Row, Space, Tag, Tooltip } from "antd";
import { CameraOutlined } from "@ant-design/icons";
import type { DishItem } from "../../types/App";
import type { CountCardProps } from "./type";
import React, { useCallback, useRef, useState } from "react";
import { copyText } from "../../services/wailsBridge";
import DishItemsEditor from "../DishItemsEditor";
import styles from "./index.module.less";
import { toErrorMessage } from "../../utils/error";
import useSafeMessage from "../../hooks/useSafeMessage";
import useScreenshot from "../../hooks/useScreenshot";

// #region 纯函数工具

const
  /** 预期单个元素数量 */
  SINGLE_COUNT = 1,
  /** 可点菜 Tag 预设色 */
  DISH_TAG_COLOR = "cyan",
  /** 本世界已无 Tag 预设色 */
  GONE_TAG_COLOR = "orange",
  /** 高对比 Tag 语义样式（加大字号字重，提升聊天小图可读性） */
  TAG_SEMANTIC_STYLES: React.ComponentProps<typeof Tag>["styles"] = {
    root: { fontSize: 13, fontWeight: 500, lineHeight: "22px", paddingInline: 8 },
  },
  /**
   * 渲染「本世界已无」Tag 列表（空列表时展示占位符）
   * @param names 本世界已无名称列表
   * @returns Tag 节点列表
   */
  renderInWorldTags = (names: string[]): React.ReactNode => {
    if (names.length === ZERO) {
      return <span className={styles.rowPrefix}>{EMPTY_NAME_LIST_TEXT}</span>;
    }
    return names.map((name) => (
      <Tag color={GONE_TAG_COLOR} key={name} styles={TAG_SEMANTIC_STYLES} variant="outlined">
        {name}
      </Tag>
    ));
  },

// #endregion

// #region 统计卡片

  /**
   * 怪物统计卡片：本世界已无使用 Tag 展示；可点菜仅截图时在本世界已无上方展示，右键卡片可配置
   * @param props 组件属性
   * @returns 统计卡片控件
   */
  CountCard: React.FC<CountCardProps> = (props) => {
  // #region 解构属性与交互
  const
    { data, monsterType, dishItems, dishRowTitle, nameMonsterMap, onSaveDishConfig } = props,
    cardRef = useRef<HTMLDivElement>(null),
    message = useSafeMessage(),
    { capture } = useScreenshot(),
    [screenshotLoading, setScreenshotLoading] = useState(false),
    [dishModalOpen, setDishModalOpen] = useState(false),
    /** 当前卡片类型的可点菜列表（用于右键配置弹窗） */
    typedDishes = (dishItems ?? []).filter((item) => item.type === monsterType),
    /** 截图可点菜列表：剔除已进入「本世界已无」的对应怪物 */
    availableDishes = typedDishes.filter((item) => !(data.inWorldNames ?? []).includes(item.monsterName)),
    /** 当前类型可选的对应怪物名称候选 */
    monsterNameOptions = Object.entries(nameMonsterMap)
      .filter(([, record]) => record.type === monsterType)
      .map(([name]) => name),
    /** 截图卡片并写入系统剪贴板（可点菜行仅在截图中展开，失败时展示具体原因） */
    handleScreenshot = useCallback(async (): Promise<void> => {
      setScreenshotLoading(true);
      try {
        await capture(cardRef.current);
        message.success(SCREENSHOT_SUCCESS_MESSAGE);
      } catch (error) {
        message.error(`${SCREENSHOT_FAILURE_MESSAGE}：${toErrorMessage(error)}`);
      } finally {
        setScreenshotLoading(false);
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
    },
    /** 保存可点菜行字样与当前类型的可点菜配置 */
    handleSaveDishes = async (nextTitle: string, nextTypedItems: DishItem[]): Promise<void> => {
      await onSaveDishConfig(nextTitle, monsterType, nextTypedItems);
    };
  // #endregion

  // #region 渲染
  return (
    <div
      ref={cardRef}
      onContextMenu={(event) => {
        event.preventDefault();
        setDishModalOpen(true);
      }}
    >
      <Card
        className={styles.card}
        extra={
          <Tooltip title={COUNT_CARD_COPY_TITLE}>
            <div className={styles.progressClickable} data-testid="count-card-progress" onClick={handleCopyProgress}>
              <span className={styles.progressValue}>{data.count}</span>\{data.limit}
            </div>
          </Tooltip>
        }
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
          <Col className={styles.infoCol}>{data.remainingText}</Col>
          <Col className={styles.infoCol}>{data.active && data.carText}</Col>
        </Row>
        <Divider size="small" />
        {availableDishes.length >= SINGLE_COUNT && (
          <div className={styles.screenshotOnly} data-screenshot-only="true">
            <div className={styles.tagRow}>
              <span className={styles.rowPrefix}>{dishRowTitle}：</span>
              <div className={styles.tagList}>
                {availableDishes.map((item) => (
                  <Tag color={DISH_TAG_COLOR} key={item.id} styles={TAG_SEMANTIC_STYLES} variant="outlined">
                    {item.label}
                  </Tag>
                ))}
              </div>
            </div>
          </div>
        )}
        <div className={styles.tagRow}>
          <span className={styles.rowPrefix}>{COUNT_CARD_NOT_IN_WORLD_PREFIX}</span>
          <div className={styles.tagList}>
            {renderInWorldTags(data.inWorldNames ?? [])}
          </div>
        </div>
      </Card>
      <Modal
        footer={null}
        onCancel={() => setDishModalOpen(false)}
        open={dishModalOpen}
        title={`${data.title}${DISH_EDITOR_TITLE_SUFFIX}`}
      >
        <DishItemsEditor
          items={typedDishes}
          key={monsterType}
          monsterNameOptions={monsterNameOptions}
          monsterType={monsterType}
          onSave={handleSaveDishes}
          rowTitle={dishRowTitle}
        />
      </Modal>
    </div>
  );
  // #endregion
};

// #endregion

export default CountCard;
