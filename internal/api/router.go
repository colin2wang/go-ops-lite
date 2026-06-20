package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Router struct {
	engine           *gin.Engine
	authHandler      *AuthHandler
	deployHandler    *DeployHandler
	monitorHandler   *MonitorHandler
	dslHandler       *DSLHandler
	systemHandler    *SystemHandler
	schedulerHandler *SchedulerHandler
}

func NewRouter(
	authHandler *AuthHandler,
	deployHandler *DeployHandler,
	monitorHandler *MonitorHandler,
	dslHandler *DSLHandler,
	systemHandler *SystemHandler,
	schedulerHandler *SchedulerHandler,
) *Router {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(corsMiddleware())

	return &Router{
		engine:           engine,
		authHandler:      authHandler,
		deployHandler:    deployHandler,
		monitorHandler:   monitorHandler,
		dslHandler:       dslHandler,
		systemHandler:    systemHandler,
		schedulerHandler: schedulerHandler,
	}
}

func (r *Router) Setup() {
	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.engine.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/login", r.authHandler.Login)
		}

		protected := v1.Group("")
		protected.Use(r.authHandler.AuthMiddleware())
		{
			system := protected.Group("/system")
			{
				system.GET("/check", r.systemHandler.Check)
			}

			deploy := protected.Group("/deploy")
			{
				deploy.POST("/jar", r.deployHandler.DeployJar)
				deploy.POST("/static", r.deployHandler.DeployStatic)
				deploy.POST("/rollback/:id", r.deployHandler.Rollback)
				deploy.GET("/history", r.deployHandler.GetHistory)
			}

			dsl := protected.Group("/dsl")
			{
				dsl.GET("/list", r.dslHandler.List)
				dsl.POST("/save", r.dslHandler.Save)
				dsl.POST("/execute/:id", r.dslHandler.Execute)
				dsl.DELETE("/:id", r.dslHandler.Delete)
			}

			scheduler := protected.Group("/scheduler")
			{
				scheduler.GET("/list", r.schedulerHandler.List)
				scheduler.GET("/:id", r.schedulerHandler.Get)
				scheduler.POST("/create", r.schedulerHandler.Create)
				scheduler.PUT("/:id", r.schedulerHandler.Update)
				scheduler.DELETE("/:id", r.schedulerHandler.Delete)
				scheduler.POST("/:id/run", r.schedulerHandler.Run)
			}
		}

		protected.GET("/system/metrics", r.monitorHandler.StreamMetrics)
		protected.GET("/logs/stream/:task_id", r.deployHandler.StreamLogs)
	}
}

func (r *Router) Run(addr string) error {
	return r.engine.Run(addr)
}

func (r *Router) Handler() http.Handler {
	return r.engine
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
