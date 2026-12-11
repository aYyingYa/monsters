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
  CASCADE_RESULT = {
    count: "30",
    name: "月铁",
    toastText: "",
    type: "精英怪" as const,
  },
  /**
   * 创建可手动控制 resolve 时机的 Promise
   * @returns Promise 与 resolve 函数
   */
  createDeferred = <T,>(): {
    promise: Promise<T>;
    resolve: (value: T) => void;
  } => {
    let resolveFn: (value: T) => void = () => {
      // Promise 构造器同步覆盖该占位实现
    };
    const promise = new Promise<T>((resolve) => {
      resolveFn = resolve;
    });
    return {
      promise,
      resolve: (value: T): void => {
        resolveFn(value);
      },
    };
  },
  /** 测试宿主组件属性 */
  SnapshotHost: FC<{
    historyLoading?: boolean;
    onReady: (form: FormInstance<FormValues>) => void;
  }> = (props) => {
    const
      [form] = Form.useForm<FormValues>(),
      formReady = useInitialFormSnapshot(form, props.historyLoading ?? false);
    props.onReady(form);
    return createElement(
      Form<FormValues>,
      { form },
      createElement("output", { "data-testid": "form-ready" }, String(formReady))
    );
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
  },
  /**
   * 捕获表单实例回调
   * @param form 表单实例
   */
  captureForm = (form: FormInstance<FormValues>): void => {
    mountedForm = form;
  },
  /**
   * 渲染测试宿主
   * @param historyLoading 历史记录是否加载中
   * @returns 渲染结果
   */
  renderHost = (historyLoading = false): ReturnType<typeof render> =>
    render(createElement(SnapshotHost, {
      historyLoading,
      onReady: captureForm,
    })),
  /**
   * 以挂起的快照 Promise 渲染测试宿主
   * @param deferred 快照 Promise 控制器
   * @returns 渲染结果
   */
  renderHostWithPendingSnapshot = (deferred: {
    promise: Promise<FormValues>;
  }): ReturnType<typeof render> => {
    vi.mocked(getFormSnapshot).mockReturnValue(deferred.promise);
    return renderHost(true);
  };

beforeEach(() => {
  vi.resetAllMocks();
  mountedForm = null;
});

// #endregion

describe("useInitialFormSnapshot", () => {
  it("存在有效快照时直接恢复上次表单值，不调用级联覆盖，并标记 formReady", async () => {
    vi.mocked(getFormSnapshot).mockResolvedValue(SNAPSHOT);
    const view = renderHost();
    await waitFor(() => {
      expect(getMountedForm().getFieldValue("name")).toBe("浊水");
    });
    expect(getMountedForm().getFieldValue("count")).toBe("26");
    expect(getMountedForm().getFieldValue("type")).toBe("精英怪");
    expect(cascadeOnTypeChange).not.toHaveBeenCalled();
    await waitFor(() => {
      expect(view.getByTestId("form-ready").textContent).toBe("true");
    });
  });

  it("无快照（首次使用）时按级联默认值回填名称与数量，并标记 formReady", async () => {
    vi.mocked(getFormSnapshot).mockResolvedValue(null);
    vi.mocked(cascadeOnTypeChange).mockResolvedValue(CASCADE_RESULT);
    const view = renderHost();
    await waitFor(() => {
      expect(getMountedForm().getFieldValue("name")).toBe("月铁");
    });
    expect(cascadeOnTypeChange).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    expect(getMountedForm().getFieldValue("count")).toBe("30");
    await waitFor(() => {
      expect(view.getByTestId("form-ready").textContent).toBe("true");
    });
  });

  it("历史加载中或快照读取未完成时保持 formReady=false，避免提前推送空快照", async () => {
    const
      deferred = createDeferred<FormValues>(),
      view = renderHostWithPendingSnapshot(deferred);
    expect(view.getByTestId("form-ready").textContent).toBe("false");
    expect(getFormSnapshot).not.toHaveBeenCalled();

    view.rerender(createElement(SnapshotHost, {
      historyLoading: false,
      onReady: captureForm,
    }));
    await waitFor(() => {
      expect(getFormSnapshot).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    });
    expect(view.getByTestId("form-ready").textContent).toBe("false");

    deferred.resolve(SNAPSHOT);
    await waitFor(() => {
      expect(view.getByTestId("form-ready").textContent).toBe("true");
    });
    expect(getMountedForm().getFieldValue("name")).toBe("浊水");
  });
});
