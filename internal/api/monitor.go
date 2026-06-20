package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go-ops-lite/internal/auth"
	"go-ops-lite/internal/service"
)

type MonitorHandler struct {
	monitorService *service.MonitorService
	jwtManager     *auth.JWTManager
	upgrader       websocket.Upgrader
}

func NewMonitorHandler(monitorService *service.MonitorService, jwtManager *auth.JWTManager) *MonitorHandler {
	return &MonitorHandler{
		monitorService: monitorService,
		jwtManager:     jwtManager,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (h *MonitorHandler) StreamMetrics(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		metrics, err := h.monitorService.CollectMetrics()
		if err != nil {
			conn.WriteJSON(gin.H{"error": err.Error()})
			return
		}
		if err := conn.WriteJSON(metrics); err != nil {
			return
		}
	}
}

func (h *MonitorHandler) StreamMetricsWithAuth(c *gin.Context) {
	tokenString := c.Query("token")
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		return
	}

	_, err := h.jwtManager.ValidateToken(tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		metrics, err := h.monitorService.CollectMetrics()
		if err != nil {
			conn.WriteJSON(gin.H{"error": err.Error()})
			return
		}
		if err := conn.WriteJSON(metrics); err != nil {
			return
		}
	}
}
