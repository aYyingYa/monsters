package notify

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"git.sr.ht/~jackmordaunt/go-toast/v2"
	"git.sr.ht/~jackmordaunt/go-toast/v2/tmpl"
)

// #region CDATA 转义测试

func TestEscapeCDATA(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "普通中文", input: "开始计时", want: "开始计时"},
		{name: "包含闭合标签", input: "a]]>b", want: "a]]]]><![CDATA[>b"},
		{name: "连续闭合标签", input: "]]>]]>", want: "]]]]><![CDATA[>]]]]><![CDATA[>"},
		{name: "空字符串", input: "", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := escapeCDATA(tc.input); got != tc.want {
				t.Errorf("escapeCDATA(%q) = %q，期望 %q", tc.input, got, tc.want)
			}
		})
	}
}

// #endregion

// #region 快捷方式修复判定与图标 URI 测试

func TestNeedsShortcutRepair(t *testing.T) {
	const exe = `C:\Users\test\monster.exe`
	cases := []struct {
		name          string
		existingExe   string
		existingAppID string
		want          bool
	}{
		{name: "完全一致无需修复", existingExe: exe, existingAppID: AppID, want: false},
		{name: "大小写与斜杠差异无需修复", existingExe: `c:/users/TEST/monster.exe`, existingAppID: AppID, want: false},
		{name: "缺少 AUMID 需要修复", existingExe: exe, existingAppID: "", want: true},
		{name: "旧版中文 AUMID 需要修复", existingExe: exe, existingAppID: AppDisplayName, want: true},
		{name: "目标路径变化需要修复", existingExe: `D:\old\monster.exe`, existingAppID: AppID, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := needsShortcutRepair(tc.existingExe, tc.existingAppID, exe, AppID); got != tc.want {
				t.Errorf("needsShortcutRepair(%q, %q) = %v，期望 %v", tc.existingExe, tc.existingAppID, got, tc.want)
			}
		})
	}
}

func TestShortcutPath(t *testing.T) {
	got := shortcutPath(`C:\Users\test\AppData\Roaming`)
	want := filepath.Join(`C:\Users\test\AppData\Roaming`, startMenuProgramsRelative, shortcutFileName)
	if got != want {
		t.Errorf("shortcutPath = %s，期望 %s", got, want)
	}
}

func TestBuildIconFileURL(t *testing.T) {
	got := buildIconFileURL(filepath.Join("C:", "Users", "test", "appicon.png"))
	want := "file:///C:/Users/test/appicon.png"
	if got != want {
		t.Errorf("buildIconFileURL = %s，期望 %s", got, want)
	}
}

// #endregion

// #region Toast XML 渲染测试

func TestToastXMLRender(t *testing.T) {
	notification := toast.Notification{
		ActivationType: toast.Foreground,
		Duration:       toast.Short,
		Audio:          toast.Default,
		Title:          escapeCDATA("Monster 怪物计数器"),
		Body:           escapeCDATA("开始计时 ]]>[测试]"),
		Icon:           "file:///C:/Users/test/appicon.png",
	}
	var buf bytes.Buffer
	if err := tmpl.XMLTemplate.Execute(&buf, notification); err != nil {
		t.Fatalf("渲染 XML 失败: %v", err)
	}
	xmlText := buf.String()
	for _, expected := range []string{
		`activationType="foreground"`,
		`<![CDATA[Monster 怪物计数器]]>`,
		`<![CDATA[开始计时 ]]]]><![CDATA[>[测试]]]>`,
		`src="file:///C:/Users/test/appicon.png"`,
	} {
		if !strings.Contains(xmlText, expected) {
			t.Errorf("XML 缺少片段 %q:\n%s", expected, xmlText)
		}
	}
}

// #endregion
