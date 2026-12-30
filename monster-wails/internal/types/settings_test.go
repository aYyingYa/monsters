package types

import (
	"encoding/json"
	"testing"
)

// #region 设置反序列化兼容测试

func TestSettingsUnmarshalAutoCheckUpdate(t *testing.T) {
	var legacy Settings
	if err := json.Unmarshal([]byte(`{"floatingMode":true}`), &legacy); err != nil {
		t.Fatalf("解析旧版设置失败: %v", err)
	}
	if !legacy.AutoCheckUpdate {
		t.Error("旧版配置缺少 autoCheckUpdate 字段时应默认开启自动检查")
	}

	var explicitOff Settings
	if err := json.Unmarshal([]byte(`{"autoCheckUpdate":false}`), &explicitOff); err != nil {
		t.Fatalf("解析设置失败: %v", err)
	}
	if explicitOff.AutoCheckUpdate {
		t.Error("显式保存 autoCheckUpdate=false 时不应被默认值覆盖")
	}
	if legacy.FloatingCaptureMirror {
		t.Error("旧版配置缺少 floatingCaptureMirror 字段时应默认关闭采集镜像窗")
	}
}

// #endregion
