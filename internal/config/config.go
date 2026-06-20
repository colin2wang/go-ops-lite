package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	JWT      JWTConfig      `yaml:"jwt"`
	Database DatabaseConfig `yaml:"database"`
	Deploy   DeployConfig   `yaml:"deploy"`
	Security SecurityConfig `yaml:"security"`
	Monitor  MonitorConfig  `yaml:"monitor"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

type JWTConfig struct {
	Secret     string `yaml:"secret"`
	ExpireDays int    `yaml:"expire_days"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type DeployConfig struct {
	WorkDir   string `yaml:"work_dir"`
	BackupDir string `yaml:"backup_dir"`
	LogDir    string `yaml:"log_dir"`
}

type SecurityConfig struct {
	MaxLoginAttempts int `yaml:"max_login_attempts"`
	LockoutMinutes   int `yaml:"lockout_minutes"`
}

type MonitorConfig struct {
	IntervalSeconds int `yaml:"interval_seconds"`
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: 8080,
			Host: "0.0.0.0",
		},
		JWT: JWTConfig{
			Secret:     "",
			ExpireDays: 7,
		},
		Database: DatabaseConfig{
			Path: "./data/opslite.db",
		},
		Deploy: DeployConfig{
			WorkDir:   "./work",
			BackupDir: "./backup",
			LogDir:    "./logs",
		},
		Security: SecurityConfig{
			MaxLoginAttempts: 5,
			LockoutMinutes:   10,
		},
		Monitor: MonitorConfig{
			IntervalSeconds: 3,
		},
	}
}

func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return cfg, nil
}
