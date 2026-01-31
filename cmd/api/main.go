package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	httpApi "github.com/tuusuario/segundo-cerebro/internal/adapters/handlers/http"
	"github.com/tuusuario/segundo-cerebro/internal/adapters/middleware"
	"github.com/tuusuario/segundo-cerebro/internal/adapters/repositories/postgresql"
	"github.com/tuusuario/segundo-cerebro/internal/adapters/services"
	"github.com/tuusuario/segundo-cerebro/internal/infrastructure/config"
	"github.com/tuusuario/segundo-cerebro/internal/infrastructure/database"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Connect to database
	dbConn, err := database.NewPostgresConnection(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	log.Println("✅ Connected to PostgreSQL database")

	// Initialize repositories
	//userRepo := postgresql.NewUserRepository(dbConn.GetDB())
	taskRepo := postgresql.NewTaskRepository(dbConn.GetDB())

	// Initialize services
	taskService := services.NewTaskService(taskRepo)

	// Initialize handlers
	taskHandler := httpApi.NewTaskHandler(taskService)

	// Setup router
	router := setupRouter(cfg, taskHandler)

	// Create HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("🚀 Server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	// Give outstanding requests 5 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("✅ Server exited properly")
}

func setupRouter(cfg *config.Config, taskHandler *httpApi.TaskHandler) *gin.Engine {
	// Set Gin mode
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware(&cfg.CORS))
	router.Use(middleware.RequestIDMiddleware())

	// Health check endpoint (no auth required)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes (no auth required)
		// public := v1.Group("/")
		// {
			// Auth routes would go here
			// public.POST("/auth/register", authHandler.Register)
			// public.POST("/auth/login", authHandler.Login)
		// }

		// Protected routes (auth required)
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(&cfg.JWT))
		{
			// Task routes
			tasks := protected.Group("/tasks")
			{
				tasks.POST("", taskHandler.CreateTask)
				tasks.GET("", taskHandler.GetUserTasks)
				tasks.GET("/stats", taskHandler.GetTaskStats)
				tasks.GET("/:id", taskHandler.GetTask)
				tasks.PUT("/:id", taskHandler.UpdateTask)
				tasks.DELETE("/:id", taskHandler.DeleteTask)
			}

			// Project routes would go here
			// projects := protected.Group("/projects")
			
			// Workspace routes would go here
			// workspaces := protected.Group("/workspaces")
			
			// Transaction routes would go here
			// transactions := protected.Group("/transactions")
			
			// Note routes would go here
			// notes := protected.Group("/notes")
		}
	}

	return router
}
