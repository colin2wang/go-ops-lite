package utils

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func createTestZip(t *testing.T, dir string, files map[string]string) string {
	t.Helper()
	zipPath := filepath.Join(dir, "test.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	w := zip.NewWriter(f)
	for name, content := range files {
		fw, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		fw.Write([]byte(content))
	}
	w.Close()
	return zipPath
}

func createTestTarGz(t *testing.T, dir string, files map[string]string) string {
	t.Helper()
	tarPath := filepath.Join(dir, "test.tar.gz")
	f, err := os.Create(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)

	for name, content := range files {
		tw.WriteHeader(&tar.Header{
			Name: name,
			Mode: 0644,
			Size: int64(len(content)),
		})
		tw.Write([]byte(content))
	}

	tw.Close()
	gz.Close()
	return tarPath
}

func TestExtractZipValid(t *testing.T) {
	tmpDir := t.TempDir()
	zipPath := createTestZip(t, tmpDir, map[string]string{
		"file1.txt":        "hello",
		"subdir/file2.txt": "world",
	})

	destDir := filepath.Join(tmpDir, "dest")
	err := ExtractZip(zipPath, destDir)
	if err != nil {
		t.Fatalf("ExtractZip failed: %v", err)
	}

	content1, _ := os.ReadFile(filepath.Join(destDir, "file1.txt"))
	if string(content1) != "hello" {
		t.Errorf("expected 'hello', got '%s'", content1)
	}

	content2, _ := os.ReadFile(filepath.Join(destDir, "subdir", "file2.txt"))
	if string(content2) != "world" {
		t.Errorf("expected 'world', got '%s'", content2)
	}
}

func TestExtractTarGzValid(t *testing.T) {
	tmpDir := t.TempDir()
	tarPath := createTestTarGz(t, tmpDir, map[string]string{
		"file1.txt":        "hello",
		"subdir/file2.txt": "world",
	})

	destDir := filepath.Join(tmpDir, "dest")
	err := ExtractTarGz(tarPath, destDir)
	if err != nil {
		t.Fatalf("ExtractTarGz failed: %v", err)
	}

	content1, _ := os.ReadFile(filepath.Join(destDir, "file1.txt"))
	if string(content1) != "hello" {
		t.Errorf("expected 'hello', got '%s'", content1)
	}

	content2, _ := os.ReadFile(filepath.Join(destDir, "subdir", "file2.txt"))
	if string(content2) != "world" {
		t.Errorf("expected 'world', got '%s'", content2)
	}
}

func TestExtractArchiveZip(t *testing.T) {
	tmpDir := t.TempDir()
	zipPath := createTestZip(t, tmpDir, map[string]string{
		"test.txt": "content",
	})

	destDir := filepath.Join(tmpDir, "dest")
	err := ExtractArchive(zipPath, destDir)
	if err != nil {
		t.Fatalf("ExtractArchive for zip failed: %v", err)
	}

	if !FileExists(filepath.Join(destDir, "test.txt")) {
		t.Error("expected extracted file to exist")
	}
}

func TestExtractArchiveTarGz(t *testing.T) {
	tmpDir := t.TempDir()
	tarPath := createTestTarGz(t, tmpDir, map[string]string{
		"test.txt": "content",
	})

	destDir := filepath.Join(tmpDir, "dest")
	err := ExtractArchive(tarPath, destDir)
	if err != nil {
		t.Fatalf("ExtractArchive for tar.gz failed: %v", err)
	}

	if !FileExists(filepath.Join(destDir, "test.txt")) {
		t.Error("expected extracted file to exist")
	}
}

func TestExtractArchiveUnsupported(t *testing.T) {
	tmpDir := t.TempDir()
	unsupported := filepath.Join(tmpDir, "test.rar")
	os.WriteFile(unsupported, []byte("fake"), 0644)

	destDir := filepath.Join(tmpDir, "dest")
	err := ExtractArchive(unsupported, destDir)
	if err == nil {
		t.Error("expected error for unsupported format, got nil")
	}
}

func TestExtractZipPathTraversalBlocked(t *testing.T) {
	tmpDir := t.TempDir()
	zipPath := filepath.Join(tmpDir, "evil.zip")

	f, _ := os.Create(zipPath)
	w := zip.NewWriter(f)
	fw, _ := w.Create("../../../etc/passwd")
	fw.Write([]byte("evil"))
	w.Close()
	f.Close()

	destDir := filepath.Join(tmpDir, "dest")
	err := ExtractZip(zipPath, destDir)
	if err == nil {
		t.Error("expected path traversal to be blocked in zip")
	}
}

func TestExtractTarGzPathTraversalBlocked(t *testing.T) {
	tmpDir := t.TempDir()
	tarPath := filepath.Join(tmpDir, "evil.tar.gz")

	f, _ := os.Create(tarPath)
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{
		Name: "../../../etc/passwd",
		Mode: 0644,
		Size: 4,
	})
	tw.Write([]byte("evil"))
	tw.Close()
	gz.Close()
	f.Close()

	destDir := filepath.Join(tmpDir, "dest")
	err := ExtractTarGz(tarPath, destDir)
	if err == nil {
		t.Error("expected path traversal to be blocked in tar.gz")
	}
}

func TestExtractZipEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	zipPath := createTestZip(t, tmpDir, map[string]string{})

	destDir := filepath.Join(tmpDir, "dest")
	err := ExtractZip(zipPath, destDir)
	if err != nil {
		t.Fatalf("ExtractZip empty failed: %v", err)
	}

	if _, err := os.Stat(destDir); os.IsNotExist(err) {
		t.Error("expected dest dir to be created even for empty zip")
	}
}
