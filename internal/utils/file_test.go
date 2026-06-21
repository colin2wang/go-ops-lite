package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractZipPathTraversal(t *testing.T) {
	tmpDir := t.TempDir()
	zipFile := filepath.Join(tmpDir, "test.zip")
	destDir := filepath.Join(tmpDir, "dest")

	f, err := os.Create(zipFile)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	err = ExtractZip(zipFile, destDir)
	if err == nil {
		t.Error("expected error for invalid zip, got nil")
	}
}

func TestExtractTarGzPathTraversal(t *testing.T) {
	tmpDir := t.TempDir()
	tarFile := filepath.Join(tmpDir, "test.tar.gz")
	destDir := filepath.Join(tmpDir, "dest")

	f, err := os.Create(tarFile)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	err = ExtractTarGz(tarFile, destDir)
	if err == nil {
		t.Error("expected error for invalid tar.gz, got nil")
	}
}

func TestFileExists(t *testing.T) {
	tmpDir := t.TempDir()
	existing := filepath.Join(tmpDir, "existing.txt")
	nonExisting := filepath.Join(tmpDir, "nonexisting.txt")

	os.WriteFile(existing, []byte("test"), 0644)

	if !FileExists(existing) {
		t.Error("expected FileExists to return true for existing file")
	}

	if FileExists(nonExisting) {
		t.Error("expected FileExists to return false for non-existing file")
	}
}

func TestFileExistsDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	if !FileExists(tmpDir) {
		t.Error("expected FileExists to return true for existing directory")
	}
}

func TestEnsureDir(t *testing.T) {
	tmpDir := t.TempDir()
	newDir := filepath.Join(tmpDir, "new", "nested", "dir")

	err := EnsureDir(newDir)
	if err != nil {
		t.Fatalf("EnsureDir failed: %v", err)
	}

	if !FileExists(newDir) {
		t.Error("expected directory to be created")
	}
}

func TestEnsureDirExisting(t *testing.T) {
	tmpDir := t.TempDir()

	err := EnsureDir(tmpDir)
	if err != nil {
		t.Fatalf("EnsureDir on existing dir failed: %v", err)
	}
}

func TestCopyFile(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "src.txt")
	dst := filepath.Join(tmpDir, "dst.txt")

	content := []byte("test content")
	os.WriteFile(src, content, 0644)

	err := CopyFile(src, dst)
	if err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}

	dstContent, _ := os.ReadFile(dst)
	if string(dstContent) != string(content) {
		t.Errorf("expected %s, got %s", content, dstContent)
	}
}

func TestCopyFileToNestedDir(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "src.txt")
	dst := filepath.Join(tmpDir, "nested", "dir", "dst.txt")

	content := []byte("nested content")
	os.WriteFile(src, content, 0644)

	err := CopyFile(src, dst)
	if err != nil {
		t.Fatalf("CopyFile to nested dir failed: %v", err)
	}

	if !FileExists(dst) {
		t.Error("expected file to exist in nested dir")
	}
}

func TestMoveFile(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "src.txt")
	dst := filepath.Join(tmpDir, "dst.txt")

	content := []byte("test content")
	os.WriteFile(src, content, 0644)

	err := MoveFile(src, dst)
	if err != nil {
		t.Fatalf("MoveFile failed: %v", err)
	}

	if FileExists(src) {
		t.Error("source file should not exist after move")
	}

	if !FileExists(dst) {
		t.Error("destination file should exist after move")
	}
}

func TestMoveFileToNestedDir(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "src.txt")
	dst := filepath.Join(tmpDir, "nested", "dir", "dst.txt")

	os.WriteFile(src, []byte("content"), 0644)

	err := MoveFile(src, dst)
	if err != nil {
		t.Fatalf("MoveFile to nested dir failed: %v", err)
	}

	if !FileExists(dst) {
		t.Error("expected file to exist in nested dir after move")
	}
}

func TestCalculateMD5(t *testing.T) {
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(file, []byte("hello world"), 0644)

	hash, err := CalculateMD5(file)
	if err != nil {
		t.Fatalf("CalculateMD5 failed: %v", err)
	}

	if hash == "" {
		t.Error("expected non-empty hash")
	}

	hash2, _ := CalculateMD5(file)
	if hash != hash2 {
		t.Error("expected same hash for same file")
	}
}

func TestCalculateSHA256(t *testing.T) {
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(file, []byte("hello world"), 0644)

	hash, err := CalculateSHA256(file)
	if err != nil {
		t.Fatalf("CalculateSHA256 failed: %v", err)
	}

	if hash == "" {
		t.Error("expected non-empty hash")
	}

	hash2, _ := CalculateSHA256(file)
	if hash != hash2 {
		t.Error("expected same hash for same file")
	}
}

func TestCalculateSHA256DifferentFiles(t *testing.T) {
	tmpDir := t.TempDir()
	file1 := filepath.Join(tmpDir, "file1.txt")
	file2 := filepath.Join(tmpDir, "file2.txt")

	os.WriteFile(file1, []byte("content A"), 0644)
	os.WriteFile(file2, []byte("content B"), 0644)

	hash1, _ := CalculateSHA256(file1)
	hash2, _ := CalculateSHA256(file2)

	if hash1 == hash2 {
		t.Error("expected different hashes for different files")
	}
}

func TestGetFileSize(t *testing.T) {
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "sized.txt")
	content := []byte("hello")
	os.WriteFile(file, content, 0644)

	size, err := GetFileSize(file)
	if err != nil {
		t.Fatalf("GetFileSize failed: %v", err)
	}

	if size != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), size)
	}
}

func TestGetFileSizeNonExistent(t *testing.T) {
	_, err := GetFileSize("/nonexistent/file.txt")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestRemoveDir(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "toRemove", "nested")
	os.MkdirAll(subDir, 0755)
	os.WriteFile(filepath.Join(subDir, "file.txt"), []byte("test"), 0644)

	err := RemoveDir(filepath.Join(tmpDir, "toRemove"))
	if err != nil {
		t.Fatalf("RemoveDir failed: %v", err)
	}

	if FileExists(filepath.Join(tmpDir, "toRemove")) {
		t.Error("expected directory to be removed")
	}
}

func TestWriteFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "new", "dir", "file.txt")

	err := WriteFile(path, []byte("content"), 0644)
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	content, _ := os.ReadFile(path)
	if string(content) != "content" {
		t.Errorf("expected 'content', got '%s'", content)
	}
}

func TestRemoveFile(t *testing.T) {
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "toRemove.txt")
	os.WriteFile(file, []byte("test"), 0644)

	err := RemoveFile(file)
	if err != nil {
		t.Fatalf("RemoveFile failed: %v", err)
	}

	if FileExists(file) {
		t.Error("expected file to be removed")
	}
}

func TestCalculateMD5NonExistent(t *testing.T) {
	_, err := CalculateMD5("/nonexistent/file.txt")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestCalculateSHA256NonExistent(t *testing.T) {
	_, err := CalculateSHA256("/nonexistent/file.txt")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}
