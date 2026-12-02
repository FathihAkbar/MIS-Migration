package model

import "time"

type Announcement struct {
	ID          uint64    `gorm:"column:id;primaryKey"`
	TagType     string    `gorm:"column:tag_type"`
	Title       string    `gorm:"column:title"`
	Description string    `gorm:"column:description"`
	PublishedAt time.Time `gorm:"column:published_at;type:date"`
	IsActive    int16     `gorm:"column:is_active"`
	SortOrder   int       `gorm:"column:sort_order"`
	CreatedBy   *int64    `gorm:"column:created_by"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Announcement) TableName() string { return "announcements" }