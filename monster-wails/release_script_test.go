package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// #region Gitee 一键发版脚本集成测试（本地模拟 API，不访问真实 Gitee）

func TestReleaseScript(t *testing.T) {
	const fakeToken = "test-secret-token-should-not-leak"
	var wailsConfig struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	wailsData, err := os.ReadFile("wails.json")
	if err != nil {
		t.Fatalf("读取 wails.json 失败: %v", err)
	}
	if err := json.Unmarshal(wailsData, &wailsConfig); err != nil {
		t.Fatalf("解析 wails.json 失败: %v", err)
	}
	expectedTag := "v" + wailsConfig.Info.ProductVersion
	var (
		mu            sync.Mutex
		repoCreated   bool
		repoPrivate   bool
		createPrivate any
		releaseTag    string
		releaseBody   string
		uploadedFiles []string
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		path := r.URL.Path
		mu.Lock()
		defer mu.Unlock()

		switch {
		case r.Method == http.MethodGet && path == "/api/v5/user":
			_, _ = fmt.Fprint(w, `{"login":"testuser"}`)
		case r.Method == http.MethodGet && path == "/api/v5/repos/testuser/monsters":
			if !repoCreated {
				w.WriteHeader(http.StatusNotFound)
				_, _ = fmt.Fprint(w, `{"message":"404 Not Found"}`)
				return
			}
			_, _ = fmt.Fprintf(w, `{"private":%v,"default_branch":"master"}`, repoPrivate)
		case r.Method == http.MethodPost && path == "/api/v5/user/repos":
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			createPrivate = payload["private"]
			repoCreated = true
			// 模拟 Gitee 建库后实际为私有，需脚本 PATCH 转为公开
			repoPrivate = true
			_, _ = fmt.Fprint(w, `{"private":true,"default_branch":"master"}`)
		case r.Method == http.MethodPatch && path == "/api/v5/repos/testuser/monsters":
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			if payload["private"] == false {
				repoPrivate = false
			}
			_, _ = fmt.Fprintf(w, `{"private":%v}`, repoPrivate)
		case r.Method == http.MethodGet && path == "/api/v5/repos/testuser/monsters/releases/tags/"+expectedTag:
			// 模拟 Gitee 真实行为：Tag 无 Release 时返回 HTTP 200 + null 而非 404
			_, _ = fmt.Fprint(w, `null`)
		case r.Method == http.MethodPost && path == "/api/v5/repos/testuser/monsters/releases":
			_ = r.ParseForm()
			releaseTag = r.FormValue("tag_name")
			releaseBody = r.FormValue("body")
			_, _ = fmt.Fprint(w, `{"id":100}`)
		case r.Method == http.MethodGet && path == "/api/v5/repos/testuser/monsters/releases/100/attach_files":
			_, _ = fmt.Fprint(w, `null`)
		case r.Method == http.MethodPost && path == "/api/v5/repos/testuser/monsters/releases/100/attach_files":
			if err := r.ParseMultipartForm(32 << 20); err != nil {
				t.Errorf("解析上传表单失败: %v", err)
			}
			if got := r.FormValue("access_token"); got != fakeToken {
				t.Errorf("上传附件未携带正确令牌")
			}
			file, header, err := r.FormFile("file")
			if err != nil {
				t.Errorf("读取上传文件失败: %v", err)
				return
			}
			_, _ = io.Copy(io.Discard, file)
			_ = file.Close()
			uploadedFiles = append(uploadedFiles, header.Filename)
			_, _ = fmt.Fprint(w, `{"id":1}`)
		default:
			t.Errorf("未预期的请求: %s %s", r.Method, path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	tempRoot := t.TempDir()
	scriptDir := filepath.Join(tempRoot, "monster-wails")
	binDir := filepath.Join(scriptDir, "build", "bin")
	if err := os.MkdirAll(filepath.Join(scriptDir, "internal", "updater"), 0o755); err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("创建产物目录失败: %v", err)
	}

	copyFile(t, "release.sh", filepath.Join(scriptDir, "release.sh"))
	copyFile(t, "wails.json", filepath.Join(scriptDir, "wails.json"))
	copyFile(t, filepath.Join("internal", "updater", "gitee.go"), filepath.Join(scriptDir, "internal", "updater", "gitee.go"))
	copyFile(t, filepath.Join("..", "CHANGELOG.md"), filepath.Join(tempRoot, "CHANGELOG.md"))
	for _, name := range []string{"monster-wails-windows-amd64.zip", "monster-wails-macos-arm64.zip", "checksums.txt"} {
		copyFile(t, filepath.Join("build", "bin", name), filepath.Join(binDir, name))
	}
	if err := os.WriteFile(filepath.Join(scriptDir, "build.sh"), []byte("#!/usr/bin/env bash\necho MOCK_REBUILD_EXECUTED\n"), 0o755); err != nil {
		t.Fatalf("写入模拟 build.sh 失败: %v", err)
	}

	cmd := exec.Command("bash", filepath.Join(scriptDir, "release.sh"))
	cmd.Env = append(os.Environ(),
		"GITEE_TOKEN="+fakeToken,
		"GITEE_API_BASE="+server.URL+"/api/v5",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("release.sh 执行失败: %v\n%s", err, output)
	}
	if strings.Contains(string(output), fakeToken) {
		t.Fatal("脚本输出中泄露了私人令牌")
	}
	if !strings.Contains(string(output), "MOCK_REBUILD_EXECUTED") {
		t.Error("DefaultOwner 变更后应自动重新执行 build.sh")
	}

	mu.Lock()
	defer mu.Unlock()
	if !repoCreated || createPrivate != false || repoPrivate {
		t.Errorf("应以 JSON private=false 建库并自动转为公开，created=%v createPrivate=%v repoPrivate=%v", repoCreated, createPrivate, repoPrivate)
	}
	if releaseTag != expectedTag || strings.TrimSpace(releaseBody) == "" {
		t.Errorf("Release 标签或更新日志不符: tag=%q body=%q", releaseTag, releaseBody)
	}
	if len(uploadedFiles) != 3 {
		t.Errorf("应上传 3 个附件，实际 %v", uploadedFiles)
	}
	synced, err := os.ReadFile(filepath.Join(scriptDir, "internal", "updater", "gitee.go"))
	if err != nil || !strings.Contains(string(synced), `DefaultOwner = "testuser"`) {
		t.Errorf("应自动同步 Gitee DefaultOwner 为 testuser: %v", err)
	}
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("读取文件 %s 失败: %v", src, err)
	}
	if err := os.WriteFile(dst, data, 0o755); err != nil {
		t.Fatalf("写入文件 %s 失败: %v", dst, err)
	}
}

// #endregion
