package updater

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// #region 解压与路径安全测试

func writeTestZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	zipPath := filepath.Join(t.TempDir(), "test.zip")
	file, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("创建测试 zip 失败: %v", err)
	}
	writer := zip.NewWriter(file)
	for name, content := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("创建条目失败: %v", err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatalf("写入条目失败: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭 zip 失败: %v", err)
	}
	_ = file.Close()
	return zipPath
}

func TestUnzipToDir(t *testing.T) {
	zipPath := writeTestZip(t, map[string]string{
		"monster-wails.app/Contents/MacOS/monster": "binary-content",
	})
	dest := filepath.Join(t.TempDir(), "out")
	if err := unzipToDir(zipPath, dest); err != nil {
		t.Fatalf("解压失败: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dest, "monster-wails.app", "Contents", "MacOS", "monster"))
	if err != nil || string(data) != "binary-content" {
		t.Errorf("解压文件内容不符: %v", err)
	}
}

func TestStagePackageCleansUpZip(t *testing.T) {
	downloadDir := filepath.Join(t.TempDir(), "download")
	if err := os.MkdirAll(downloadDir, 0o755); err != nil {
		t.Fatalf("创建下载目录失败: %v", err)
	}
	zipPath := writeTestZip(t, map[string]string{"monster.exe": "bin"})
	movedZip := filepath.Join(downloadDir, "pkg.zip")
	data, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatalf("读取测试 zip 失败: %v", err)
	}
	if err := os.WriteFile(movedZip, data, 0o600); err != nil {
		t.Fatalf("写入下载 zip 失败: %v", err)
	}

	stagingDir, err := StagePackage(movedZip)
	if err != nil {
		t.Fatalf("StagePackage 失败: %v", err)
	}
	defer func() { _ = os.RemoveAll(stagingDir) }()
	if _, err := os.Stat(movedZip); !os.IsNotExist(err) {
		t.Error("解压成功后应删除已下载的 zip 安装包")
	}
	if _, err := os.Stat(downloadDir); !os.IsNotExist(err) {
		t.Error("解压成功后应清理空的下载目录")
	}
	if _, err := os.Stat(filepath.Join(stagingDir, "payload", "monster.exe")); err != nil {
		t.Errorf("暂存目录中应保留解压后的文件: %v", err)
	}
}

func TestUnzipToDirRejectsZipSlip(t *testing.T) {
	zipPath := writeTestZip(t, map[string]string{
		"../evil.txt": "malicious",
	})
	base := t.TempDir()
	dest := filepath.Join(base, "safe")
	if err := unzipToDir(zipPath, dest); err == nil {
		t.Fatal("包含 ../ 的压缩包应被拒绝")
	}
	if _, err := os.Stat(filepath.Join(base, "evil.txt")); !os.IsNotExist(err) {
		t.Error("ZipSlip 防护失效，文件被写出目标目录")
	}
}

// #endregion
