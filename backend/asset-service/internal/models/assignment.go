package models

import (
	"time"

	"github.com/google/uuid"
)

type Assignment struct {
	ID           uuid.UUID  `db:"id"`
	AssetID      uuid.UUID  `db:"asset_id"`
	EmployeeID   uuid.UUID  `db:"employee_id"`
	AssignedDate time.Time  `db:"assigned_date"`
	ReturnedDate *time.Time `db:"actual_return_date"`
}

func NewAssignment(assetID, empID uuid.UUID) *Assignment {
	return &Assignment{
		ID:           uuid.New(),
		AssetID:      assetID,
		EmployeeID:   empID,
		AssignedDate: time.Now().UTC(),
	}
}
