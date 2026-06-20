package models

import (
	"time"
)

type DeployHistory struct {
	ID        int64     `json:"id" db:"id"`
	Type      string    `json:"type" db:"type"`
	Name      string    `json:"name" db:"name"`
	Version   string    `json:"version" db:"version"`
	FilePath  string    `json:"file_path" db:"file_path"`
	Hash      string    `json:"hash" db:"hash"`
	Status    string    `json:"status" db:"status"`
	Logs      string    `json:"logs" db:"logs"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type DSLConfig struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Content   string    `json:"content" db:"content"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type TaskLog struct {
	ID        int64     `json:"id" db:"id"`
	TaskID    string    `json:"task_id" db:"task_id"`
	Level     string    `json:"level" db:"level"`
	Message   string    `json:"message" db:"message"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type ScheduledTask struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CronExpr  string    `json:"cron_expr" db:"cron_expr"`
	Type      string    `json:"type" db:"type"`
	Config    string    `json:"config" db:"config"`
	Enabled   bool      `json:"enabled" db:"enabled"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
