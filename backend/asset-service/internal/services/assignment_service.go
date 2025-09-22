package services

import (
	"github.com/google/uuid"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/models"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/repository"
)

type AssignmentService struct {
	repo *repository.AssignmentRepo
}

func NewAssignmentService(r *repository.AssignmentRepo) *AssignmentService {
	return &AssignmentService{repo: r}
}

func (s *AssignmentService) Assign(assetID, empID string) (*models.Assignment, error) {
	aID, _ := uuid.Parse(assetID)
	eID, _ := uuid.Parse(empID)
	a := models.NewAssignment(aID, eID)
	return a, s.repo.Create(a)
}
