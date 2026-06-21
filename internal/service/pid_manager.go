package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type PIDManager struct {
	pidDir string
}

func NewPIDManager(workDir string) *PIDManager {
	pidDir := filepath.Join(workDir, "pids")
	os.MkdirAll(pidDir, 0755)
	return &PIDManager{pidDir: pidDir}
}

func (m *PIDManager) SavePID(targetPath string, pid int) error {
	pidFile := m.pidFile(targetPath)
	return os.WriteFile(pidFile, []byte(strconv.Itoa(pid)), 0644)
}

func (m *PIDManager) LoadPID(targetPath string) (int, error) {
	pidFile := m.pidFile(targetPath)
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("invalid PID in file: %w", err)
	}
	return pid, nil
}

func (m *PIDManager) RemovePID(targetPath string) error {
	pidFile := m.pidFile(targetPath)
	return os.Remove(pidFile)
}

func (m *PIDManager) pidFile(targetPath string) string {
	safe := strings.ReplaceAll(targetPath, "/", "_")
	safe = strings.ReplaceAll(safe, "\\", "_")
	safe = strings.ReplaceAll(safe, ":", "_")
	return filepath.Join(m.pidDir, safe+".pid")
}
