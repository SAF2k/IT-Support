package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type createAssetReq struct {
	Tag     string `json:"asset_tag" binding:"required"`
	ModelID string `json:"model_id" binding:"required,uuid"`
}

func (h *Handler) CreateAsset(c *gin.Context) {
	var req createAssetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	asset, err := h.astSvc.Create(req.Tag, req.ModelID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, asset)
}

func (h *Handler) ListAssets(c *gin.Context) {
	list, err := h.astSvc.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *Handler) GetAsset(c *gin.Context) {
	id := c.Param("id")
	asset, err := h.astSvc.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, asset)
}
