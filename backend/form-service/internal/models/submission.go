package models

import (
	"github.com/google/uuid"
)

type Submission struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	TemplateID uuid.UUID `json:"template_id" gorm:"type:uuid;not null;index"`
	EmployeeID string    `json:"employee_id"`
	Data       string    `json:"data"`
}
