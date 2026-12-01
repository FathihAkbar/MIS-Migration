package model

import "time"

type HomeBanner struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Title           string     `gorm:"size:200;not null" json:"title"`
	Description     string     `gorm:"type:text;not null" json:"description"`
	ButtonLabel     *string    `gorm:"size:50;default:'Download Dokumen'" json:"button_label"`
	DocumentURL     *string    `gorm:"size:500" json:"document_url"`
	BackgroundImage *string    `gorm:"size:255" json:"background_image"`
	IsActive        uint8      `gorm:"default:0" json:"is_active"`
	CreatedBy       *string    `gorm:"size:50" json:"created_by"`
	UpdatedBy       *string    `gorm:"size:50" json:"updated_by"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}