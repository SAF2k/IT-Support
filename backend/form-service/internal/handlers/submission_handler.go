package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/models" // import models
	"github.com/saf2k/it-exit-form/backend/form-service/internal/services"
)

type SubmissionHandler struct {
	svc *services.SubmissionService
}

func NewSubmissionHandler(svc *services.SubmissionService) *SubmissionHandler {
	return &SubmissionHandler{svc}
}

type createSubReq struct {
	TemplateID string `json:"template_id" binding:"required"`
	EmployeeID string `json:"employee_id" binding:"required"`
	Data       string `json:"data" binding:"required"`
}

func (h *SubmissionHandler) CreateSubmission(c *gin.Context) {
	var req createSubReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sub, err := h.svc.Create(req.TemplateID, req.EmployeeID, req.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create submission"})
		return
	}
	c.JSON(http.StatusCreated, sub)
}

func (h *SubmissionHandler) ListSubmissions(c *gin.Context) {
	subs, err := h.svc.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list submissions"})
		return
	}
	c.JSON(http.StatusOK, subs)
}

func (h *SubmissionHandler) CountSubmissions(c *gin.Context) {
	var count int64
	// Use the exposed DB and models.Submission
	if err := h.svc.DB().Model(&models.Submission{}).Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count submissions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *SubmissionHandler) GetSubmission(c *gin.Context) {
	id := c.Param("id")
	sub, err := h.svc.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "submission not found"})
		return
	}
	c.JSON(http.StatusOK, sub)
}
