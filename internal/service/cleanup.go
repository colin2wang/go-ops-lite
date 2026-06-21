package service

import (
	"log"
	"sync"
	"time"

	"go-ops-lite/internal/database"
)

type CleanupService struct {
	db        *database.DB
	backupDir string
	retention int
	running   bool
	stopCh    chan struct{}
	mu        sync.Mutex
}

func NewCleanupService(db *database.DB, backupDir string, retentionDays int) *CleanupService {
	if retentionDays <= 0 {
		retentionDays = 30
	}
	return &CleanupService{
		db:        db,
		backupDir: backupDir,
		retention: retentionDays,
		stopCh:    make(chan struct{}),
	}
}

func (s *CleanupService) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	s.running = true
	go s.run()
	log.Printf("[INFO] Cleanup service started (retention: %d days)", s.retention)
}

func (s *CleanupService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.running = false
	close(s.stopCh)
	log.Println("[INFO] Cleanup service stopped")
}

func (s *CleanupService) run() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	s.executeCleanup()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.executeCleanup()
		}
	}
}

func (s *CleanupService) executeCleanup() {
	log.Println("[INFO] Running data cleanup...")

	logsRemoved, err := s.db.CleanupOldTaskLogs(s.retention)
	if err != nil {
		log.Printf("[ERROR] Failed to cleanup task_logs: %v", err)
	} else {
		log.Printf("[INFO] Cleaned up %d old task_logs", logsRemoved)
	}

	historyRemoved, err := s.db.CleanupOldDeployHistory(s.retention)
	if err != nil {
		log.Printf("[ERROR] Failed to cleanup deploy_history: %v", err)
	} else {
		log.Printf("[INFO] Cleaned up %d old deploy_history records", historyRemoved)
	}

	backupsRemoved, err := s.db.CleanupOldDeployBackups(s.backupDir, 5)
	if err != nil {
		log.Printf("[ERROR] Failed to cleanup old backups: %v", err)
	} else {
		log.Printf("[INFO] Cleaned up %d old backup files", backupsRemoved)
	}

	log.Println("[INFO] Data cleanup completed")
}

func (s *CleanupService) RunNow() {
	go s.executeCleanup()
}
