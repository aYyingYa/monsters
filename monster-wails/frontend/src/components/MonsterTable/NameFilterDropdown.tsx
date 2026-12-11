import type { NameFilterDropdownProps } from "./type";
import {
  FILTER_CONFIRM_TEXT,
  FILTER_RESET_TEXT,
  NAME_FILTER_PLACEHOLDER,
  ZERO,
} from "../../configs";
import { Button, Input, Space } from "antd";
import React from "react";
import styles from "./index.module.less";

// #region 纯函数工具

const
  /** 首个筛选项下标 */
  FIRST_KEY_INDEX = 0,
  /**
   * 读取当前选中关键字
   * @param selectedKeys 已选筛选键
   * @returns 关键字字符串
   */
  resolveKeyword = (selectedKeys: React.Key[]): string => {
    if (selectedKeys.length === ZERO) {
      return "";
    }
    return String(selectedKeys[FIRST_KEY_INDEX]);
  },
  /**
   * 将输入值转换为筛选键数组
   * @param value 输入值
   * @returns 筛选键数组
   */
  toSelectedKeys = (value: string): React.Key[] => {
    if (value === "") {
      return [];
    }
    return [value];
  },

// #endregion

// #region 名称模糊筛选下拉框

  /**
   * 名称模糊筛选下拉框：回车或点击确定生效，支持一键重置
   * @param props 组件属性
   * @returns 筛选下拉框
   */
  NameFilterDropdown: React.FC<NameFilterDropdownProps> = (props) => {
    const
      { selectedKeys, onSelect, onConfirm, onClear } = props,
      keyword = resolveKeyword(selectedKeys),
      handleConfirm = (): void => {
        onConfirm({ closeDropdown: true });
      },
      handleReset = (): void => {
        onSelect([]);
        onClear?.({ closeDropdown: false });
        handleConfirm();
      };

    return (
      <div
        className={styles.nameFilter}
        onKeyDown={(event) => {
          event.stopPropagation();
        }}
      >
        <Input
          allowClear
          onChange={(event) => {
            onSelect(toSelectedKeys(event.target.value));
          }}
          onPressEnter={handleConfirm}
          placeholder={NAME_FILTER_PLACEHOLDER}
          value={keyword}
        />
        <Space className={styles.nameFilterActions}>
          <Button onClick={handleReset} size="small">
            {FILTER_RESET_TEXT}
          </Button>
          <Button onClick={handleConfirm} size="small" type="primary">
            {FILTER_CONFIRM_TEXT}
          </Button>
        </Space>
      </div>
    );
  };

// #endregion

export default NameFilterDropdown;
