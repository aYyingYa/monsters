import { Card, Radio } from "antd";
import React, { useEffect, useState } from "react";
import type { DishItem, HistoryState } from "../../types/App";
import { ELITE_MONSTER_TYPE, MONSTER_TYPE_OPTIONS, type MonsterType, SETTINGS_SECTION_DISH } from "../../configs";
import DishItemsEditor from "../../components/DishItemsEditor";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";
import { loadHistory, saveDishConfig } from "../../services/wailsBridge";

// #region 纯函数工具

const
  /**
   * 过滤指定类型的可点菜列表
   * @param history 历史状态
   * @param activeType 当前选中类型
   * @returns 该类型可点菜列表
   */
  filterTypedDishes = (history: HistoryState | null, activeType: MonsterType): DishItem[] =>
    (history?.dishItems ?? []).filter((item) => item.type === activeType),
  /**
   * 收集指定类型的历史怪物名称候选
   * @param history 历史状态
   * @param activeType 当前选中类型
   * @returns 怪物名称列表
   */
  collectTypedMonsterNames = (history: HistoryState | null, activeType: MonsterType): string[] =>
    Object.entries(history?.nameMonsterMap ?? {})
      .filter(([, record]) => record.type === activeType)
      .map(([name]) => name),

// #endregion

// #region 设置页-可点菜配置卡片

  /**
   * 可点菜配置卡片：按怪物类型切换并配置可点菜（展示名与对应怪物名）
   * @returns 可点菜配置卡片
   */
  DishSettingsCard: React.FC = () => {
  const
    message = useSafeMessage(),
    [activeType, setActiveType] = useState<MonsterType>(ELITE_MONSTER_TYPE),
    [history, setHistory] = useState<HistoryState | null>(null),
    /** 保存可点菜行字样与指定类型的可点菜（保留另一类型的配置） */
    handleSave = async (rowTitle: string, items: DishItem[]): Promise<void> => {
      if (history === null) {
        return;
      }
      const
        otherItems = (history.dishItems ?? []).filter((item) => item.type !== activeType),
        next = await saveDishConfig(rowTitle, [...otherItems, ...items]);
      setHistory(next);
    };

  useEffect(() => {
    let cancelled = false;
    loadHistory()
      .then((state) => {
        if (!cancelled) {
          setHistory(state);
        }
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          message.warning(toErrorMessage(error));
        }
      });
    return (): void => {
      cancelled = true;
    };
  }, [message]);

  return (
    <Card
      size="small"
      title={SETTINGS_SECTION_DISH}
    >
      <Radio.Group
        onChange={(event) => setActiveType(event.target.value as MonsterType)}
        options={MONSTER_TYPE_OPTIONS}
        optionType="button"
        size="small"
        style={{ marginBottom: 12 }}
        value={activeType}
      />
      {history !== null && (
        <DishItemsEditor
          items={filterTypedDishes(history, activeType)}
          key={activeType}
          monsterNameOptions={collectTypedMonsterNames(history, activeType)}
          monsterType={activeType}
          onSave={handleSave}
          rowTitle={history.dishRowTitle}
        />
      )}
    </Card>
  );
};

// #endregion

export default DishSettingsCard;
