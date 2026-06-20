package service

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go-ops-lite/internal/database"
	"go-ops-lite/internal/utils"
)

type DeployService struct {
	workDir        string
	backupDir      string
	db             *database.DB
	logSubscribers map[string][]*websocket.Conn
	mu             sync.RWMutex
}

func NewDeployService(workDir, backupDir string, db *database.DB) *DeployService {
	return &DeployService{
		workDir:        workDir,
		backupDir:      backupDir,
		db:             db,
		logSubscribers: make(map[string][]*websocket.Conn),
	}
}

func (s *DeployService) DeployJar(taskID, filePath, targetPath, startCmd, healthURL string) {
	s.log(taskID, "INFO", "Starting JAR deployment...")
	s.log(taskID, "INFO", fmt.Sprintf("Source: %s", filePath))

	hash := s.calculateFileHash(filePath)
	s.log(taskID, "INFO", fmt.Sprintf("File hash (SHA256): %s", hash))

	backupPath := ""
	historyID := s.createDeployRecord(taskID, "jar", filepath.Base(targetPath), hash)

	if err := utils.EnsureDir(s.backupDir); err != nil {
		s.log(taskID, "ERROR", fmt.Sprintf("Failed to create backup dir: %v", err))
		s.updateDeployStatus(historyID, "failed")
		return
	}

	if utils.FileExists(targetPath) {
		backupPath = filepath.Join(s.backupDir, fmt.Sprintf("%s_%s.bak", filepath.Base(targetPath), time.Now().Format("20060102_150405")))
		s.log(taskID, "INFO", fmt.Sprintf("Backing up old file to: %s", backupPath))
		if err := utils.CopyFile(targetPath, backupPath); err != nil {
			s.log(taskID, "ERROR", fmt.Sprintf("Backup failed: %v", err))
			s.updateDeployStatus(historyID, "failed")
			return
		}
		s.updateDeployBackupPath(historyID, backupPath)
	}

	s.stopExistingProcess(targetPath, taskID)

	if err := utils.MoveFile(filePath, targetPath); err != nil {
		s.log(taskID, "ERROR", fmt.Sprintf("Failed to move file: %v", err))
		s.updateDeployStatus(historyID, "failed")
		return
	}
	s.log(taskID, "INFO", "File deployed successfully")

	if startCmd != "" {
		s.log(taskID, "INFO", "Starting application...")
		if err := s.startProcess(startCmd, taskID); err != nil {
			s.log(taskID, "ERROR", fmt.Sprintf("Failed to start process: %v", err))
			s.updateDeployStatus(historyID, "failed")
			return
		}
	}

	if healthURL != "" {
		s.log(taskID, "INFO", "Running health check...")
		if err := s.healthCheck(healthURL); err != nil {
			s.log(taskID, "WARN", fmt.Sprintf("Health check failed: %v", err))
		} else {
			s.log(taskID, "INFO", "Health check passed")
		}
	}

	s.log(taskID, "INFO", "Deployment completed successfully")
	s.updateDeployStatus(historyID, "success")
}

func (s *DeployService) DeployStatic(taskID, filePath, targetPath string) {
	s.log(taskID, "INFO", "Starting static resource deployment...")
	s.log(taskID, "INFO", fmt.Sprintf("Source: %s", filePath))

	hash := s.calculateFileHash(filePath)
	s.log(taskID, "INFO", fmt.Sprintf("File hash (SHA256): %s", hash))

	historyID := s.createDeployRecord(taskID, "static", filepath.Base(targetPath), hash)

	tmpDir := filepath.Join("tmp", taskID)
	defer os.RemoveAll(tmpDir)

	s.log(taskID, "INFO", "Extracting archive...")
	if err := utils.ExtractArchive(filePath, tmpDir); err != nil {
		s.log(taskID, "ERROR", fmt.Sprintf("Extract failed: %v", err))
		s.updateDeployStatus(historyID, "failed")
		return
	}

	if utils.FileExists(targetPath) {
		bakPath := targetPath + ".bak"
		s.log(taskID, "INFO", fmt.Sprintf("Backing up old directory to: %s", bakPath))
		os.RemoveAll(bakPath)
		if err := os.Rename(targetPath, bakPath); err != nil {
			s.log(taskID, "ERROR", fmt.Sprintf("Backup failed: %v", err))
			s.updateDeployStatus(historyID, "failed")
			return
		}
		s.updateDeployBackupPath(historyID, bakPath)
		defer os.RemoveAll(bakPath)
	}

	s.log(taskID, "INFO", "Moving new files to target...")
	if err := os.Rename(tmpDir, targetPath); err != nil {
		s.log(taskID, "ERROR", fmt.Sprintf("Move failed: %v", err))
		s.updateDeployStatus(historyID, "failed")
		return
	}

	s.log(taskID, "INFO", "Static resource deployment completed")
	s.updateDeployStatus(historyID, "success")
}

func (s *DeployService) Rollback(id string) error {
	conn := s.db.GetConn()
	row := conn.QueryRow("SELECT type, file_path, backup_path FROM deploy_history WHERE id = ?", id)

	var deployType, filePath, backupPath string
	if err := row.Scan(&deployType, &filePath, &backupPath); err != nil {
		return fmt.Errorf("deploy record not found: %w", err)
	}

	if backupPath == "" {
		return fmt.Errorf("no backup available for rollback")
	}

	if !utils.FileExists(backupPath) {
		return fmt.Errorf("backup file not found: %s", backupPath)
	}

	if err := utils.CopyFile(backupPath, filePath); err != nil {
		return fmt.Errorf("failed to restore from backup: %w", err)
	}

	return nil
}

func (s *DeployService) GetDeployHistory() ([]map[string]interface{}, error) {
	conn := s.db.GetConn()
	rows, err := conn.Query("SELECT id, type, name, hash, status, created_at FROM deploy_history ORDER BY created_at DESC LIMIT 50")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id int64
		var deployType, name, hash, status string
		var createdAt time.Time
		if err := rows.Scan(&id, &deployType, &name, &hash, &status, &createdAt); err != nil {
			continue
		}
		results = append(results, map[string]interface{}{
			"id":         id,
			"type":       deployType,
			"name":       name,
			"hash":       hash,
			"status":     status,
			"created_at": createdAt,
		})
	}
	return results, nil
}

func (s *DeployService) SubscribeLogs(taskID string, w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	s.mu.Lock()
	s.logSubscribers[taskID] = append(s.logSubscribers[taskID], conn)
	s.mu.Unlock()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (s *DeployService) log(taskID, level, message string) {
	s.saveLog(taskID, level, message)

	s.mu.RLock()
	subs := s.logSubscribers[taskID]
	s.mu.RUnlock()

	for _, conn := range subs {
		conn.WriteJSON(map[string]interface{}{
			"task_id":    taskID,
			"level":      level,
			"message":    message,
			"created_at": time.Now(),
		})
	}
	fmt.Printf("[%s][%s] %s\n", taskID, level, message)
}

func (s *DeployService) saveLog(taskID, level, message string) {
	if s.db == nil {
		return
	}
	conn := s.db.GetConn()
	conn.Exec("INSERT INTO task_logs (task_id, level, message) VALUES (?, ?, ?)", taskID, level, message)
}

func (s *DeployService) createDeployRecord(taskID, deployType, name, backupPath string) int64 {
	if s.db == nil {
		return 0
	}
	conn := s.db.GetConn()
	result, err := conn.Exec(
		"INSERT INTO deploy_history (type, name, status, backup_path) VALUES (?, ?, ?, ?)",
		deployType, name, "running", backupPath,
	)
	if err != nil {
		return 0
	}
	id, _ := result.LastInsertId()
	return id
}

func (s *DeployService) updateDeployBackupPath(id int64, backupPath string) {
	if s.db == nil || id == 0 {
		return
	}
	conn := s.db.GetConn()
	conn.Exec("UPDATE deploy_history SET backup_path = ? WHERE id = ?", backupPath, id)
}

func (s *DeployService) updateDeployStatus(id int64, status string) {
	if s.db == nil || id == 0 {
		return
	}
	conn := s.db.GetConn()
	conn.Exec("UPDATE deploy_history SET status = ? WHERE id = ?", status, id)
}

func (s *DeployService) calculateFileHash(filePath string) string {
	hash, err := utils.CalculateSHA256(filePath)
	if err != nil {
		return ""
	}
	return hash
}

func (s *DeployService) stopExistingProcess(targetPath, taskID string) {
	stopProcess(targetPath, taskID, s.log)
}

func (s *DeployService) startProcess(cmdStr, taskID string) error {
	cmd := exec.Command("sh", "-c", cmdStr)
	setProcessGroup(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	go s.streamOutput(taskID, stdout)
	go s.streamOutput(taskID, stderr)

	return cmd.Wait()
}

func (s *DeployService) streamOutput(taskID string, r interface{ Read([]byte) (int, error) }) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		s.log(taskID, "OUTPUT", scanner.Text())
	}
}

func (s *DeployService) healthCheck(url string) error {
	client := &http.Client{Timeout: 10 * time.Second}
	for i := 0; i < 30; i++ {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("health check timeout after 60s")
}

func (s *DeployService) GetDeployHistoryByID(id string) (map[string]interface{}, error) {
	conn := s.db.GetConn()
	row := conn.QueryRow("SELECT id, type, name, status, created_at FROM deploy_history WHERE id = ?", id)

	var deployID int64
	var deployType, name, status string
	var createdAt time.Time
	if err := row.Scan(&deployID, &deployType, &name, &status, &createdAt); err != nil {
		return nil, fmt.Errorf("record not found")
	}

	return map[string]interface{}{
		"id":         deployID,
		"type":       deployType,
		"name":       name,
		"status":     status,
		"created_at": createdAt,
	}, nil
}
