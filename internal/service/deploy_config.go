package service

import (
	"fmt"
	"strings"
	"time"

	"go-ops-lite/internal/database"
	"gopkg.in/yaml.v3"
)

type DeployConfig struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	TargetPath     string    `json:"target_path"`
	StartCmd       string    `json:"start_cmd"`
	StopCmd        string    `json:"stop_cmd"`
	HealthCheckURL string    `json:"health_check_url"`
	ConfigContent  string    `json:"config_content"`
	DSLContent     string    `json:"dsl_content"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type DeployConfigService struct {
	db *database.DB
}

func NewDeployConfigService(db *database.DB) *DeployConfigService {
	return &DeployConfigService{db: db}
}

func (s *DeployConfigService) List() ([]DeployConfig, error) {
	conn := s.db.GetConn()
	rows, err := conn.Query("SELECT id, name, type, target_path, start_cmd, stop_cmd, health_check_url, config_content, dsl_content, created_at, updated_at FROM deploy_configs ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []DeployConfig
	for rows.Next() {
		var c DeployConfig
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.TargetPath, &c.StartCmd, &c.StopCmd, &c.HealthCheckURL, &c.ConfigContent, &c.DSLContent, &c.CreatedAt, &c.UpdatedAt); err != nil {
			continue
		}
		configs = append(configs, c)
	}
	return configs, nil
}

func (s *DeployConfigService) Get(id int64) (*DeployConfig, error) {
	conn := s.db.GetConn()
	row := conn.QueryRow("SELECT id, name, type, target_path, start_cmd, stop_cmd, health_check_url, config_content, dsl_content, created_at, updated_at FROM deploy_configs WHERE id = ?", id)

	var c DeployConfig
	if err := row.Scan(&c.ID, &c.Name, &c.Type, &c.TargetPath, &c.StartCmd, &c.StopCmd, &c.HealthCheckURL, &c.ConfigContent, &c.DSLContent, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, fmt.Errorf("config not found")
	}
	return &c, nil
}

func (s *DeployConfigService) Create(config *DeployConfig) error {
	if config.DSLContent == "" {
		config.DSLContent = ConfigToDSL(config)
	}

	conn := s.db.GetConn()
	result, err := conn.Exec(
		"INSERT INTO deploy_configs (name, type, target_path, start_cmd, stop_cmd, health_check_url, config_content, dsl_content) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		config.Name, config.Type, config.TargetPath, config.StartCmd, config.StopCmd, config.HealthCheckURL, config.ConfigContent, config.DSLContent,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	config.ID = id
	return nil
}

func (s *DeployConfigService) Update(config *DeployConfig) error {
	if config.DSLContent == "" {
		config.DSLContent = ConfigToDSL(config)
	}

	conn := s.db.GetConn()
	_, err := conn.Exec(
		"UPDATE deploy_configs SET name = ?, type = ?, target_path = ?, start_cmd = ?, stop_cmd = ?, health_check_url = ?, config_content = ?, dsl_content = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		config.Name, config.Type, config.TargetPath, config.StartCmd, config.StopCmd, config.HealthCheckURL, config.ConfigContent, config.DSLContent, config.ID,
	)
	return err
}

func (s *DeployConfigService) Delete(id int64) error {
	conn := s.db.GetConn()
	_, err := conn.Exec("DELETE FROM deploy_configs WHERE id = ?", id)
	return err
}

func (s *DeployConfigService) Execute(id int64) (string, error) {
	config, err := s.Get(id)
	if err != nil {
		return "", err
	}

	if config.DSLContent == "" {
		config.DSLContent = ConfigToDSL(config)
	}

	return executeDSLContent(config.DSLContent, s.db)
}

func ConfigToDSL(c *DeployConfig) string {
	var b strings.Builder

	b.WriteString("name: \"")
	b.WriteString(c.Name)
	b.WriteString("\"\n")
	b.WriteString("tasks:\n")
	b.WriteString("  - type: ")
	b.WriteString(c.Type)
	b.WriteString("\n")
	b.WriteString("    name: \"deploy\"\n")
	b.WriteString("    params:\n")

	b.WriteString("      target_path: \"")
	b.WriteString(c.TargetPath)
	b.WriteString("\"\n")

	if c.StartCmd != "" {
		b.WriteString("      start_cmd: \"")
		b.WriteString(c.StartCmd)
		b.WriteString("\"\n")
	}

	if c.StopCmd != "" {
		b.WriteString("      stop_cmd: \"")
		b.WriteString(c.StopCmd)
		b.WriteString("\"\n")
	}

	if c.HealthCheckURL != "" {
		b.WriteString("      health_check_url: \"")
		b.WriteString(c.HealthCheckURL)
		b.WriteString("\"\n")
	}

	return b.String()
}

func DSLToConfig(dslContent string) (*DeployConfig, error) {
	var parsed struct {
		Name  string `yaml:"name"`
		Tasks []struct {
			Type   string                 `yaml:"type"`
			Name   string                 `yaml:"name"`
			Params map[string]interface{} `yaml:"params"`
		} `yaml:"tasks"`
	}

	if err := yaml.Unmarshal([]byte(dslContent), &parsed); err != nil {
		return nil, fmt.Errorf("invalid DSL: %w", err)
	}

	if len(parsed.Tasks) == 0 {
		return nil, fmt.Errorf("DSL has no tasks")
	}

	task := parsed.Tasks[0]
	params := task.Params

	config := &DeployConfig{
		Name: parsed.Name,
		Type: task.Type,
	}

	if v, ok := params["target_path"].(string); ok {
		config.TargetPath = v
	}
	if v, ok := params["start_cmd"].(string); ok {
		config.StartCmd = v
	}
	if v, ok := params["stop_cmd"].(string); ok {
		config.StopCmd = v
	}
	if v, ok := params["health_check_url"].(string); ok {
		config.HealthCheckURL = v
	}

	return config, nil
}

func executeDSLContent(content string, db *database.DB) (string, error) {
	var dslConfig DSLConfig
	if err := yaml.Unmarshal([]byte(content), &dslConfig); err != nil {
		return "", fmt.Errorf("failed to parse DSL: %w", err)
	}

	deployService := NewDeployService("./work", "./backup", db)
	executor := NewDSLExecutor(deployService)

	taskID := fmt.Sprintf("deploy-%d", time.Now().UnixNano())
	go executor.runTasks(taskID, &dslConfig)

	return taskID, nil
}
