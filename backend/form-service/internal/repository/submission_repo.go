package repository

import (
	"github.com/saf2k/it-exit-form/backend/form-service/internal/models"
	"gorm.io/gorm"
)

type SubmissionRepo struct{ db *gorm.DB }

func NewSubmissionRepo(db *gorm.DB) *SubmissionRepo { return &SubmissionRepo{db} }

func (r *SubmissionRepo) Create(s models.Submission) error {
	return r.db.Create(&s).Error
}

func (r *SubmissionRepo) GetByID(id string) (models.Submission, error) {
	var s models.Submission
	return s, r.db.Where("id = ?", id).First(&s).Error
}

func (r *SubmissionRepo) List() ([]models.Submission, error) {
	var out []models.Submission
	return out, r.db.Find(&out).Error
}
