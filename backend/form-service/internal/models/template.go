package models

import (
	"github.com/google/uuid"
)

type TemplateField struct {
	ID         string    `json:"id" gorm:"column:id;primaryKey"`
	TemplateID uuid.UUID `json:"-" gorm:"column:template_id;type:uuid;index"`
	Label      string    `json:"label"`
	Type       string    `json:"type"`
}

type Template struct {
	ID      uuid.UUID       `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name    string          `json:"name"`
	Version string          `json:"version"`
	Fields  []TemplateField `json:"fields" gorm:"foreignKey:TemplateID;constraint:OnDelete:CASCADE"`
}
