package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/noxtag/post-service/internal/api"
	"github.com/noxtag/post-service/internal/config"
	"github.com/noxtag/post-service/internal/db"
	"github.com/noxtag/post-service/internal/repository"
	"github.com/noxtag/post-service/internal/service"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Noxtag Post Service API
// @version 1.0
// @description A production-grade microservice for managing posts with features like text content, images, polls, upvotes/downvotes, and categorization by tags.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.noxtag.com/support
// @contact.email support@noxtag.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT token.
func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	database, err := db.NewDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run database migrations
	migrationsPath := filepath.Join("internal", "db", "migrations")
	if err := db.RunMigrations(database, migrationsPath); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// Create repositories
	postRepo := repository.NewPostRepository(database)
	tagRepo := repository.NewTagRepository(database)

	// Create services
	postService := service.NewPostService(postRepo, tagRepo)
	tagService := service.NewTagService(tagRepo)

	// Create API handlers
	postHandler := api.NewPostHandler(postService)
	tagHandler := api.NewTagHandler(tagService)

	// Create middleware
	var authMiddleware gin.HandlerFunc
	
	// Check if we're in test mode
	useTestAuth := os.Getenv("USE_TEST_AUTH") == "true"
	if useTestAuth {
		log.Println("WARNING: Using test authentication middleware. This should not be used in production!")
		authMiddleware = api.TestAuthMiddleware()
	} else {
		// Use JWT authentication in production
		if cfg.Auth.JWTSecret == "" {
			log.Fatal("JWT secret is required for authentication")
		}
		authMiddleware = api.JWTAuthMiddleware(cfg.Auth.JWTSecret)
	}

	// Similarly, use optional JWT auth or test auth for endpoints that don't require authentication but use it if present
	var optionalAuthMiddleware gin.HandlerFunc
	if useTestAuth {
		optionalAuthMiddleware = api.TestAuthMiddleware()
	} else {
		optionalAuthMiddleware = api.OptionalJWTAuthMiddleware(cfg.Auth.JWTSecret)
	}

	// Set up router
	router := gin.Default()
	router.Use(api.RequestLogger())
	router.Use(api.CORSMiddleware())

	// Add health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Set up API routes
	v1 := router.Group("/api/v1")
	{
		postHandler.RegisterRoutes(v1, authMiddleware, optionalAuthMiddleware)
		tagHandler.RegisterRoutes(v1, authMiddleware)
	}

	// Set up Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Create uploads directory if storage type is local
	if cfg.Storage.Type == "local" {
		if err := os.MkdirAll(cfg.Storage.Path, 0755); err != nil {
			log.Fatalf("Failed to create uploads directory: %v", err)
		}
	}

	// Start server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start the server in a goroutine
	go func() {
		log.Printf("Server listening on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Create a deadline to wait for
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shut down the server
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
