package service

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"go-ops-lite/internal/utils"
)

type BinaryDeployStrategy struct{}

func (s *BinaryDeployStrategy) Type() string { return "binary" }

func (s *BinaryDeployStrategy) Execute(ctx *DeployContext, svc *DeployService) error {
	svc.log(ctx.TaskID, "INFO", "Starting binary deployment...")
	svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Source: %s", ctx.FilePath))

	hash := svc.calculateFileHash(ctx.FilePath)
	svc.log(ctx.TaskID, "INFO", fmt.Sprintf("File hash (SHA256): %s", hash))

	historyID := svc.createDeployRecord(ctx.TaskID, "binary", filepath.Base(ctx.TargetPath), hash)

	backupPath := ""
	if utils.FileExists(ctx.TargetPath) {
		backupPath = filepath.Join(svc.backupDir, fmt.Sprintf("%s_%s.bak", filepath.Base(ctx.TargetPath), time.Now().Format("20060102_150405")))
		svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Backing up old file to: %s", backupPath))
		if err := utils.EnsureDir(svc.backupDir); err != nil {
			svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to create backup dir: %v", err))
			svc.updateDeployStatus(historyID, "failed")
			return err
		}
		if err := utils.CopyFile(ctx.TargetPath, backupPath); err != nil {
			svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Backup failed: %v", err))
			svc.updateDeployStatus(historyID, "failed")
			return err
		}
		svc.updateDeployBackupPath(historyID, backupPath)
	}

	stopCmd := ctx.Params["stop_cmd"]
	if stopCmd != "" {
		svc.stopExistingProcess(ctx.TargetPath, ctx.TaskID)
	}

	if err := utils.MoveFile(ctx.FilePath, ctx.TargetPath); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to move file: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	if runtime.GOOS != "windows" {
		os.Chmod(ctx.TargetPath, 0755)
	}

	svc.log(ctx.TaskID, "INFO", "Binary deployed successfully")

	startCmd := ctx.Params["start_cmd"]
	if startCmd != "" {
		svc.log(ctx.TaskID, "INFO", "Starting application...")
		if err := svc.startProcess(startCmd, ctx.TaskID); err != nil {
			svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to start process: %v", err))
			svc.updateDeployStatus(historyID, "failed")
			return err
		}
	}

	healthURL := ctx.Params["health_check_url"]
	if healthURL != "" {
		svc.log(ctx.TaskID, "INFO", "Running health check...")
		if err := svc.healthCheck(healthURL); err != nil {
			svc.log(ctx.TaskID, "WARN", fmt.Sprintf("Health check failed: %v", err))
		} else {
			svc.log(ctx.TaskID, "INFO", "Health check passed")
		}
	}

	svc.log(ctx.TaskID, "INFO", "Binary deployment completed successfully")
	svc.updateDeployStatus(historyID, "success")
	return nil
}
