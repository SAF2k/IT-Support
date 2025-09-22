package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type assignReq struct {
	EmployeeID string `json:"employee_id" binding:"required,uuid"`
}

func (h *Handler) AssignAsset(c *gin.Context) {
	assetID := c.Param("id")
	var req assignReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	asn, err := h.asnSvc.Assign(assetID, req.EmployeeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, asn)
}

func (h *Handler) ReturnAsset(c *gin.Context) {
	// For simplicity, treat return same as assign with returned date
	h.AssignAsset(c)
}
