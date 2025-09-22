package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/models"
)

type CategoryRepo struct {
	db *sqlx.DB
}

func NewCategoryRepo(db *sqlx.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (r *CategoryRepo) Create(c *models.Category) error {
	_, err := r.db.NamedExec(
		`INSERT INTO asset_categories (id,name,created_at) 
         VALUES (:id,:name,:created_at)`, c)
	return err
}

func (r *CategoryRepo) List() ([]models.Category, error) {
	var cats []models.Category
	err := r.db.Select(&cats, "SELECT * FROM asset_categories")
	return cats, err
}
