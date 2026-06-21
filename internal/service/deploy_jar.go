package service

import (
	"fmt"
	"path/filepath"
	"time"

	"go-ops-lite/internal/utils"
)

type JarDeployStrategy struct{}

func (s *JarDeployStrategy) Type() string { return "jar" }

func (s *JarDeployStrategy) Execute(ctx *DeployContext, svc *DeployService) error {
	svc.log(ctx.TaskID, "INFO", "Starting JAR deployment...")
	svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Source: %s", ctx.FilePath))

	hash := svc.calculateFileHash(ctx.FilePath)
	svc.log(ctx.TaskID, "INFO", fmt.Sprintf("File hash (SHA256): %s", hash))

	backupPath := ""
	historyID := svc.createDeployRecord(ctx.TaskID, "jar", filepath.Base(ctx.TargetPath), hash)

	if err := utils.EnsureDir(svc.backupDir); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to create backup dir: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	if utils.FileExists(ctx.TargetPath) {
		backupPath = filepath.Join(svc.backupDir, fmt.Sprintf("%s_%s.bak", filepath.Base(ctx.TargetPath), time.Now().Format("20060102_150405")))
		svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Backing up old file to: %s", backupPath))
		if err := utils.CopyFile(ctx.TargetPath, backupPath); err != nil {
			svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Backup failed: %v", err))
			svc.updateDeployStatus(historyID, "failed")
			return err
		}
		svc.updateDeployBackupPath(historyID, backupPath)
	}

	svc.stopExistingProcess(ctx.TargetPath, ctx.TaskID)

	if err := utils.MoveFile(ctx.FilePath, ctx.TargetPath); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to move file: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}
	svc.log(ctx.TaskID, "INFO", "File deployed successfully")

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

	svc.log(ctx.TaskID, "INFO", "Deployment completed successfully")
	svc.updateDeployStatus(historyID, "success")
	return nil
}
