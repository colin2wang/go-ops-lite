package service

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/robfig/cron/v3"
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
	db              *database.DB
	deployConfigSvc *DeployConfigService
	dslExecutor     *DSLExecutor
	cron            *cron.Cron
	running         bool
	mu              sync.Mutex
	entryMap        map[int64]cron.EntryID
}

func NewSchedulerService(db *database.DB, dslExecutor *DSLExecutor) *SchedulerService {
	return &SchedulerService{
		db:              db,
		deployConfigSvc: NewDeployConfigService(db),
		dslExecutor:     dslExecutor,
		cron:            cron.New(),
		entryMap:        make(map[int64]cron.EntryID),
	}
}

func (s *SchedulerService) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	s.running = true
	s.loadAndRegisterTasks()
	s.cron.Start()
	log.Println("[INFO] Scheduler started")
}

func (s *SchedulerService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.running = false
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Println("[INFO] Scheduler stopped")
}

func (s *SchedulerService) loadAndRegisterTasks() {
	conn := s.db.GetConn()
	rows, err := conn.Query("SELECT id, name, cron_expr, type, config, enabled FROM scheduled_tasks")
	if err != nil {
		log.Printf("[ERROR] Failed to query scheduled tasks: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var task ScheduledTask
		if err := rows.Scan(&task.ID, &task.Name, &task.CronExpr, &task.Type, &task.Config, &task.Enabled); err != nil {
			continue
		}
		if task.Enabled {
			s.registerTask(task)
		}
	}
}

func (s *SchedulerService) registerTask(task ScheduledTask) {
	taskCopy := task
	entryID, err := s.cron.AddFunc(task.CronExpr, func() {
		s.executeTask(taskCopy)
	})
	if err != nil {
		log.Printf("[ERROR] Failed to register cron task %s: %v", task.Name, err)
		return
	}
	s.entryMap[task.ID] = entryID
	log.Printf("[INFO] Registered cron task: %s (%s)", task.Name, task.CronExpr)
}

func (s *SchedulerService) unregisterTask(id int64) {
	if entryID, ok := s.entryMap[id]; ok {
		s.cron.Remove(entryID)
		delete(s.entryMap, id)
	}
}

func (s *SchedulerService) executeTask(task ScheduledTask) {
	log.Printf("[INFO] Executing scheduled task: %s (type: %s)", task.Name, task.Type)

	switch task.Type {
	case "deploy":
		var params struct {
			DeployConfigID int64 `json:"deploy_config_id"`
		}
		if err := json.Unmarshal([]byte(task.Config), &params); err != nil {
			log.Printf("[ERROR] Failed to parse deploy config for task %s: %v", task.Name, err)
			return
		}
		taskID, err := s.deployConfigSvc.Execute(params.DeployConfigID)
		if err != nil {
			log.Printf("[ERROR] Failed to execute deploy task %s: %v", task.Name, err)
			return
		}
		log.Printf("[INFO] Deploy task %s started with task ID: %s", task.Name, taskID)

	case "dsl":
		var params struct {
			DSLContent string `json:"dsl_content"`
		}
		if err := json.Unmarshal([]byte(task.Config), &params); err != nil {
			log.Printf("[ERROR] Failed to parse DSL config for task %s: %v", task.Name, err)
			return
		}
		runID := fmt.Sprintf("scheduler-%d", task.ID)
		go s.dslExecutor.Execute(runID, params.DSLContent)
		log.Printf("[INFO] DSL task %s started", task.Name)

	default:
		log.Printf("[WARN] Unknown task type: %s", task.Type)
	}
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

func (s *SchedulerService) Get(id int64) (*ScheduledTask, error) {
	conn := s.db.GetConn()
	var t ScheduledTask
	err := conn.QueryRow("SELECT id, name, cron_expr, type, config, enabled FROM scheduled_tasks WHERE id = ?", id).
		Scan(&t.ID, &t.Name, &t.CronExpr, &t.Type, &t.Config, &t.Enabled)
	if err != nil {
		return nil, fmt.Errorf("task not found: %d", id)
	}
	return &t, nil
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

	s.unregisterTask(task.ID)
	if task.Enabled {
		s.registerTask(*task)
	}

	return nil
}

func (s *SchedulerService) Delete(id int64) error {
	s.unregisterTask(id)
	conn := s.db.GetConn()
	_, err := conn.Exec("DELETE FROM scheduled_tasks WHERE id = ?", id)
	return err
}

func (s *SchedulerService) Toggle(id int64, enabled bool) error {
	conn := s.db.GetConn()
	_, err := conn.Exec("UPDATE scheduled_tasks SET enabled = ? WHERE id = ?", enabled, id)
	if err != nil {
		return err
	}

	s.unregisterTask(id)
	if enabled {
		task, err := s.Get(id)
		if err == nil {
			s.registerTask(*task)
		}
	}

	return nil
}

func (s *SchedulerService) Run(id int64) error {
	task, err := s.Get(id)
	if err != nil {
		return err
	}
	go s.executeTask(*task)
	return nil
}
