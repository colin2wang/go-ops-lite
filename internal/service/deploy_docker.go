package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"go-ops-lite/internal/utils"
)

type DockerDeployStrategy struct{}

func (s *DockerDeployStrategy) Type() string { return "docker" }

func (s *DockerDeployStrategy) Execute(ctx *DeployContext, svc *DeployService) error {
	svc.log(ctx.TaskID, "INFO", "Starting Docker Compose deployment...")
	svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Source: %s", ctx.FilePath))

	hash := svc.calculateFileHash(ctx.FilePath)
	svc.log(ctx.TaskID, "INFO", fmt.Sprintf("File hash (SHA256): %s", hash))

	historyID := svc.createDeployRecord(ctx.TaskID, "docker", filepath.Base(ctx.TargetPath), hash)

	tmpDir := filepath.Join("tmp", ctx.TaskID)
	defer os.RemoveAll(tmpDir)

	svc.log(ctx.TaskID, "INFO", "Extracting archive...")
	if err := utils.ExtractArchive(ctx.FilePath, tmpDir); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Extract failed: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	if utils.FileExists(ctx.TargetPath) {
		svc.log(ctx.TaskID, "INFO", "Stopping existing containers...")
		stopCmd := fmt.Sprintf("cd %s && docker compose down", ctx.TargetPath)
		cmd := exec.Command("sh", "-c", stopCmd)
		cmd.Run()
	}

	if utils.FileExists(ctx.TargetPath) {
		bakPath := ctx.TargetPath + ".bak"
		svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Backing up old directory to: %s", bakPath))
		os.RemoveAll(bakPath)
		os.Rename(ctx.TargetPath, bakPath)
		svc.updateDeployBackupPath(historyID, bakPath)
		defer os.RemoveAll(bakPath)
	}

	svc.log(ctx.TaskID, "INFO", "Moving new files to target...")
	if err := os.Rename(tmpDir, ctx.TargetPath); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Move failed: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	svc.log(ctx.TaskID, "INFO", "Starting Docker containers...")
	startCmd := fmt.Sprintf("cd %s && docker compose up -d", ctx.TargetPath)
	cmd := exec.Command("sh", "-c", startCmd)
	setProcessGroup(cmd)

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to start containers: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	go svc.streamOutput(ctx.TaskID, stdout)
	go svc.streamOutput(ctx.TaskID, stderr)
	cmd.Wait()

	svc.log(ctx.TaskID, "INFO", "Docker Compose deployment completed")
	svc.updateDeployStatus(historyID, "success")
	return nil
}
