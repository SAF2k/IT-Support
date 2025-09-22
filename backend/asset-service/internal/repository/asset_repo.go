package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/saf2k/it-exit-form/backend/asset-service/internal/models"
)

type AssetRepo struct {
	db *sqlx.DB
}

func NewAssetRepo(db *sqlx.DB) *AssetRepo {
	return &AssetRepo{db: db}
}

func (r *AssetRepo) Create(a *models.Asset) error {
	_, err := r.db.NamedExec(
		`INSERT INTO assets (id,asset_tag,model_id,status,condition,created_at)
         VALUES (:id,:asset_tag,:model_id,:status,:condition,:created_at)`, a)
	return err
}

func (r *AssetRepo) List() ([]models.Asset, error) {
	var as []models.Asset
	err := r.db.Select(&as, "SELECT * FROM assets")
	return as, err
}

func (r *AssetRepo) Get(id string) (*models.Asset, error) {
	var a models.Asset
	err := r.db.Get(&a, "SELECT * FROM assets WHERE id=$1", id)
	return &a, err
}
