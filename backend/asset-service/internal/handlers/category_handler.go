package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/repository"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/services"
)

type Handler struct {
	catSvc *services.CategoryService
	astSvc *services.AssetService
	asnSvc *services.AssignmentService
}

func NewHandler(dbConn *sqlx.DB) *Handler {
	catRepo := repository.NewCategoryRepo(dbConn)
	astRepo := repository.NewAssetRepo(dbConn)
	asnRepo := repository.NewAssignmentRepo(dbConn)

	return &Handler{
		catSvc: services.NewCategoryService(catRepo),
		astSvc: services.NewAssetService(astRepo),
		asnSvc: services.NewAssignmentService(asnRepo),
	}
}

type createCategoryReq struct {
	Name string `json:"name" binding:"required"`
}

func (h *Handler) CreateCategory(c *gin.Context) {
	var req createCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cat, err := h.catSvc.Create(req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, cat)
}

func (h *Handler) ListCategories(c *gin.Context) {
	cats, err := h.catSvc.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cats)
}
