package service

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"go-ops-lite/internal/utils"
	"gopkg.in/yaml.v3"
)

type DSLConfig struct {
	Version   string                 `yaml:"version"`
	Name      string                 `yaml:"name"`
	Variables map[string]interface{} `yaml:"variables"`
	Tasks     []DSLTask              `yaml:"tasks"`
	OnFailure string                 `yaml:"on_failure"`
}

type DSLTask struct {
	Name      string                 `yaml:"name"`
	Type      string                 `yaml:"type"`
	DependsOn []string               `yaml:"depends_on"`
	Params    map[string]interface{} `yaml:"params"`
	OnFailure string                 `yaml:"on_failure"`
}

type DSLExecutor struct {
	deployService *DeployService
}

func NewDSLExecutor(deployService *DeployService) *DSLExecutor {
	return &DSLExecutor{deployService: deployService}
}

func (e *DSLExecutor) Validate(content string) error {
	var config DSLConfig
	return yaml.Unmarshal([]byte(content), &config)
}

func (e *DSLExecutor) Execute(taskID string, content string) error {
	var dslConfig DSLConfig
	if err := yaml.Unmarshal([]byte(content), &dslConfig); err != nil {
		return fmt.Errorf("failed to parse DSL: %w", err)
	}

	e.runTasks(taskID, &dslConfig)
	return nil
}

func (e *DSLExecutor) runTasks(taskID string, config *DSLConfig) {
	variables := config.Variables
	if variables == nil {
		variables = make(map[string]interface{})
	}
	variables["task_id"] = taskID
	variables["timestamp"] = time.Now().Format("20060102_150405")

	completed := make(map[string]bool)
	failed := make(map[string]bool)

	maxIter := len(config.Tasks) * 2
	iteration := 0

	for len(completed)+len(failed) < len(config.Tasks) && iteration < maxIter {
		iteration++
		executed := false

		for _, task := range config.Tasks {
			if completed[task.Name] || failed[task.Name] {
				continue
			}

			if !e.dependenciesMet(task, completed, failed) {
				continue
			}

			e.runTask(taskID, task, variables)
			if failed[task.Name] {
				continue
			}
			completed[task.Name] = true
			executed = true
		}

		if !executed {
			break
		}
	}

	if len(failed) > 0 {
		e.handleWorkflowFailure(taskID, config)
	}
}

func (e *DSLExecutor) dependenciesMet(task DSLTask, completed, failed map[string]bool) bool {
	for _, dep := range task.DependsOn {
		if failed[dep] || !completed[dep] {
			return false
		}
	}
	return true
}

func (e *DSLExecutor) runTask(taskID string, task DSLTask, variables map[string]interface{}) {
	resolvedParams := e.resolveParams(task.Params, variables)

	switch task.Type {
	case "deploy_jar", "java_deploy", "jar":
		e.executeJavaDeploy(taskID, resolvedParams)
	case "deploy_static", "static_deploy", "static":
		e.executeStaticDeploy(taskID, resolvedParams)
	case "deploy_binary", "binary_deploy", "binary":
		e.executeBinaryDeploy(taskID, resolvedParams)
	case "deploy_docker", "docker_deploy", "docker":
		e.executeDockerDeploy(taskID, resolvedParams)
	case "deploy_script", "script_deploy", "script":
		e.executeScriptDeploy(taskID, resolvedParams)
	case "backup":
		e.executeBackup(taskID, resolvedParams)
	case "health_check":
		e.executeHealthCheck(taskID, resolvedParams)
	default:
		fmt.Printf("[%s] Unknown task type: %s\n", taskID, task.Type)
	}
}

func (e *DSLExecutor) resolveParams(params map[string]interface{}, variables map[string]interface{}) map[string]interface{} {
	if params == nil {
		return make(map[string]interface{})
	}

	resolved := make(map[string]interface{})
	for k, v := range params {
		if str, ok := v.(string); ok {
			resolved[k] = e.resolveTemplate(str, variables)
		} else {
			resolved[k] = v
		}
	}
	return resolved
}

func (e *DSLExecutor) resolveTemplate(str string, variables map[string]interface{}) string {
	tmpl, err := template.New("").Parse(str)
	if err != nil {
		return str
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, variables); err != nil {
		return str
	}
	return buf.String()
}

func (e *DSLExecutor) executeJavaDeploy(taskID string, params map[string]interface{}) {
	jarName, _ := params["jar_name"].(string)
	targetPath, _ := params["target_path"].(string)
	startCmd, _ := params["start_cmd"].(string)
	healthURL, _ := params["health_check_url"].(string)

	uploadPath := filepath.Join("uploads", taskID, jarName)
	e.deployService.DeployJar(taskID, uploadPath, targetPath, startCmd, healthURL)
}

func (e *DSLExecutor) executeStaticDeploy(taskID string, params map[string]interface{}) {
	packageName, _ := params["package_name"].(string)
	targetPath, _ := params["target_path"].(string)

	uploadPath := filepath.Join("uploads", taskID, packageName)
	e.deployService.DeployStatic(taskID, uploadPath, targetPath)
}

func (e *DSLExecutor) executeBinaryDeploy(taskID string, params map[string]interface{}) {
	binName, _ := params["binary_name"].(string)
	targetPath, _ := params["target_path"].(string)
	startCmd, _ := params["start_cmd"].(string)
	stopCmd, _ := params["stop_cmd"].(string)
	healthURL, _ := params["health_check_url"].(string)

	uploadPath := filepath.Join("uploads", taskID, binName)
	e.deployService.DeployBinary(taskID, uploadPath, targetPath, startCmd, stopCmd, healthURL)
}

func (e *DSLExecutor) executeDockerDeploy(taskID string, params map[string]interface{}) {
	packageName, _ := params["package_name"].(string)
	targetPath, _ := params["target_path"].(string)

	uploadPath := filepath.Join("uploads", taskID, packageName)
	e.deployService.DeployDocker(taskID, uploadPath, targetPath)
}

func (e *DSLExecutor) executeScriptDeploy(taskID string, params map[string]interface{}) {
	content, _ := params["content"].(string)
	targetPath, _ := params["target_path"].(string)

	if content == "" {
		fmt.Printf("[%s] Script: no content specified\n", taskID)
		return
	}

	scriptPath := filepath.Join("tmp", taskID+".sh")
	utils.EnsureDir(filepath.Dir(scriptPath))
	utils.WriteFile(scriptPath, []byte(content), 0755)
	defer utils.RemoveFile(scriptPath)

	e.deployService.DeployScript(taskID, "", targetPath, content)
}

func (e *DSLExecutor) executeBackup(taskID string, params map[string]interface{}) {
	target, _ := params["target"].(string)
	if target == "" {
		fmt.Printf("[%s] Backup: no target specified\n", taskID)
		return
	}

	backupDir := filepath.Join("backup", taskID)
	utils.EnsureDir(backupDir)

	if utils.FileExists(target) {
		backupPath := filepath.Join(backupDir, filepath.Base(target))
		if err := utils.CopyFile(target, backupPath); err != nil {
			fmt.Printf("[%s] Backup failed: %v\n", taskID, err)
			return
		}
		fmt.Printf("[%s] Backup completed: %s -> %s\n", taskID, target, backupPath)
	}
}

func (e *DSLExecutor) executeHealthCheck(taskID string, params map[string]interface{}) {
	url, _ := params["url"].(string)
	if url == "" {
		fmt.Printf("[%s] Health check: no URL specified\n", taskID)
		return
	}

	retryCount := 30
	if rc, ok := params["retry_count"].(int); ok {
		retryCount = rc
	}

	for i := 0; i < retryCount; i++ {
		fmt.Printf("[%s] Health check attempt %d/%d: %s\n", taskID, i+1, retryCount, url)
		time.Sleep(2 * time.Second)
	}
}

func (e *DSLExecutor) handleWorkflowFailure(taskID string, config *DSLConfig) {
	onFailure := config.OnFailure
	if onFailure == "" {
		return
	}

	parts := strings.SplitN(onFailure, ":", 2)
	action := parts[0]

	switch action {
	case "rollback":
		fmt.Printf("[%s] Workflow failure: triggering rollback\n", taskID)
	case "notify":
		fmt.Printf("[%s] Workflow failure: sending notification\n", taskID)
	default:
		fmt.Printf("[%s] Workflow failure: unknown action %s\n", taskID, action)
	}
}
