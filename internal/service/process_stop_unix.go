//go:build !windows

package service

import (
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

func stopProcess(targetPath string, taskID string, logFn func(string, string, string)) {
	logFn(taskID, "INFO", "Stopping existing process...")

	pidManager := NewPIDManager(".")
	pid, err := pidManager.LoadPID(targetPath)
	if err == nil && pid > 0 {
		if isProcessRunning(pid) {
			logFn(taskID, "INFO", fmt.Sprintf("Sending SIGTERM to PID %d", pid))
			syscall.Kill(pid, syscall.SIGTERM)

			for i := 0; i < 10; i++ {
				time.Sleep(500 * time.Millisecond)
				if !isProcessRunning(pid) {
					logFn(taskID, "INFO", fmt.Sprintf("Process %d terminated gracefully", pid))
					pidManager.RemovePID(targetPath)
					return
				}
			}

			logFn(taskID, "WARN", fmt.Sprintf("Process %d did not terminate, sending SIGKILL", pid))
			syscall.Kill(pid, syscall.SIGKILL)
			time.Sleep(1 * time.Second)
			pidManager.RemovePID(targetPath)
			return
		}
		pidManager.RemovePID(targetPath)
	}

	logFn(taskID, "INFO", "No PID file found, trying pkill fallback...")
	killByPath(targetPath, taskID, logFn)
}

func isProcessRunning(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil
}

func killByPath(targetPath string, taskID string, logFn func(string, string, string)) {
	cmd := exec.Command("pkill", "-f", targetPath)
	if err := cmd.Run(); err != nil {
		logFn(taskID, "WARN", fmt.Sprintf("No existing process found: %v", err))
	}
	time.Sleep(2 * time.Second)
}
