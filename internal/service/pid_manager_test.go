package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPIDManagerSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	pm := NewPIDManager(tmpDir)

	targetPath := "/opt/app/app.jar"
	pid := 12345

	if err := pm.SavePID(targetPath, pid); err != nil {
		t.Fatalf("SavePID failed: %v", err)
	}

	loaded, err := pm.LoadPID(targetPath)
	if err != nil {
		t.Fatalf("LoadPID failed: %v", err)
	}

	if loaded != pid {
		t.Errorf("expected PID %d, got %d", pid, loaded)
	}
}

func TestPIDManagerLoadNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	pm := NewPIDManager(tmpDir)

	_, err := pm.LoadPID("/nonexistent/path")
	if err == nil {
		t.Error("expected error loading non-existent PID, got nil")
	}
}

func TestPIDManagerRemovePID(t *testing.T) {
	tmpDir := t.TempDir()
	pm := NewPIDManager(tmpDir)

	targetPath := "/opt/app/app.jar"
	pm.SavePID(targetPath, 12345)

	if err := pm.RemovePID(targetPath); err != nil {
		t.Fatalf("RemovePID failed: %v", err)
	}

	_, err := pm.LoadPID(targetPath)
	if err == nil {
		t.Error("expected error after removing PID file")
	}
}

func TestPIDManagerOverwrite(t *testing.T) {
	tmpDir := t.TempDir()
	pm := NewPIDManager(tmpDir)

	targetPath := "/opt/app/app.jar"

	pm.SavePID(targetPath, 11111)
	pm.SavePID(targetPath, 22222)

	loaded, err := pm.LoadPID(targetPath)
	if err != nil {
		t.Fatalf("LoadPID failed: %v", err)
	}

	if loaded != 22222 {
		t.Errorf("expected overwritten PID 22222, got %d", loaded)
	}
}

func TestPIDManagerSpecialChars(t *testing.T) {
	tmpDir := t.TempDir()
	pm := NewPIDManager(tmpDir)

	targetPath := "C:\\Users\\test\\app.jar"
	pid := 99999

	if err := pm.SavePID(targetPath, pid); err != nil {
		t.Fatalf("SavePID with special chars failed: %v", err)
	}

	loaded, err := pm.LoadPID(targetPath)
	if err != nil {
		t.Fatalf("LoadPID with special chars failed: %v", err)
	}

	if loaded != pid {
		t.Errorf("expected PID %d, got %d", pid, loaded)
	}
}

func TestPIDManagerPIDDirCreated(t *testing.T) {
	tmpDir := filepath.Join(t.TempDir(), "nested", "work")
	NewPIDManager(tmpDir)

	pidDir := filepath.Join(tmpDir, "pids")
	if _, err := os.Stat(pidDir); os.IsNotExist(err) {
		t.Error("expected pids directory to be created")
	}
}

func TestPIDManagerMultipleTargets(t *testing.T) {
	tmpDir := t.TempDir()
	pm := NewPIDManager(tmpDir)

	targets := map[string]int{
		"/opt/app1.jar": 111,
		"/opt/app2.jar": 222,
		"/opt/app3.jar": 333,
	}

	for target, pid := range targets {
		if err := pm.SavePID(target, pid); err != nil {
			t.Fatalf("SavePID for %s failed: %v", target, err)
		}
	}

	for target, expectedPid := range targets {
		loaded, err := pm.LoadPID(target)
		if err != nil {
			t.Fatalf("LoadPID for %s failed: %v", target, err)
		}
		if loaded != expectedPid {
			t.Errorf("for %s: expected PID %d, got %d", target, expectedPid, loaded)
		}
	}
}
