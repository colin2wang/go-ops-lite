//go:build !windows

package service

import (
	"fmt"
	"os/exec"
	"time"
)

func stopProcess(targetPath string, taskID string, logFn func(string, string, string)) {
	logFn(taskID, "INFO", "Stopping existing process...")
	cmd := exec.Command("pkill", "-f", targetPath)
	if err := cmd.Run(); err != nil {
		logFn(taskID, "WARN", fmt.Sprintf("No existing process found: %v", err))
	}
	time.Sleep(2 * time.Second)
}
