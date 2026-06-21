package service

import (
	"fmt"
	"os"
	"path/filepath"

	"go-ops-lite/internal/utils"
)

type StaticDeployStrategy struct{}

func (s *StaticDeployStrategy) Type() string { return "static" }

func (s *StaticDeployStrategy) Execute(ctx *DeployContext, svc *DeployService) error {
	svc.log(ctx.TaskID, "INFO", "Starting static resource deployment...")
	svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Source: %s", ctx.FilePath))

	hash := svc.calculateFileHash(ctx.FilePath)
	svc.log(ctx.TaskID, "INFO", fmt.Sprintf("File hash (SHA256): %s", hash))

	historyID := svc.createDeployRecord(ctx.TaskID, "static", filepath.Base(ctx.TargetPath), hash)

	tmpDir := filepath.Join("tmp", ctx.TaskID)
	defer os.RemoveAll(tmpDir)

	svc.log(ctx.TaskID, "INFO", "Extracting archive...")
	if err := utils.ExtractArchive(ctx.FilePath, tmpDir); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Extract failed: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	if utils.FileExists(ctx.TargetPath) {
		bakPath := ctx.TargetPath + ".bak"
		svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Backing up old directory to: %s", bakPath))
		os.RemoveAll(bakPath)
		if err := os.Rename(ctx.TargetPath, bakPath); err != nil {
			svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Backup failed: %v", err))
			svc.updateDeployStatus(historyID, "failed")
			return err
		}
		svc.updateDeployBackupPath(historyID, bakPath)
		defer os.RemoveAll(bakPath)
	}

	svc.log(ctx.TaskID, "INFO", "Moving new files to target...")
	if err := os.Rename(tmpDir, ctx.TargetPath); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Move failed: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	svc.log(ctx.TaskID, "INFO", "Static resource deployment completed")
	svc.updateDeployStatus(historyID, "success")
	return nil
}
