package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	EmployeeID      string     `gorm:"column:employee_id" json:"employee_id"`
	Email           string     `gorm:"column:email" json:"email"`
	PasswordHash    string     `gorm:"column:password_hash" json:"-"`
	FirstName       string     `gorm:"column:first_name" json:"first_name"`
	LastName        string     `gorm:"column:last_name" json:"last_name"`
	Role            string     `gorm:"column:role" json:"role"`
	Status          string     `gorm:"column:status" json:"status"`
	HireDate        *time.Time `gorm:"column:hire_date" json:"hire_date"`
	TerminationDate *time.Time `gorm:"column:termination_date" json:"termination_date,omitempty"`
	ManagerID       *uuid.UUID `gorm:"column:manager_id;type:uuid" json:"manager_id,omitempty"`
	DepartmentID    *uuid.UUID `gorm:"column:department_id;type:uuid" json:"department_id,omitempty"`
	CreatedAt       time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at" json:"updated_at"`
}
