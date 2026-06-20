package api

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-ops-lite/internal/service"
)

type DeployHandler struct {
	deployService *service.DeployService
}

func NewDeployHandler(deployService *service.DeployService) *DeployHandler {
	return &DeployHandler{deployService: deployService}
}

func (h *DeployHandler) DeployJar(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no file uploaded"})
		return
	}

	targetPath := c.PostForm("target_path")
	startCmd := c.PostForm("start_cmd")
	healthURL := c.PostForm("health_check_url")

	taskID := uuid.New().String()
	savePath := filepath.Join("uploads", taskID, file.Filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	go h.deployService.DeployJar(taskID, savePath, targetPath, startCmd, healthURL)

	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID,
		"message": "deploy started",
	})
}

func (h *DeployHandler) DeployStatic(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no file uploaded"})
		return
	}

	targetPath := c.PostForm("target_path")

	taskID := uuid.New().String()
	savePath := filepath.Join("uploads", taskID, file.Filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	go h.deployService.DeployStatic(taskID, savePath, targetPath)

	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID,
		"message": "deploy started",
	})
}

func (h *DeployHandler) DeployBinary(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no file uploaded"})
		return
	}

	targetPath := c.PostForm("target_path")
	startCmd := c.PostForm("start_cmd")
	stopCmd := c.PostForm("stop_cmd")
	healthURL := c.PostForm("health_check_url")

	taskID := uuid.New().String()
	savePath := filepath.Join("uploads", taskID, file.Filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	go h.deployService.DeployBinary(taskID, savePath, targetPath, startCmd, stopCmd, healthURL)

	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID,
		"message": "deploy started",
	})
}

func (h *DeployHandler) DeployDocker(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no file uploaded"})
		return
	}

	targetPath := c.PostForm("target_path")

	taskID := uuid.New().String()
	savePath := filepath.Join("uploads", taskID, file.Filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	go h.deployService.DeployDocker(taskID, savePath, targetPath)

	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID,
		"message": "deploy started",
	})
}

func (h *DeployHandler) DeployScript(c *gin.Context) {
	file, _ := c.FormFile("file")
	scriptContent := c.PostForm("script_content")
	targetPath := c.PostForm("target_path")

	taskID := uuid.New().String()
	savePath := ""
	if file != nil {
		savePath = filepath.Join("uploads", taskID, file.Filename)
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
			return
		}
	}

	go h.deployService.DeployScript(taskID, savePath, targetPath, scriptContent)

	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID,
		"message": "deploy started",
	})
}

func (h *DeployHandler) Rollback(c *gin.Context) {
	id := c.Param("id")
	if err := h.deployService.Rollback(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "rollback completed"})
}

func (h *DeployHandler) GetHistory(c *gin.Context) {
	history, err := h.deployService.GetDeployHistory()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, history)
}

func (h *DeployHandler) GetHistoryLogs(c *gin.Context) {
	id := c.Param("id")
	logs, err := h.deployService.GetDeployLogs(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, logs)
}

func (h *DeployHandler) StreamLogs(c *gin.Context) {
	taskID := c.Param("task_id")
	h.deployService.SubscribeLogs(taskID, c.Writer, c.Request)
}

type logEntry struct {
	TaskID    string    `json:"task_id"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}
