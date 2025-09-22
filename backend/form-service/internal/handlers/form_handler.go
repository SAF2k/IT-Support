// backend/form-service/internal/handlers/form_handler.go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/models"
	"gorm.io/gorm"
)

type FormHandler struct {
	db *gorm.DB
}

func NewFormHandler(db *gorm.DB) *FormHandler {
	return &FormHandler{db: db}
}

func (h *FormHandler) ListTemplates(c *gin.Context) {
	var templates []models.Template
	if err := h.db.Find(&templates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch templates"})
		return
	}
	c.JSON(http.StatusOK, templates)
}
