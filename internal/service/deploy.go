package service

import (
	"bufio"
	"fmt"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go-ops-lite/internal/database"
	"go-ops-lite/internal/utils"
)

type DeployContext struct {
	TaskID     string
	FilePath   string
	TargetPath string
	Params     map[string]string
}

type DeployStrategy interface {
	Type() string
	Execute(ctx *DeployContext, svc *DeployService) error
}

type DeployService struct {
	workDir        string
	backupDir      string
	db             *database.DB
	logSubscribers map[string][]*websocket.Conn
	strategies     map[string]DeployStrategy
	pathSafety     *PathSafety
	mu             sync.RWMutex
}

func NewDeployService(workDir, backupDir string, db *database.DB) *DeployService {
	svc := &DeployService{
		workDir:        workDir,
		backupDir:      backupDir,
		db:             db,
		logSubscribers: make(map[string][]*websocket.Conn),
		strategies:     make(map[string]DeployStrategy),
		pathSafety:     NewPathSafety(workDir, backupDir),
	}
	svc.registerStrategy(&JarDeployStrategy{})
	svc.registerStrategy(&StaticDeployStrategy{})
	svc.registerStrategy(&BinaryDeployStrategy{})
	svc.registerStrategy(&DockerDeployStrategy{})
	svc.registerStrategy(&ScriptDeployStrategy{})
	return svc
}

func (s *DeployService) registerStrategy(strategy DeployStrategy) {
	s.strategies[strategy.Type()] = strategy
}

func (s *DeployService) Deploy(taskID, strategyType string, ctx *DeployContext) error {
	strategy, ok := s.strategies[strategyType]
	if !ok {
		return fmt.Errorf("unknown deploy strategy: %s", strategyType)
	}
	ctx.TaskID = taskID
	return strategy.Execute(ctx, s)
}

func (s *DeployService) DeployJar(taskID, filePath, targetPath, startCmd, healthURL string) {
	ctx := &DeployContext{
		TaskID:     taskID,
		FilePath:   filePath,
		TargetPath: targetPath,
		Params: map[string]string{
			"start_cmd":        startCmd,
			"health_check_url": healthURL,
		},
	}
	s.Deploy(taskID, "jar", ctx)
}

func (s *DeployService) DeployStatic(taskID, filePath, targetPath string) {
	ctx := &DeployContext{
		TaskID:     taskID,
		FilePath:   filePath,
		TargetPath: targetPath,
		Params:     map[string]string{},
	}
	s.Deploy(taskID, "static", ctx)
}

func (s *DeployService) DeployBinary(taskID, filePath, targetPath, startCmd, stopCmd, healthURL string) {
	ctx := &DeployContext{
		TaskID:     taskID,
		FilePath:   filePath,
		TargetPath: targetPath,
		Params: map[string]string{
			"start_cmd":        startCmd,
			"stop_cmd":         stopCmd,
			"health_check_url": healthURL,
		},
	}
	s.Deploy(taskID, "binary", ctx)
}

func (s *DeployService) DeployDocker(taskID, filePath, targetPath string) {
	ctx := &DeployContext{
		TaskID:     taskID,
		FilePath:   filePath,
		TargetPath: targetPath,
		Params:     map[string]string{},
	}
	s.Deploy(taskID, "docker", ctx)
}

func (s *DeployService) DeployScript(taskID, filePath, targetPath, scriptContent string) {
	ctx := &DeployContext{
		TaskID:     taskID,
		FilePath:   filePath,
		TargetPath: targetPath,
		Params: map[string]string{
			"script_content": scriptContent,
		},
	}
	s.Deploy(taskID, "script", ctx)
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

	taskID := fmt.Sprintf("rollback-%s", id)
	s.log(taskID, "INFO", fmt.Sprintf("Starting rollback for deploy %s", id))

	s.log(taskID, "INFO", "Stopping current process...")
	s.stopExistingProcess(filePath, taskID)

	s.log(taskID, "INFO", fmt.Sprintf("Restoring from backup: %s", backupPath))
	if err := utils.CopyFile(backupPath, filePath); err != nil {
		s.log(taskID, "ERROR", fmt.Sprintf("Failed to restore from backup: %v", err))
		return fmt.Errorf("failed to restore from backup: %w", err)
	}

	switch deployType {
	case "jar":
		s.log(taskID, "INFO", "Restarting application...")
		startCmd := fmt.Sprintf("java -jar %s", filePath)
		if err := s.startProcess(startCmd, taskID); err != nil {
			s.log(taskID, "WARN", fmt.Sprintf("Failed to start process: %v", err))
		}
	case "binary":
		s.log(taskID, "INFO", "Restarting binary...")
		if err := s.startProcess(filePath, taskID); err != nil {
			s.log(taskID, "WARN", fmt.Sprintf("Failed to start binary: %v", err))
		}
	}

	s.log(taskID, "INFO", "Rollback completed successfully")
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

	s.sendRecentLogs(conn, taskID, 100)

	s.mu.Lock()
	s.logSubscribers[taskID] = append(s.logSubscribers[taskID], conn)
	s.mu.Unlock()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}

	s.mu.Lock()
	subs := s.logSubscribers[taskID]
	for i, c := range subs {
		if c == conn {
			s.logSubscribers[taskID] = append(subs[:i], subs[i+1:]...)
			break
		}
	}
	s.mu.Unlock()
}

func (s *DeployService) sendRecentLogs(wsConn *websocket.Conn, taskID string, limit int) {
	if s.db == nil {
		return
	}

	dbConn := s.db.GetConn()
	rows, err := dbConn.Query(
		"SELECT task_id, level, message, created_at FROM task_logs WHERE task_id = ? ORDER BY created_at DESC LIMIT ?",
		taskID, limit,
	)
	if err != nil {
		return
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var tid, level, message string
		var createdAt time.Time
		if err := rows.Scan(&tid, &level, &message, &createdAt); err != nil {
			continue
		}
		logs = append(logs, map[string]interface{}{
			"task_id":    tid,
			"level":      level,
			"message":    message,
			"created_at": createdAt,
		})
	}

	for i := len(logs) - 1; i >= 0; i-- {
		wsConn.WriteJSON(logs[i])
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

	pidManager := NewPIDManager(s.workDir)
	if err := pidManager.SavePID(cmdStr, cmd.Process.Pid); err != nil {
		s.log(taskID, "WARN", fmt.Sprintf("Failed to save PID file: %v", err))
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

func (s *DeployService) GetDeployLogs(id string) ([]map[string]interface{}, error) {
	conn := s.db.GetConn()

	var historyID int64
	if _, err := fmt.Sscanf(id, "%d", &historyID); err != nil {
		return nil, fmt.Errorf("invalid id")
	}

	var taskID string
	row := conn.QueryRow("SELECT name FROM deploy_history WHERE id = ?", historyID)
	if err := row.Scan(&taskID); err != nil {
		return nil, fmt.Errorf("deploy record not found")
	}

	rows, err := conn.Query("SELECT task_id, level, message, created_at FROM task_logs WHERE task_id = ? ORDER BY created_at", taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var tid, level, message string
		var createdAt time.Time
		if err := rows.Scan(&tid, &level, &message, &createdAt); err != nil {
			continue
		}
		logs = append(logs, map[string]interface{}{
			"task_id":    tid,
			"level":      level,
			"message":    message,
			"created_at": createdAt,
		})
	}
	return logs, nil
}
