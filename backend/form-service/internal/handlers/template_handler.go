package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/models"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/services"
)

type TemplateHandler struct {
	svc *services.TemplateService
}

func NewTemplateHandler(svc *services.TemplateService) *TemplateHandler {
	return &TemplateHandler{svc}
}

type createReq struct {
	Name    string                 `json:"name" binding:"required"`
	Version string                 `json:"version" binding:"required"`
	Fields  []models.TemplateField `json:"fields" binding:"required"`
}

func (h *TemplateHandler) CreateTemplate(c *gin.Context) {
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// assign new IDs if fields missing
	for i := range req.Fields {
		if req.Fields[i].ID == "" {
			req.Fields[i].ID = uuid.New().String()
		}
	}
	t, err := h.svc.Create(req.Name, req.Version, req.Fields)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create template"})
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *TemplateHandler) ListTemplates(c *gin.Context) {
	ts, err := h.svc.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list templates"})
		return
	}
	c.JSON(http.StatusOK, ts)
}

func (h *TemplateHandler) GetTemplate(c *gin.Context) {
	id := c.Param("id")
	t, err := h.svc.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
		return
	}
	c.JSON(http.StatusOK, t)
}
