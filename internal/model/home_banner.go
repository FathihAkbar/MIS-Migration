package model

import "time"

type HomeBanner struct {
	ID              uint64    `gorm:"column:id;primaryKey"`
	Title           string    `gorm:"column:title"`
	Description     string    `gorm:"column:description"`
	ButtonLabel     *string   `gorm:"column:button_label"`
	DocumentURL     *string   `gorm:"column:document_url"`
	BackgroundImage *string   `gorm:"column:background_image"`
	IsActive        int16     `gorm:"column:is_active"`
	CreatedBy       *string   `gorm:"column:created_by"`
	UpdatedBy       *string   `gorm:"column:updated_by"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (HomeBanner) TableName() string { return "home_banners" }