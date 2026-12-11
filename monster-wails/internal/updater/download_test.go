package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// #region 下载与 SHA256 校验测试

func TestDownloadAndVerify(t *testing.T) {
	payload := []byte("fake-zip-payload-for-update")
	sum := sha256.Sum256(payload)
	validSHA := hex.EncodeToString(sum[:])

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pkg.zip":
			w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
			_, _ = w.Write(payload)
		case "/bad.zip":
			_, _ = w.Write([]byte("tampered-payload"))
		case "/checksums.txt":
			_, _ = fmt.Fprintf(w, "%s  monster-wails-macos-arm64.zip\n", validSHA)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	info := UpdateInfo{
		AssetName:    "monster-wails-macos-arm64.zip",
		DownloadURL:  server.URL + "/pkg.zip",
		ChecksumsURL: server.URL + "/checksums.txt",
	}
	maxPercent := 0
	path, err := DownloadAndVerify(context.Background(), server.Client(), info, t.TempDir(), func(p int) {
		if p > maxPercent {
			maxPercent = p
		}
	})
	if err != nil {
		t.Fatalf("DownloadAndVerify 失败: %v", err)
	}
	if maxPercent != 100 {
		t.Errorf("下载完成进度应为 100，得到 %d", maxPercent)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(payload) {
		t.Errorf("落盘内容不一致: %v", err)
	}

	info.DownloadURL = server.URL + "/bad.zip"
	if _, err := DownloadAndVerify(context.Background(), server.Client(), info, t.TempDir(), nil); err == nil {
		t.Error("SHA256 不匹配时应拒绝更新包")
	}

	info.ChecksumsURL = ""
	if _, err := DownloadAndVerify(context.Background(), server.Client(), info, t.TempDir(), nil); err == nil {
		t.Error("缺少 checksums.txt 时应拒绝自动更新")
	}
}

func TestFetchExpectedSHA256MissingAsset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, "%064d  other.zip\n", 0)
	}))
	defer server.Close()

	if _, err := FetchExpectedSHA256(context.Background(), server.Client(), server.URL, "missing.zip"); err == nil {
		t.Error("校验文件缺少目标资产记录时应返回错误")
	}
}

func TestPartFileCleanedOnMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/checksums.txt" {
			_, _ = fmt.Fprintf(w, "%064d  pkg.zip\n", 0)
			return
		}
		_, _ = w.Write([]byte("data"))
	}))
	defer server.Close()

	dir := t.TempDir()
	_, err := DownloadAndVerify(context.Background(), server.Client(), UpdateInfo{
		AssetName: "pkg.zip", DownloadURL: server.URL + "/pkg.zip", ChecksumsURL: server.URL + "/checksums.txt",
	}, dir, nil)
	if err == nil {
		t.Fatal("摘要不匹配应报错")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "pkg.zip.part")); !os.IsNotExist(statErr) {
		t.Error("校验失败后应清理 .part 临时文件")
	}
}

// #endregion
