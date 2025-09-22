package main

import (
	"fmt"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/saf2k/it-exit-form/backend/auth-service/internal/config"
	"github.com/saf2k/it-exit-form/backend/auth-service/internal/db"
	"github.com/saf2k/it-exit-form/backend/auth-service/internal/handlers"
)

func main() {
	cfg := config.Load()
	dbConn := db.NewPostgres(cfg)

	r := gin.Default()

	// Enable CORS for Next.js frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://192.168.2.106:3000", // add this line
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	authHandler := handlers.NewAuthHandler(dbConn, cfg)
	api := r.Group("/api/v1")
	api.POST("/register", authHandler.Register)
	api.POST("/login", authHandler.Login)

	addr := fmt.Sprintf(":%d", cfg.Port)
	r.Run(addr)
}
