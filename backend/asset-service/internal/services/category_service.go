package services

import (
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/models"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/repository"
)

type CategoryService struct {
	repo *repository.CategoryRepo
}

func NewCategoryService(r *repository.CategoryRepo) *CategoryService {
	return &CategoryService{repo: r}
}

func (s *CategoryService) Create(name string) (*models.Category, error) {
	c := models.NewCategory(name)
	return c, s.repo.Create(c)
}

func (s *CategoryService) List() ([]models.Category, error) {
	return s.repo.List()
}
