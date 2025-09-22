package main

import (
	"fmt"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"

	"github.com/saf2k/it-exit-form/backend/asset-service/internal/config"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/db"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/handlers"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/middleware"
)

func main() {
	// Load config
	cfg := config.Load()
	viper.Set("JWT_SECRET", cfg.JWTSecret)

	// Connect to Postgres and auto-migrate
	conn := db.NewPostgres(cfg)

	// Create Gin router with Logger and Recovery
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Enable CORS for your frontend origin
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://192.168.2.106:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Initialize handler with DB connection
	h := handlers.NewHandler(conn)

	// Group asset routes under /api/v1/assets
	api := router.Group("/api/v1/assets")
	api.Use(middleware.AuthRequired())

	// Category endpoints
	api.POST("/categories", h.CreateCategory)
	api.GET("/categories", h.ListCategories)

	// Asset endpoints
	api.POST("/", h.CreateAsset)
	api.GET("/", h.ListAssets)
	api.GET("/:id", h.GetAsset)

	// Assignment endpoints
	api.POST("/:id/assign", h.AssignAsset)
	api.POST("/:id/return", h.ReturnAsset)

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Port)
	router.Run(addr)
}
