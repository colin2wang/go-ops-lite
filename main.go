package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go-ops-lite/internal/api"
	"go-ops-lite/internal/auth"
	"go-ops-lite/internal/config"
	"go-ops-lite/internal/database"
	"go-ops-lite/internal/service"
)

func main() {
	configPath := "configs/config.yaml"
	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		configPath = envPath
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	jwtSecret := cfg.JWT.Secret
	if jwtSecret == "" {
		jwtSecret, err = auth.GenerateRandomPassword()
		if err != nil {
			log.Fatalf("Failed to generate JWT secret: %v", err)
		}
	}

	adminPassword, err := auth.GenerateRandomPassword()
	if err != nil {
		log.Fatalf("Failed to generate admin password: %v", err)
	}

	fmt.Printf("[INFO] Admin Password: %s\n", adminPassword)
	copyToClipboard(adminPassword)
	fmt.Println("[INFO] Starting OpsLite server...")

	initFileLogger(cfg.Deploy.LogDir)

	db, err := database.New(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	jwtManager := auth.NewJWTManager(jwtSecret, cfg.JWT.ExpireDays)
	rateLimiter := auth.NewRateLimiter(cfg.Security.MaxLoginAttempts, cfg.Security.LockoutMinutes)

	deployService := service.NewDeployService(cfg.Deploy.WorkDir, cfg.Deploy.BackupDir, db)
	deployConfigService := service.NewDeployConfigService(db)
	monitorService := service.NewMonitorService()
	dslService := service.NewDSLService(deployService, db)
	systemService := service.NewSystemService()
	schedulerService := service.NewSchedulerService(db)
	schedulerService.Start()
	defer schedulerService.Stop()

	authHandler := api.NewAuthHandler(adminPassword, jwtManager, rateLimiter)
	deployHandler := api.NewDeployHandler(deployService)
	deployConfigHandler := api.NewDeployConfigHandler(deployConfigService)
	monitorHandler := api.NewMonitorHandler(monitorService, jwtManager)
	dslHandler := api.NewDSLHandler(dslService)
	systemHandler := api.NewSystemHandler(systemService)
	schedulerHandler := api.NewSchedulerHandler(schedulerService)

	router := api.NewRouter(authHandler, deployHandler, deployConfigHandler, monitorHandler, dslHandler, systemHandler, schedulerHandler)
	router.Setup()

	setupStaticFiles(router)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	srv := &http.Server{
		Addr:    addr,
		Handler: router.Handler(),
	}

	go func() {
		fmt.Printf("[INFO] Server running on http://%s\n", addr)
		if runtime.GOOS == "windows" {
			browserAddr := strings.ReplaceAll(addr, "0.0.0.0", "localhost")
			openBrowser("http://" + browserAddr)
		}
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n[INFO] Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[ERROR] Server shutdown error: %v", err)
	}

	fmt.Println("[INFO] Server stopped")
}

func initFileLogger(logDir string) {
	if logDir == "" {
		logDir = "logs"
	}

	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Printf("[WARN] Failed to create log dir: %v", err)
		return
	}

	logFile := filepath.Join(logDir, fmt.Sprintf("opslite_%s.log", time.Now().Format("2006-01-02")))
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("[WARN] Failed to open log file: %v", err)
		return
	}

	multiWriter := io.MultiWriter(os.Stdout, f)
	log.SetOutput(multiWriter)
	log.Printf("[INFO] Log file: %s", logFile)
}

func setupStaticFiles(router *api.Router) {
	serveEmbeddedFiles(router.Engine())

	absPath, err := filepath.Abs("web/dist")
	if err != nil {
		return
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return
	}

	log.Printf("[INFO] Serving web files from: %s", absPath)
	fileServer := http.FileServer(http.Dir(absPath))

	router.Engine().NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		if strings.HasPrefix(path, "/api") {
			c.Status(http.StatusNotFound)
			return
		}

		fullPath := filepath.Join(absPath, path)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			c.Request.URL.Path = "/"
		}

		fileServer.ServeHTTP(c.Writer, c.Request)
	})
}

func copyToClipboard(text string) {
	if runtime.GOOS != "windows" {
		return
	}
	escaped := strings.ReplaceAll(text, "'", "''")
	cmd := exec.Command("powershell", "-command", fmt.Sprintf("Set-Clipboard -Value '%s'", escaped))
	if err := cmd.Run(); err != nil {
		log.Printf("[WARN] Failed to copy password to clipboard: %v", err)
	} else {
		fmt.Println("[INFO] Password copied to clipboard")
	}
}

func openBrowser(url string) {
	if runtime.GOOS != "windows" {
		return
	}
	cmd := exec.Command("cmd", "/c", "start", "msedge", url)
	if err := cmd.Start(); err != nil {
		log.Printf("[WARN] Failed to open Edge browser: %v", err)
	}
}
