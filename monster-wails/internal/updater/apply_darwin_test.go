//go:build darwin

package updater

import "testing"

// #region macOS .app 路径解析测试

func TestFindAppBundle(t *testing.T) {
	cases := []struct {
		exe  string
		want string
	}{
		{exe: "/Applications/monster-wails.app/Contents/MacOS/monster", want: "/Applications/monster-wails.app"},
		{exe: "/Users/ying/Desktop/monster-wails.app/Contents/MacOS/monster", want: "/Users/ying/Desktop/monster-wails.app"},
		{exe: "/var/folders/xx/go-build123/monster", want: ""},
		{exe: "/usr/local/bin/monster", want: ""},
	}
	for _, tc := range cases {
		if got := findAppBundle(tc.exe); got != tc.want {
			t.Errorf("findAppBundle(%q) = %q，期望 %q", tc.exe, got, tc.want)
		}
	}
}

// #endregion
