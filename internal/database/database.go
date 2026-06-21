package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(dbPath string) (*DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	conn.SetMaxOpenConns(1)

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS deploy_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL,
			name TEXT NOT NULL,
			version TEXT NOT NULL DEFAULT '',
			file_path TEXT NOT NULL DEFAULT '',
			backup_path TEXT NOT NULL DEFAULT '',
			hash TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			logs TEXT NOT NULL DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS dsl_configs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS task_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id TEXT NOT NULL,
			level TEXT NOT NULL,
			message TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS scheduled_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			cron_expr TEXT NOT NULL,
			type TEXT NOT NULL,
			config TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS deploy_configs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			target_path TEXT NOT NULL DEFAULT '',
			start_cmd TEXT NOT NULL DEFAULT '',
			stop_cmd TEXT NOT NULL DEFAULT '',
			health_check_url TEXT NOT NULL DEFAULT '',
			config_content TEXT NOT NULL DEFAULT '',
			dsl_content TEXT NOT NULL DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS metrics_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cpu_usage REAL,
			mem_usage REAL,
			disk_usage REAL,
			net_sent INTEGER,
			net_recv INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, q := range queries {
		if _, err := db.conn.Exec(q); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	db.conn.Exec("ALTER TABLE deploy_configs ADD COLUMN dsl_content TEXT NOT NULL DEFAULT ''")

	return nil
}

func (db *DB) GetConn() *sql.DB {
	return db.conn
}

func (db *DB) SaveMetrics(cpuUsage, memUsage, diskUsage float64, netSent, netRecv int64) error {
	_, err := db.conn.Exec(
		"INSERT INTO metrics_history (cpu_usage, mem_usage, disk_usage, net_sent, net_recv) VALUES (?, ?, ?, ?, ?)",
		cpuUsage, memUsage, diskUsage, netSent, netRecv,
	)
	return err
}

func (db *DB) GetMetricsHistory(hours int) ([]map[string]interface{}, error) {
	query := `SELECT cpu_usage, mem_usage, disk_usage, net_sent, net_recv, created_at 
			  FROM metrics_history 
			  WHERE created_at > datetime('now', ?) 
			  ORDER BY created_at ASC`

	rows, err := db.conn.Query(query, fmt.Sprintf("-%d hours", hours))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var cpu, mem, disk float64
		var netSent, netRecv int64
		var createdAt string
		if err := rows.Scan(&cpu, &mem, &disk, &netSent, &netRecv, &createdAt); err != nil {
			continue
		}
		results = append(results, map[string]interface{}{
			"cpu_usage":  cpu,
			"mem_usage":  mem,
			"disk_usage": disk,
			"net_sent":   netSent,
			"net_recv":   netRecv,
			"created_at": createdAt,
		})
	}
	return results, nil
}

func (db *DB) CleanupOldTaskLogs(keepDays int) (int64, error) {
	result, err := db.conn.Exec(
		"DELETE FROM task_logs WHERE created_at < datetime('now', ?)",
		fmt.Sprintf("-%d days", keepDays),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup task_logs: %w", err)
	}
	return result.RowsAffected()
}

func (db *DB) CleanupOldDeployHistory(keepDays int) (int64, error) {
	result, err := db.conn.Exec(
		"DELETE FROM deploy_history WHERE created_at < datetime('now', ?)",
		fmt.Sprintf("-%d days", keepDays),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup deploy_history: %w", err)
	}
	return result.RowsAffected()
}

func (db *DB) CleanupOldDeployBackups(backupDir string, keepCount int) (int, error) {
	if keepCount <= 0 {
		keepCount = 5
	}

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("failed to read backup dir: %w", err)
	}

	if len(entries) <= keepCount {
		return 0, nil
	}

	removed := 0
	for i := 0; i < len(entries)-keepCount; i++ {
		path := filepath.Join(backupDir, entries[i].Name())
		if err := os.RemoveAll(path); err != nil {
			log.Printf("[WARN] Failed to remove old backup: %s: %v", path, err)
			continue
		}
		removed++
	}

	return removed, nil
}
