import { DeleteOutlined, PlusOutlined } from "@ant-design/icons";
import { AutoComplete, Button, Input, Typography } from "antd";
import React, { useState } from "react";
import type { DishItem } from "../../types/App";
import type { DishItemsEditorProps } from "./type";
import {
  DISH_ADD_BUTTON_TEXT,
  DISH_EDITOR_EXTRA,
  DISH_LABEL_PLACEHOLDER,
  DISH_MONSTER_PLACEHOLDER,
  DISH_ROW_TITLE_LABEL,
  DISH_ROW_TITLE_PLACEHOLDER,
  DISH_SAVE_BUTTON_TEXT,
  DISH_SAVE_SUCCESS_MESSAGE,
} from "../../configs";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";

// #region 纯函数工具

const
  /**
   * 计算展示名变更后的对应怪物名（未单独修改过时自动跟随展示名）
   * @param item 原可点菜项
   * @param nextLabel 新展示名
   * @returns 对应怪物名
   */
  resolveSyncedMonster = (item: DishItem, nextLabel: string): string => {
    if (item.monsterName === "" || item.monsterName === item.label) {
      return nextLabel;
    }
    return item.monsterName;
  },

// #endregion

// #region 可点菜编辑器（卡片右键弹窗与设置页共用）

  /**
   * 可点菜编辑器：按类型增删改可点菜（展示名与对应怪物名分离；切换类型时由父组件通过 key 重置草稿）
   * @param props 组件属性
   * @returns 可点菜编辑器
   */
  DishItemsEditor: React.FC<DishItemsEditorProps> = (props) => {
    const
      { monsterType, items, rowTitle, monsterNameOptions, onSave } = props,
      message = useSafeMessage(),
      [draft, setDraft] = useState<DishItem[]>(items),
      [titleDraft, setTitleDraft] = useState(rowTitle),
      [saving, setSaving] = useState(false),
      /** 更新指定行的展示名称 */
      handleLabelChange = (id: string, nextLabel: string): void => {
        setDraft((prev) =>
          prev.map((item) => {
            if (item.id !== id) {
              return item;
            }
            return {
              ...item,
              label: nextLabel,
              monsterName: resolveSyncedMonster(item, nextLabel),
            };
          })
        );
      },
      /** 更新指定行的对应怪物名称 */
      handleMonsterChange = (id: string, nextMonster: string): void => {
        setDraft((prev) =>
          prev.map((item) => {
            if (item.id !== id) {
              return item;
            }
            return { ...item, monsterName: nextMonster };
          })
        );
      },
      /** 添加一行可点菜 */
      handleAdd = (): void => {
        setDraft((prev) => [
          ...prev,
          { id: `draft-${Date.now()}-${prev.length}`, label: "", monsterName: "", type: monsterType },
        ]);
      },
      /** 删除指定行 */
      handleRemove = (id: string): void => {
        setDraft((prev) => prev.filter((item) => item.id !== id));
      },
      /** 保存当前类型可点菜配置 */
      handleSave = async (): Promise<void> => {
        setSaving(true);
        try {
          await onSave(titleDraft, draft);
          message.success(DISH_SAVE_SUCCESS_MESSAGE);
        } catch (error) {
          message.warning(toErrorMessage(error));
        } finally {
          setSaving(false);
        }
      };

    return (
      <div className={styles.editor}>
        <div className={styles.row}>
          <span>{DISH_ROW_TITLE_LABEL}</span>
          <Input
            aria-label={DISH_ROW_TITLE_LABEL}
            className={styles.input}
            onChange={(event) => setTitleDraft(event.target.value)}
            placeholder={DISH_ROW_TITLE_PLACEHOLDER}
            value={titleDraft}
          />
        </div>
        {draft.map((item) => (
          <div className={styles.row} key={item.id}>
            <Input
              aria-label={DISH_LABEL_PLACEHOLDER}
              className={styles.input}
              onChange={(event) => handleLabelChange(item.id, event.target.value)}
              placeholder={DISH_LABEL_PLACEHOLDER}
              value={item.label}
            />
            <AutoComplete
              aria-label={DISH_MONSTER_PLACEHOLDER}
              className={styles.input}
              filterOption={(inputValue, option) =>
                String(option?.value ?? "").toLowerCase().includes(inputValue.toLowerCase())
              }
              onChange={(value) => handleMonsterChange(item.id, value)}
              onSearch={(value) => handleMonsterChange(item.id, value)}
              options={monsterNameOptions.map((name) => ({ label: name, value: name }))}
              placeholder={DISH_MONSTER_PLACEHOLDER}
              value={item.monsterName}
            />
            <Button
              aria-label="删除"
              icon={<DeleteOutlined />}
              onClick={() => handleRemove(item.id)}
              type="text"
            />
          </div>
        ))}
        <div className={styles.actions}>
          <Button icon={<PlusOutlined />} onClick={handleAdd} type="dashed">
            {DISH_ADD_BUTTON_TEXT}
          </Button>
          <Button
            loading={saving}
            onClick={() => {
              handleSave().catch((): void => {
                // 保存异常已在 handleSave 内统一提示
              });
            }}
            type="primary"
          >
            {DISH_SAVE_BUTTON_TEXT}
          </Button>
        </div>
        <Typography.Text type="secondary">{DISH_EDITOR_EXTRA}</Typography.Text>
      </div>
    );
  };

// #endregion

export default DishItemsEditor;
