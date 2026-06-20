package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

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
	fmt.Println("[INFO] Starting OpsLite server...")

	db, err := database.New(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	jwtManager := auth.NewJWTManager(jwtSecret, cfg.JWT.ExpireDays)
	rateLimiter := auth.NewRateLimiter(cfg.Security.MaxLoginAttempts, cfg.Security.LockoutMinutes)

	deployService := service.NewDeployService(cfg.Deploy.WorkDir, cfg.Deploy.BackupDir, db)
	monitorService := service.NewMonitorService()
	dslService := service.NewDSLService(deployService, db)
	systemService := service.NewSystemService()
	schedulerService := service.NewSchedulerService(db)
	schedulerService.Start()
	defer schedulerService.Stop()

	authHandler := api.NewAuthHandler(adminPassword, jwtManager, rateLimiter)
	deployHandler := api.NewDeployHandler(deployService)
	monitorHandler := api.NewMonitorHandler(monitorService)
	dslHandler := api.NewDSLHandler(dslService)
	systemHandler := api.NewSystemHandler(systemService)
	schedulerHandler := api.NewSchedulerHandler(schedulerService)

	router := api.NewRouter(authHandler, deployHandler, monitorHandler, dslHandler, systemHandler, schedulerHandler)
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

func setupStaticFiles(router *api.Router) {
	if serveEmbeddedFiles(router.Handler()) {
		return
	}

	absPath, err := filepath.Abs("web/dist")
	if err != nil {
		log.Printf("[WARN] Failed to get web dist path: %v", err)
		return
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		log.Printf("[WARN] Web dist directory not found at: %s", absPath)
		return
	}

	log.Printf("[INFO] Serving web files from: %s", absPath)
	fileServer := http.FileServer(http.Dir(absPath))

	router.Handler().(*http.ServeMux).HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		if strings.HasPrefix(path, "/api") {
			return
		}

		fullPath := filepath.Join(absPath, path)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			r.URL.Path = "/"
		}

		fileServer.ServeHTTP(w, r)
	})
}
