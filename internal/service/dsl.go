package service

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"go-ops-lite/internal/database"
	"go-ops-lite/internal/models"
	"gopkg.in/yaml.v3"
)

type DSLConfig struct {
	Version string    `yaml:"version"`
	Name    string    `yaml:"name"`
	Tasks   []DSLTask `yaml:"tasks"`
}

type DSLTask struct {
	Name   string                 `yaml:"name"`
	Type   string                 `yaml:"type"`
	Config map[string]interface{} `yaml:"config"`
}

type DSLService struct {
	deployService *DeployService
	db            *database.DB
}

func NewDSLService(deployService *DeployService, db *database.DB) *DSLService {
	return &DSLService{
		deployService: deployService,
		db:            db,
	}
}

func (s *DSLService) List() ([]*models.DSLConfig, error) {
	conn := s.db.GetConn()
	rows, err := conn.Query("SELECT id, name, content, created_at, updated_at FROM dsl_configs ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.DSLConfig
	for rows.Next() {
		var cfg models.DSLConfig
		if err := rows.Scan(&cfg.ID, &cfg.Name, &cfg.Content, &cfg.CreatedAt, &cfg.UpdatedAt); err != nil {
			continue
		}
		result = append(result, &cfg)
	}
	return result, nil
}

func (s *DSLService) Save(id int64, name, content string) error {
	if err := s.validateDSL(content); err != nil {
		return fmt.Errorf("invalid DSL: %w", err)
	}

	conn := s.db.GetConn()
	now := time.Now()

	if id == 0 {
		result, err := conn.Exec(
			"INSERT INTO dsl_configs (name, content, created_at, updated_at) VALUES (?, ?, ?, ?)",
			name, content, now, now,
		)
		if err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
		_, _ = result.LastInsertId()
	} else {
		_, err := conn.Exec(
			"UPDATE dsl_configs SET name = ?, content = ?, updated_at = ? WHERE id = ?",
			name, content, now, id,
		)
		if err != nil {
			return fmt.Errorf("failed to update config: %w", err)
		}
	}

	return nil
}

func (s *DSLService) Execute(id string) (string, error) {
	configID := int64(0)
	if _, err := fmt.Sscanf(id, "%d", &configID); err != nil {
		return "", fmt.Errorf("invalid id: %s", id)
	}

	conn := s.db.GetConn()
	var content string
	err := conn.QueryRow("SELECT content FROM dsl_configs WHERE id = ?", configID).Scan(&content)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("config not found: %d", configID)
	}
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}

	var dslConfig DSLConfig
	if err := yaml.Unmarshal([]byte(content), &dslConfig); err != nil {
		return "", fmt.Errorf("failed to parse DSL: %w", err)
	}

	taskID := uuid.New().String()

	go s.executeTasks(taskID, &dslConfig)

	return taskID, nil
}

func (s *DSLService) Delete(id int64) error {
	conn := s.db.GetConn()
	_, err := conn.Exec("DELETE FROM dsl_configs WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete config: %w", err)
	}
	return nil
}

func (s *DSLService) validateDSL(content string) error {
	var config DSLConfig
	return yaml.Unmarshal([]byte(content), &config)
}

func (s *DSLService) executeTasks(taskID string, config *DSLConfig) {
	for _, task := range config.Tasks {
		switch task.Type {
		case "java_deploy":
			s.executeJavaDeploy(taskID, task)
		case "static_deploy":
			s.executeStaticDeploy(taskID, task)
		default:
			fmt.Printf("[%s] Unknown task type: %s\n", taskID, task.Type)
		}
	}
}

func (s *DSLService) executeJavaDeploy(taskID string, task DSLTask) {
	jarName, _ := task.Config["jar_name"].(string)
	targetPath, _ := task.Config["target_path"].(string)
	startCmd, _ := task.Config["start_cmd"].(string)
	healthURL, _ := task.Config["health_check_url"].(string)

	uploadPath := filepath.Join("uploads", taskID, jarName)
	s.deployService.DeployJar(taskID, uploadPath, targetPath, startCmd, healthURL)
}

func (s *DSLService) executeStaticDeploy(taskID string, task DSLTask) {
	packageName, _ := task.Config["package_name"].(string)
	targetPath, _ := task.Config["target_path"].(string)

	uploadPath := filepath.Join("uploads", taskID, packageName)
	s.deployService.DeployStatic(taskID, uploadPath, targetPath)
}
