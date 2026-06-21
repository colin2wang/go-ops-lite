//go:build windows

package service

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func stopProcess(targetPath string, taskID string, logFn func(string, string, string)) {
	logFn(taskID, "INFO", "Stopping existing process...")

	pidManager := NewPIDManager(".")
	pid, err := pidManager.LoadPID(targetPath)
	if err == nil && pid > 0 {
		if isProcessRunning(pid) {
			logFn(taskID, "INFO", fmt.Sprintf("Terminating process PID %d", pid))
			killCmd := exec.Command("taskkill", "/PID", fmt.Sprintf("%d", pid), "/F")
			if err := killCmd.Run(); err != nil {
				logFn(taskID, "WARN", fmt.Sprintf("Failed to kill PID %d: %v", pid, err))
			} else {
				logFn(taskID, "INFO", fmt.Sprintf("Process %d terminated", pid))
			}
			pidManager.RemovePID(targetPath)
			time.Sleep(1 * time.Second)
			return
		}
		pidManager.RemovePID(targetPath)
	}

	logFn(taskID, "INFO", "No PID file found, trying wmic fallback...")

	findCmd := exec.Command("cmd", "/c", "tasklist", "/FI", fmt.Sprintf("WINDOWTITLE eq %s", targetPath), "/FO", "CSV")
	output, err := findCmd.CombinedOutput()
	if err == nil && strings.Contains(string(output), targetPath) {
		killCmd := exec.Command("taskkill", "/F", "/IM", targetPath)
		if err := killCmd.Run(); err != nil {
			logFn(taskID, "WARN", fmt.Sprintf("Failed to kill process: %v", err))
		}
	}

	findCmd2 := exec.Command("cmd", "/c", "wmic", "process", "where", fmt.Sprintf("CommandLine like '%%%s%%'", targetPath), "get", "ProcessId,Name")
	output2, _ := findCmd2.CombinedOutput()
	if strings.Contains(string(output2), "ProcessId") {
		killCmd2 := exec.Command("cmd", "/c", "wmic", "process", "where", fmt.Sprintf("CommandLine like '%%%s%%'", targetPath), "delete")
		killCmd2.Run()
	}

	time.Sleep(2 * time.Second)
}

func isProcessRunning(pid int) bool {
	cmd := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/FO", "CSV")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), fmt.Sprintf("%d", pid))
}
