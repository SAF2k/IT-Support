package services

import (
	"github.com/google/uuid"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/models"

	"gorm.io/gorm"
)

type SubmissionRepoInterface interface {
	Create(models.Submission) error
	GetByID(string) (models.Submission, error)
	List() ([]models.Submission, error)
}

type SubmissionService struct {
	repo SubmissionRepoInterface
	db   *gorm.DB // add this field
}

func NewSubmissionService(repo SubmissionRepoInterface, db *gorm.DB) *SubmissionService {
	return &SubmissionService{repo, db}
}

func (s *SubmissionService) DB() *gorm.DB {
	return s.db
}

func (s *SubmissionService) Create(templateID, employeeID, data string) (models.Submission, error) {
	sub := models.Submission{
		TemplateID: uuid.MustParse(templateID),
		EmployeeID: employeeID,
		Data:       data,
	}
	return sub, s.repo.Create(sub)
}

func (s *SubmissionService) Get(id string) (models.Submission, error) {
	return s.repo.GetByID(id)
}

// In SubmissionService
func (s *SubmissionService) List() ([]models.Submission, error) {
	return s.repo.List()
}
