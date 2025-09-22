package models

import (
	"time"

	"github.com/google/uuid"
)

type Asset struct {
	ID        uuid.UUID `db:"id"`
	AssetTag  string    `db:"asset_tag"`
	ModelID   uuid.UUID `db:"model_id"`
	Status    string    `db:"status"`
	Condition string    `db:"condition"`
	CreatedAt time.Time `db:"created_at"`
}

func NewAsset(tag string, modelID uuid.UUID) *Asset {
	return &Asset{
		ID:        uuid.New(),
		AssetTag:  tag,
		ModelID:   modelID,
		Status:    "available",
		Condition: "new",
		CreatedAt: time.Now().UTC(),
	}
}
