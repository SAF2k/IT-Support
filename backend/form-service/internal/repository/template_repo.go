package repository

import (
	"github.com/saf2k/it-exit-form/backend/form-service/internal/models"
	"gorm.io/gorm"
)

type TemplateRepo struct {
	db *gorm.DB
}

func NewTemplateRepo(db *gorm.DB) *TemplateRepo {
	return &TemplateRepo{db}
}

func (r *TemplateRepo) Create(t models.Template) error {
	return r.db.Create(&t).Error
}

func (r *TemplateRepo) List() ([]models.Template, error) {
	var out []models.Template
	return out, r.db.Preload("Fields").Find(&out).Error
}

func (r *TemplateRepo) GetByID(id string) (models.Template, error) {
	var t models.Template
	err := r.db.Preload("Fields").
		Where("id = ?", id).
		First(&t).Error
	return t, err
}
