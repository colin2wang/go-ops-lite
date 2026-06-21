package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPathSafetyAllowed(t *testing.T) {
	tmpDir := t.TempDir()
	allowedDir := filepath.Join(tmpDir, "allowed")
	os.MkdirAll(allowedDir, 0755)

	ps := NewPathSafety(allowedDir)

	testPath := filepath.Join(allowedDir, "subdir", "file.txt")
	if err := ps.IsAllowed(testPath); err != nil {
		t.Errorf("expected path to be allowed, got error: %v", err)
	}
}

func TestPathSafetyBlocked(t *testing.T) {
	tmpDir := t.TempDir()
	allowedDir := filepath.Join(tmpDir, "allowed")
	blockedDir := filepath.Join(tmpDir, "blocked")
	os.MkdirAll(allowedDir, 0755)
	os.MkdirAll(blockedDir, 0755)

	ps := NewPathSafety(allowedDir)

	blockedPath := filepath.Join(blockedDir, "file.txt")
	if err := ps.IsAllowed(blockedPath); err == nil {
		t.Error("expected path outside allowed dir to be blocked")
	}
}

func TestPathSafetyTraversal(t *testing.T) {
	tmpDir := t.TempDir()
	allowedDir := filepath.Join(tmpDir, "allowed")
	os.MkdirAll(allowedDir, 0755)

	ps := NewPathSafety(allowedDir)

	traversalPath := filepath.Join(allowedDir, "..", "..", "etc", "passwd")
	if err := ps.IsAllowed(traversalPath); err == nil {
		t.Error("expected path traversal to be blocked")
	}
}

func TestPathSafetyMultipleDirs(t *testing.T) {
	tmpDir := t.TempDir()
	dir1 := filepath.Join(tmpDir, "dir1")
	dir2 := filepath.Join(tmpDir, "dir2")
	os.MkdirAll(dir1, 0755)
	os.MkdirAll(dir2, 0755)

	ps := NewPathSafety(dir1, dir2)

	if err := ps.IsAllowed(filepath.Join(dir1, "file.txt")); err != nil {
		t.Errorf("expected path in dir1 to be allowed, got: %v", err)
	}
	if err := ps.IsAllowed(filepath.Join(dir2, "file.txt")); err != nil {
		t.Errorf("expected path in dir2 to be allowed, got: %v", err)
	}

	blockedDir := filepath.Join(tmpDir, "dir3")
	os.MkdirAll(blockedDir, 0755)
	if err := ps.IsAllowed(filepath.Join(blockedDir, "file.txt")); err == nil {
		t.Error("expected path in dir3 to be blocked")
	}
}

func TestPathSafetyValidateWrite(t *testing.T) {
	tmpDir := t.TempDir()
	allowedDir := filepath.Join(tmpDir, "allowed")
	os.MkdirAll(allowedDir, 0755)

	ps := NewPathSafety(allowedDir)

	existingSubdir := filepath.Join(allowedDir, "subdir")
	os.MkdirAll(existingSubdir, 0755)
	if err := ps.ValidateWrite(filepath.Join(existingSubdir, "file.txt")); err != nil {
		t.Errorf("expected write to existing subdir to be allowed, got: %v", err)
	}

	nonExistingDir := filepath.Join(allowedDir, "nonexistent", "deep")
	if err := ps.ValidateWrite(filepath.Join(nonExistingDir, "file.txt")); err == nil {
		t.Error("expected write to nonexistent parent dir to fail")
	}
}

func TestPathSafetyValidateExecute(t *testing.T) {
	tmpDir := t.TempDir()
	allowedDir := filepath.Join(tmpDir, "allowed")
	os.MkdirAll(allowedDir, 0755)

	ps := NewPathSafety(allowedDir)

	if err := ps.ValidateExecute(filepath.Join(allowedDir, "script.sh")); err != nil {
		t.Errorf("expected execute in allowed dir, got: %v", err)
	}

	if err := ps.ValidateExecute("/tmp/evil.sh"); err == nil {
		t.Error("expected execute outside allowed dir to fail")
	}
}

func TestPathSafetyEmptyAllowedDirs(t *testing.T) {
	ps := NewPathSafety()

	if err := ps.IsAllowed("/any/path"); err == nil {
		t.Error("expected all paths to be blocked when no allowed dirs configured")
	}
}

func TestPathSafetyRelativePath(t *testing.T) {
	tmpDir := t.TempDir()
	allowedDir := filepath.Join(tmpDir, "allowed")
	os.MkdirAll(allowedDir, 0755)

	ps := NewPathSafety(allowedDir)

	if err := ps.IsAllowed("relative/path/file.txt"); err == nil {
		t.Error("expected relative path outside allowed dir to be blocked")
	}
}
