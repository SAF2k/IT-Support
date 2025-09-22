package services

import (
	"github.com/saf2k/it-exit-form/backend/form-service/internal/models"
	"gorm.io/gorm"
)

type TemplateRepoInterface interface {
	Create(models.Template) error
	List() ([]models.Template, error)
	GetByID(string) (models.Template, error)
}

type TemplateService struct {
	repo TemplateRepoInterface
	db   *gorm.DB
}

func NewTemplateService(repo TemplateRepoInterface, db *gorm.DB) *TemplateService {
	return &TemplateService{repo: repo, db: db}
}

func (s *TemplateService) Create(name, version string, fields []models.TemplateField) (models.Template, error) {
	t := models.Template{
		Name:    name,
		Version: version,
		Fields:  fields,
	}
	return t, s.repo.Create(t)
}

func (s *TemplateService) List() ([]models.Template, error) {
	return s.repo.List()
}

func (s *TemplateService) Get(id string) (models.Template, error) {
	return s.repo.GetByID(id)
}

func (s *TemplateService) DB() *gorm.DB {
	return s.db
}
