import { Col, Grid, Row } from "antd";
import CountCard from "../CountCard";
import type { MonsterCountSummaryProps } from "./type";
import React from "react";
import { DEFAULT_MONSTER_TYPE, ELITE_MONSTER_TYPE } from "../../configs";

// #region 布局常量与组件
const { useBreakpoint } = Grid,
  SPAN_FULL = 24,
  SPAN_EIGHTH = 8,
  GUTTER_MAIN = 16,
  /**
   * 怪物数量统计摘要（纯渲染，展示数据全部来自 Go 侧；卡片右键可配置可点菜）
   * @param props 组件属性
   * @returns 统计摘要控件
   */
  MonsterCountSummary: React.FC<MonsterCountSummaryProps> = (props) => {
    // #region 解构属性与断点判断
    const
      { summary, dishItems, dishRowTitle, nameMonsterMap, onSaveDishConfig } = props,
      screens = useBreakpoint(),
      isMobile = !screens.md;
    // #endregion

    // #region 数据未就绪时不渲染
    if (!summary) {
      return null;
    }
    // #endregion

    // #region 移动端布局：上下两行
    if (isMobile) {
      return (
        <Row data-testid="count-summary-row">
          <Col span={SPAN_FULL}>
            <CountCard
              data={summary.elite}
              dishItems={dishItems}
              dishRowTitle={dishRowTitle}
              monsterType={ELITE_MONSTER_TYPE}
              nameMonsterMap={nameMonsterMap}
              onSaveDishConfig={onSaveDishConfig}
            />
          </Col>
          <Col span={SPAN_FULL}>
            <CountCard
              data={summary.default}
              dishItems={dishItems}
              dishRowTitle={dishRowTitle}
              monsterType={DEFAULT_MONSTER_TYPE}
              nameMonsterMap={nameMonsterMap}
              onSaveDishConfig={onSaveDishConfig}
            />
          </Col>
        </Row>
      );
    }
    // #endregion

    // #region PC 端布局：左右两列
    return (
      <Row data-testid="count-summary-row" gutter={GUTTER_MAIN}>
        <Col span={SPAN_EIGHTH}>
          <CountCard
            data={summary.elite}
            dishItems={dishItems}
            dishRowTitle={dishRowTitle}
            monsterType={ELITE_MONSTER_TYPE}
            nameMonsterMap={nameMonsterMap}
            onSaveDishConfig={onSaveDishConfig}
          />
        </Col>
        <Col span={SPAN_EIGHTH}>
          <CountCard
            data={summary.default}
            dishItems={dishItems}
            dishRowTitle={dishRowTitle}
            monsterType={DEFAULT_MONSTER_TYPE}
            nameMonsterMap={nameMonsterMap}
            onSaveDishConfig={onSaveDishConfig}
          />
        </Col>
      </Row>
    );
    // #endregion
  };
// #endregion

export default MonsterCountSummary;
