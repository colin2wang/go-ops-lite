package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go-ops-lite/internal/auth"
)

type AuthHandler struct {
	password    string
	jwtManager  *auth.JWTManager
	rateLimiter *auth.RateLimiter
}

func NewAuthHandler(password string, jwtManager *auth.JWTManager, rateLimiter *auth.RateLimiter) *AuthHandler {
	return &AuthHandler{
		password:    password,
		jwtManager:  jwtManager,
		rateLimiter: rateLimiter,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	ip := c.ClientIP()
	if h.rateLimiter.IsLocked(ip) {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "too many failed attempts, please try again later",
		})
		return
	}

	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if req.Password != h.password {
		h.rateLimiter.RecordFailure(ip)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid password"})
		return
	}

	h.rateLimiter.Reset(ip)

	token, err := h.jwtManager.GenerateToken(true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}

func (h *AuthHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if len(tokenString) > 7 && strings.HasPrefix(tokenString, "Bearer ") {
			tokenString = tokenString[7:]
		}
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			c.Abort()
			return
		}

		claims, err := h.jwtManager.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("claims", claims)
		c.Next()
	}
}
