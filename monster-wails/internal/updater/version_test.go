package updater

import "testing"

// #region 语义化版本测试

func TestParseVersion(t *testing.T) {
	cases := []struct {
		raw    string
		major  int
		minor  int
		patch  int
		pre    string
		hasErr bool
	}{
		{raw: "v1.2.6", major: 1, minor: 2, patch: 6},
		{raw: "1.3.0", major: 1, minor: 3, patch: 0},
		{raw: " V2.0 ", major: 2, minor: 0, patch: 0},
		{raw: "1.2.6-beta.1", major: 1, minor: 2, patch: 6, pre: "beta.1"},
		{raw: "1.2.6+build5", major: 1, minor: 2, patch: 6},
		{raw: "", hasErr: true},
		{raw: "v1.-2.0", hasErr: true},
		{raw: "abc", hasErr: true},
	}
	for _, tc := range cases {
		got, err := ParseVersion(tc.raw)
		if tc.hasErr {
			if err == nil {
				t.Errorf("ParseVersion(%q) 应返回错误", tc.raw)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseVersion(%q) 意外报错: %v", tc.raw, err)
			continue
		}
		if got.Major != tc.major || got.Minor != tc.minor || got.Patch != tc.patch || got.PreRelease != tc.pre {
			t.Errorf("ParseVersion(%q) = %+v，期望 (%d,%d,%d,%q)", tc.raw, got, tc.major, tc.minor, tc.patch, tc.pre)
		}
	}
}

func TestIsNewer(t *testing.T) {
	cases := []struct {
		latest  string
		current string
		want    bool
	}{
		{latest: "v1.2.7", current: "1.2.6", want: true},
		{latest: "v1.3.0", current: "1.2.9", want: true},
		{latest: "v2.0.0", current: "1.9.9", want: true},
		{latest: "v1.2.6", current: "1.2.6", want: false},
		{latest: "v1.2.5", current: "1.2.6", want: false},
		{latest: "v1.2.6", current: "1.2.6-beta.1", want: true},
		{latest: "v1.2.6-beta.2", current: "1.2.6-beta.1", want: true},
		{latest: "invalid", current: "1.2.6", want: false},
	}
	for _, tc := range cases {
		if got := IsNewer(tc.latest, tc.current); got != tc.want {
			t.Errorf("IsNewer(%q, %q) = %v，期望 %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

// #endregion
