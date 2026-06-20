package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-ops-lite/internal/service"
)

type DSLHandler struct {
	dslService *service.DSLService
}

func NewDSLHandler(dslService *service.DSLService) *DSLHandler {
	return &DSLHandler{dslService: dslService}
}

func (h *DSLHandler) List(c *gin.Context) {
	configs, err := h.dslService.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, configs)
}

func (h *DSLHandler) Save(c *gin.Context) {
	var req struct {
		ID      int64  `json:"id"`
		Name    string `json:"name" binding:"required"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if err := h.dslService.Save(req.ID, req.Name, req.Content); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "saved"})
}

func (h *DSLHandler) Execute(c *gin.Context) {
	id := c.Param("id")
	taskID, err := h.dslService.Execute(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID,
		"message": "execution started",
	})
}

func (h *DSLHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.dslService.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
