package services

import (
	"github.com/google/uuid"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/models"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/repository"
)

type AssetService struct {
	repo *repository.AssetRepo
}

func NewAssetService(r *repository.AssetRepo) *AssetService {
	return &AssetService{repo: r}
}

func (s *AssetService) Create(tag string, modelID string) (*models.Asset, error) {
	id, _ := uuid.Parse(modelID)
	a := models.NewAsset(tag, id)
	return a, s.repo.Create(a)
}

func (s *AssetService) List() ([]models.Asset, error) {
	return s.repo.List()
}

func (s *AssetService) Get(id string) (*models.Asset, error) {
	return s.repo.Get(id)
}
