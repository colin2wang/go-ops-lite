package service

import (
	"fmt"
	"time"

	"go-ops-lite/internal/database"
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
	rows, err := conn.Query("SELECT id, name, type, target_path, start_cmd, stop_cmd, health_check_url, config_content, created_at, updated_at FROM deploy_configs ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []DeployConfig
	for rows.Next() {
		var c DeployConfig
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.TargetPath, &c.StartCmd, &c.StopCmd, &c.HealthCheckURL, &c.ConfigContent, &c.CreatedAt, &c.UpdatedAt); err != nil {
			continue
		}
		configs = append(configs, c)
	}
	return configs, nil
}

func (s *DeployConfigService) Get(id int64) (*DeployConfig, error) {
	conn := s.db.GetConn()
	row := conn.QueryRow("SELECT id, name, type, target_path, start_cmd, stop_cmd, health_check_url, config_content, created_at, updated_at FROM deploy_configs WHERE id = ?", id)

	var c DeployConfig
	if err := row.Scan(&c.ID, &c.Name, &c.Type, &c.TargetPath, &c.StartCmd, &c.StopCmd, &c.HealthCheckURL, &c.ConfigContent, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, fmt.Errorf("config not found")
	}
	return &c, nil
}

func (s *DeployConfigService) Create(config *DeployConfig) error {
	conn := s.db.GetConn()
	result, err := conn.Exec(
		"INSERT INTO deploy_configs (name, type, target_path, start_cmd, stop_cmd, health_check_url, config_content) VALUES (?, ?, ?, ?, ?, ?, ?)",
		config.Name, config.Type, config.TargetPath, config.StartCmd, config.StopCmd, config.HealthCheckURL, config.ConfigContent,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	config.ID = id
	return nil
}

func (s *DeployConfigService) Update(config *DeployConfig) error {
	conn := s.db.GetConn()
	_, err := conn.Exec(
		"UPDATE deploy_configs SET name = ?, type = ?, target_path = ?, start_cmd = ?, stop_cmd = ?, health_check_url = ?, config_content = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		config.Name, config.Type, config.TargetPath, config.StartCmd, config.StopCmd, config.HealthCheckURL, config.ConfigContent, config.ID,
	)
	return err
}

func (s *DeployConfigService) Delete(id int64) error {
	conn := s.db.GetConn()
	_, err := conn.Exec("DELETE FROM deploy_configs WHERE id = ?", id)
	return err
}
