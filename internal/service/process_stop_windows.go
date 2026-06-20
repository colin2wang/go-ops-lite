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

	// Use tasklist to find processes, then taskkill to stop them
	findCmd := exec.Command("cmd", "/c", "tasklist", "/FI", fmt.Sprintf("WINDOWTITLE eq %s", targetPath), "/FO", "CSV")
	output, err := findCmd.CombinedOutput()
	if err == nil && strings.Contains(string(output), targetPath) {
		killCmd := exec.Command("taskkill", "/F", "/IM", targetPath)
		if err := killCmd.Run(); err != nil {
			logFn(taskID, "WARN", fmt.Sprintf("Failed to kill process: %v", err))
		}
	}

	// Also try to find by process name pattern
	findCmd2 := exec.Command("cmd", "/c", "wmic", "process", "where", fmt.Sprintf("CommandLine like '%%%s%%'", targetPath), "get", "ProcessId,Name")
	output2, _ := findCmd2.CombinedOutput()
	if strings.Contains(string(output2), "ProcessId") {
		killCmd2 := exec.Command("cmd", "/c", "wmic", "process", "where", fmt.Sprintf("CommandLine like '%%%s%%'", targetPath), "delete")
		killCmd2.Run()
	}

	time.Sleep(2 * time.Second)
}
