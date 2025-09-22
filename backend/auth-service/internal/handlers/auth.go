package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/saf2k/it-exit-form/backend/auth-service/internal/config"
	"github.com/saf2k/it-exit-form/backend/auth-service/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm" // Import GORM instead of sqlx
)

type AuthHandler struct {
	db  *gorm.DB // Change from *sqlx.DB to *gorm.DB
	cfg *config.Config
}

// Update constructor to accept *gorm.DB
func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	// Use GORM syntax instead of sqlx
	if err := h.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// Generate JWT token (implement this)
	token := "your-jwt-token-here" // Replace with actual JWT generation

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		EmployeeID string    `json:"employee_id" binding:"required"`
		Email      string    `json:"email" binding:"required"`
		Password   string    `json:"password" binding:"required"`
		FirstName  string    `json:"first_name" binding:"required"`
		LastName   string    `json:"last_name" binding:"required"`
		HireDate   time.Time `json:"hire_date" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	user := models.User{
		EmployeeID:   req.EmployeeID,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		HireDate:     &req.HireDate, // Use pointer since model expects *time.Time
		Status:       "active",
		Role:         "user",
	}

	// Use GORM syntax
	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user created successfully",
		"user_id": user.ID,
	})
}
