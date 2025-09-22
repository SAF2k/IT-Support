package main

import (
	"fmt"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/saf2k/it-exit-form/backend/form-service/internal/config"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/db"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/handlers"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/repository"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/services"
)

func main() {
	cfg := config.Load()
	gormDB := db.NewPostgres(cfg)

	tmplRepo := repository.NewTemplateRepo(gormDB)
	tmplSvc := services.NewTemplateService(tmplRepo, gormDB)
	tmplH := handlers.NewTemplateHandler(tmplSvc)

	subRepo := repository.NewSubmissionRepo(gormDB)
	subSvc := services.NewSubmissionService(subRepo, gormDB)
	subH := handlers.NewSubmissionHandler(subSvc)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://192.168.2.106:3000"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api/v1")
	api.GET("/templates", tmplH.ListTemplates)
	api.GET("/templates/:id", tmplH.GetTemplate)
	api.POST("/templates", tmplH.CreateTemplate)

	api.POST("/submissions", subH.CreateSubmission)
	api.GET("/submissions", subH.ListSubmissions)
	api.GET("/submissions/count", subH.CountSubmissions)
	api.GET("/submissions/:id", subH.GetSubmission)

	addr := fmt.Sprintf(":%d", cfg.Port)
	r.Run(addr)
}
