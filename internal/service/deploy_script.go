package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"go-ops-lite/internal/utils"
)

type ScriptDeployStrategy struct{}

func (s *ScriptDeployStrategy) Type() string { return "script" }

func (s *ScriptDeployStrategy) Execute(ctx *DeployContext, svc *DeployService) error {
	svc.log(ctx.TaskID, "INFO", "Starting script deployment...")

	if ctx.FilePath != "" {
		if err := svc.pathSafety.ValidateExecute(ctx.FilePath); err != nil {
			svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Path safety check failed: %v", err))
			return err
		}
	}

	historyID := svc.createDeployRecord(ctx.TaskID, "script", filepath.Base(ctx.TargetPath), "")

	var scriptPath string
	if ctx.FilePath != "" {
		scriptPath = ctx.FilePath
		svc.log(ctx.TaskID, "INFO", fmt.Sprintf("Using script file: %s", ctx.FilePath))
	} else if scriptContent := ctx.Params["script_content"]; scriptContent != "" {
		scriptPath = filepath.Join("tmp", ctx.TaskID+".sh")
		if err := utils.EnsureDir(filepath.Dir(scriptPath)); err != nil {
			svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to create temp dir: %v", err))
			svc.updateDeployStatus(historyID, "failed")
			return err
		}
		if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
			svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to write script: %v", err))
			svc.updateDeployStatus(historyID, "failed")
			return err
		}
		defer os.Remove(scriptPath)
		svc.log(ctx.TaskID, "INFO", "Script content written to temp file")
	} else {
		svc.log(ctx.TaskID, "ERROR", "No script provided")
		svc.updateDeployStatus(historyID, "failed")
		return fmt.Errorf("no script provided")
	}

	svc.log(ctx.TaskID, "INFO", "Executing script...")
	cmd := exec.Command("sh", scriptPath)
	setProcessGroup(cmd)

	if ctx.TargetPath != "" {
		cmd.Dir = ctx.TargetPath
	}

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Failed to execute script: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	go svc.streamOutput(ctx.TaskID, stdout)
	go svc.streamOutput(ctx.TaskID, stderr)

	if err := cmd.Wait(); err != nil {
		svc.log(ctx.TaskID, "ERROR", fmt.Sprintf("Script execution failed: %v", err))
		svc.updateDeployStatus(historyID, "failed")
		return err
	}

	svc.log(ctx.TaskID, "INFO", "Script execution completed")
	svc.updateDeployStatus(historyID, "success")
	return nil
}
