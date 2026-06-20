package service

import (
	"fmt"
	"log"
	"sync"
	"time"

	"go-ops-lite/internal/database"
)

type ScheduledTask struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	CronExpr string `json:"cron_expr"`
	Type     string `json:"type"`
	Config   string `json:"config"`
	Enabled  bool   `json:"enabled"`
}

type SchedulerService struct {
	db      *database.DB
	running bool
	stopCh  chan struct{}
	mu      sync.Mutex
}

func NewSchedulerService(db *database.DB) *SchedulerService {
	return &SchedulerService{
		db:     db,
		stopCh: make(chan struct{}),
	}
}

func (s *SchedulerService) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	s.running = true
	go s.run()
	log.Println("[INFO] Scheduler started")
}

func (s *SchedulerService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.running = false
	close(s.stopCh)
	log.Println("[INFO] Scheduler stopped")
}

func (s *SchedulerService) run() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkAndRunTasks()
		}
	}
}

func (s *SchedulerService) checkAndRunTasks() {
	conn := s.db.GetConn()
	rows, err := conn.Query("SELECT id, name, cron_expr, type, config FROM scheduled_tasks WHERE enabled = 1")
	if err != nil {
		log.Printf("[ERROR] Failed to query scheduled tasks: %v", err)
		return
	}
	defer rows.Close()

	now := time.Now()
	for rows.Next() {
		var task ScheduledTask
		if err := rows.Scan(&task.ID, &task.Name, &task.CronExpr, &task.Type, &task.Config); err != nil {
			continue
		}
		if s.shouldRun(task.CronExpr, now) {
			go s.executeTask(task)
		}
	}
}

func (s *SchedulerService) shouldRun(cronExpr string, now time.Time) bool {
	if cronExpr == "@hourly" {
		return now.Minute() == 0
	}
	if cronExpr == "@daily" {
		return now.Hour() == 0 && now.Minute() == 0
	}
	return false
}

func (s *SchedulerService) executeTask(task ScheduledTask) {
	log.Printf("[INFO] Executing scheduled task: %s (type: %s)", task.Name, task.Type)
}

func (s *SchedulerService) List() ([]ScheduledTask, error) {
	conn := s.db.GetConn()
	rows, err := conn.Query("SELECT id, name, cron_expr, type, config, enabled FROM scheduled_tasks ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []ScheduledTask
	for rows.Next() {
		var t ScheduledTask
		if err := rows.Scan(&t.ID, &t.Name, &t.CronExpr, &t.Type, &t.Config, &t.Enabled); err != nil {
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (s *SchedulerService) Save(task *ScheduledTask) error {
	conn := s.db.GetConn()
	if task.ID == 0 {
		result, err := conn.Exec(
			"INSERT INTO scheduled_tasks (name, cron_expr, type, config, enabled) VALUES (?, ?, ?, ?, ?)",
			task.Name, task.CronExpr, task.Type, task.Config, task.Enabled,
		)
		if err != nil {
			return fmt.Errorf("failed to save task: %w", err)
		}
		id, _ := result.LastInsertId()
		task.ID = id
	} else {
		_, err := conn.Exec(
			"UPDATE scheduled_tasks SET name = ?, cron_expr = ?, type = ?, config = ?, enabled = ? WHERE id = ?",
			task.Name, task.CronExpr, task.Type, task.Config, task.Enabled, task.ID,
		)
		if err != nil {
			return fmt.Errorf("failed to update task: %w", err)
		}
	}
	return nil
}

func (s *SchedulerService) Delete(id int64) error {
	conn := s.db.GetConn()
	_, err := conn.Exec("DELETE FROM scheduled_tasks WHERE id = ?", id)
	return err
}

func (s *SchedulerService) Toggle(id int64, enabled bool) error {
	conn := s.db.GetConn()
	_, err := conn.Exec("UPDATE scheduled_tasks SET enabled = ? WHERE id = ?", enabled, id)
	return err
}
