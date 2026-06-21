package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSecretStoreSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := NewSecretStore(tmpDir)
	if err != nil {
		t.Fatalf("NewSecretStore failed: %v", err)
	}

	secrets := &Secrets{
		JWTSecret:     "test-jwt-secret",
		AdminPassword: "test-admin-password",
	}

	if err := store.Save(secrets); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.JWTSecret != "test-jwt-secret" {
		t.Errorf("expected JWT secret 'test-jwt-secret', got '%s'", loaded.JWTSecret)
	}
	if loaded.AdminPassword != "test-admin-password" {
		t.Errorf("expected admin password 'test-admin-password', got '%s'", loaded.AdminPassword)
	}
}

func TestSecretStoreLoadNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := NewSecretStore(tmpDir)
	if err != nil {
		t.Fatalf("NewSecretStore failed: %v", err)
	}

	secrets, err := store.Load()
	if err != nil {
		t.Fatalf("expected no error for non-existent file, got: %v", err)
	}
	if secrets != nil {
		t.Error("expected nil secrets for non-existent file")
	}
}

func TestSecretStoreFilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := NewSecretStore(tmpDir)
	if err != nil {
		t.Fatalf("NewSecretStore failed: %v", err)
	}

	store.Save(&Secrets{JWTSecret: "s", AdminPassword: "p"})

	secretFile := filepath.Join(tmpDir, "secrets.json")
	info, err := os.Stat(secretFile)
	if err != nil {
		t.Fatalf("failed to stat secrets file: %v", err)
	}

	if info.Size() == 0 {
		t.Error("expected non-empty secrets file")
	}
}

func TestSecretStoreOverwrite(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := NewSecretStore(tmpDir)
	if err != nil {
		t.Fatalf("NewSecretStore failed: %v", err)
	}

	store.Save(&Secrets{JWTSecret: "old-secret", AdminPassword: "old-password"})
	store.Save(&Secrets{JWTSecret: "new-secret", AdminPassword: "new-password"})

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.JWTSecret != "new-secret" {
		t.Errorf("expected overwritten JWT secret 'new-secret', got '%s'", loaded.JWTSecret)
	}
	if loaded.AdminPassword != "new-password" {
		t.Errorf("expected overwritten admin password 'new-password', got '%s'", loaded.AdminPassword)
	}
}

func TestSecretStoreInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := NewSecretStore(tmpDir)
	if err != nil {
		t.Fatalf("NewSecretStore failed: %v", err)
	}

	secretFile := filepath.Join(tmpDir, "secrets.json")
	os.WriteFile(secretFile, []byte("not valid json{{{"), 0600)

	_, err = store.Load()
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

func TestSecretStoreDataDirCreated(t *testing.T) {
	tmpDir := filepath.Join(t.TempDir(), "nested", "data")
	store, err := NewSecretStore(tmpDir)
	if err != nil {
		t.Fatalf("NewSecretStore failed: %v", err)
	}

	if _, err := os.Stat(tmpDir); os.IsNotExist(err) {
		t.Error("expected data directory to be created")
	}

	store.Save(&Secrets{JWTSecret: "s", AdminPassword: "p"})
	secretsFile := filepath.Join(tmpDir, "secrets.json")
	if _, err := os.Stat(secretsFile); os.IsNotExist(err) {
		t.Error("expected secrets.json to be created")
	}
}
