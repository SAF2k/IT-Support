package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/models"
)

type AssignmentRepo struct {
	db *sqlx.DB
}

func NewAssignmentRepo(db *sqlx.DB) *AssignmentRepo {
	return &AssignmentRepo{db: db}
}

func (r *AssignmentRepo) Create(a *models.Assignment) error {
	_, err := r.db.NamedExec(
		`INSERT INTO asset_assignments 
         (id,asset_id,employee_id,assigned_date) 
         VALUES (:id,:asset_id,:employee_id,:assigned_date)`, a)
	return err
}
