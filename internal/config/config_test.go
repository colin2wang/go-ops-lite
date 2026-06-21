package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected default host 0.0.0.0, got %s", cfg.Server.Host)
	}
	if cfg.JWT.ExpireDays != 7 {
		t.Errorf("expected default expire days 7, got %d", cfg.JWT.ExpireDays)
	}
	if cfg.Database.Path != "./data/opslite.db" {
		t.Errorf("expected default db path ./data/opslite.db, got %s", cfg.Database.Path)
	}
	if cfg.Deploy.WorkDir != "./work" {
		t.Errorf("expected default work dir ./work, got %s", cfg.Deploy.WorkDir)
	}
	if cfg.Deploy.BackupDir != "./backup" {
		t.Errorf("expected default backup dir ./backup, got %s", cfg.Deploy.BackupDir)
	}
	if cfg.Deploy.LogDir != "./logs" {
		t.Errorf("expected default log dir ./logs, got %s", cfg.Deploy.LogDir)
	}
	if cfg.Security.MaxLoginAttempts != 5 {
		t.Errorf("expected default max login attempts 5, got %d", cfg.Security.MaxLoginAttempts)
	}
	if cfg.Security.LockoutMinutes != 10 {
		t.Errorf("expected default lockout minutes 10, got %d", cfg.Security.LockoutMinutes)
	}
	if cfg.Monitor.IntervalSeconds != 3 {
		t.Errorf("expected default monitor interval 3, got %d", cfg.Monitor.IntervalSeconds)
	}
}

func TestLoadNonExistentFile(t *testing.T) {
	cfg, err := Load("/nonexistent/path/config.yaml")
	if err != nil {
		t.Fatalf("expected no error for nonexistent file, got: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port when file missing, got %d", cfg.Server.Port)
	}
}

func TestLoadValidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `
server:
  port: 9090
  host: "127.0.0.1"
jwt:
  secret: "my-secret"
  expire_days: 30
database:
  path: "./test.db"
deploy:
  work_dir: "/tmp/work"
  backup_dir: "/tmp/backup"
  log_dir: "/tmp/logs"
security:
  max_login_attempts: 3
  lockout_minutes: 5
monitor:
  interval_seconds: 1
`
	os.WriteFile(cfgPath, []byte(yamlContent), 0644)

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", cfg.Server.Host)
	}
	if cfg.JWT.Secret != "my-secret" {
		t.Errorf("expected secret my-secret, got %s", cfg.JWT.Secret)
	}
	if cfg.JWT.ExpireDays != 30 {
		t.Errorf("expected expire days 30, got %d", cfg.JWT.ExpireDays)
	}
	if cfg.Database.Path != "./test.db" {
		t.Errorf("expected db path ./test.db, got %s", cfg.Database.Path)
	}
	if cfg.Security.MaxLoginAttempts != 3 {
		t.Errorf("expected max login attempts 3, got %d", cfg.Security.MaxLoginAttempts)
	}
	if cfg.Monitor.IntervalSeconds != 1 {
		t.Errorf("expected monitor interval 1, got %d", cfg.Monitor.IntervalSeconds)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "bad.yaml")

	os.WriteFile(cfgPath, []byte("{{invalid yaml"), 0644)

	_, err := Load(cfgPath)
	if err == nil {
		t.Error("expected error for invalid YAML, got nil")
	}
}

func TestLoadPartialYAML(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "partial.yaml")

	yamlContent := `
server:
  port: 3000
`
	os.WriteFile(cfgPath, []byte(yamlContent), 0644)

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.Server.Port != 3000 {
		t.Errorf("expected port 3000, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected default host for unset field, got %s", cfg.Server.Host)
	}
	if cfg.JWT.ExpireDays != 7 {
		t.Errorf("expected default expire days for unset field, got %d", cfg.JWT.ExpireDays)
	}
}
