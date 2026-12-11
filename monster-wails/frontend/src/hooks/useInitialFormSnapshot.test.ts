import { Form, type FormInstance } from "antd";
import { render, waitFor } from "@testing-library/react";
import { type FC, createElement } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { FormValues } from "../types/App";
import useInitialFormSnapshot from "./useInitialFormSnapshot";
import { cascadeOnTypeChange, getFormSnapshot } from "../services/wailsBridge";

// #region 桥接替身与测试组件

vi.mock("../services/wailsBridge", () => ({
  cascadeOnTypeChange: vi.fn(),
  getFormSnapshot: vi.fn(),
}));

let mountedForm: FormInstance<FormValues> | null = null;

const
  CALL_COUNT_ONCE = 1,
  SNAPSHOT: FormValues = {
    count: "26",
    isInCurrentWorld: true,
    name: "浊水",
    type: "精英怪",
  },
  /** 测试宿主组件属性 */
  SnapshotHost: FC<{ onReady: (form: FormInstance<FormValues>) => void }> = (props) => {
    const [form] = Form.useForm<FormValues>();
    useInitialFormSnapshot(form, false);
    props.onReady(form);
    return createElement("div");
  },
  /**
   * 获取已挂载的表单实例
   * @returns 表单实例
   */
  getMountedForm = (): FormInstance<FormValues> => {
    if (!mountedForm) {
      throw new Error("表单尚未挂载");
    }
    return mountedForm;
  };

beforeEach(() => {
  vi.clearAllMocks();
  mountedForm = null;
});

// #endregion

describe("useInitialFormSnapshot", () => {
  it("存在有效快照时直接恢复上次表单值，不调用级联覆盖", async () => {
    vi.mocked(getFormSnapshot).mockResolvedValue(SNAPSHOT);
    render(createElement(SnapshotHost, {
      onReady: (form) => {
        mountedForm = form;
      },
    }));
    await waitFor(() => {
      expect(getMountedForm().getFieldValue("name")).toBe("浊水");
    });
    expect(getMountedForm().getFieldValue("count")).toBe("26");
    expect(getMountedForm().getFieldValue("type")).toBe("精英怪");
    expect(cascadeOnTypeChange).not.toHaveBeenCalled();
  });

  it("无快照（首次使用）时按级联默认值回填名称与数量", async () => {
    vi.mocked(getFormSnapshot).mockResolvedValue(null);
    vi.mocked(cascadeOnTypeChange).mockResolvedValue({
      count: "30",
      name: "月铁",
      toastText: "",
      type: "精英怪",
    });
    render(createElement(SnapshotHost, {
      onReady: (form) => {
        mountedForm = form;
      },
    }));
    await waitFor(() => {
      expect(getMountedForm().getFieldValue("name")).toBe("月铁");
    });
    expect(cascadeOnTypeChange).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    expect(getMountedForm().getFieldValue("count")).toBe("30");
  });
});
