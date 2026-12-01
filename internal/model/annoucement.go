package model

import "time"

type Announcement struct {
	ID          uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TagType     string     `gorm:"size:10;default:'info'" json:"tag_type"`
	Title       string     `gorm:"size:150;not null" json:"title"`
	Description string     `gorm:"type:text;not null" json:"description"`
	PublishedAt string     `gorm:"type:date;not null" json:"published_at"`
	IsActive    uint8      `gorm:"default:1" json:"is_active"`
	SortOrder   int        `gorm:"default:0" json:"sort_order"`
	CreatedBy   *uint64    `json:"created_by"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}