package dto

import (
	"mis-content-service/internal/model"
)

const laravelDate = "2006-01-02"

type AnnouncementRequest struct {
	TagType     string `json:"tag_type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PublishedAt string `json:"published_at"`
	IsActive    *int16 `json:"is_active"`
	SortOrder   *int   `json:"sort_order"`
	CreatedBy   *int64 `json:"created_by"`
}

type AnnouncementResponse struct {
	ID          uint64  `json:"id"`
	TagType     string  `json:"tag_type"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	PublishedAt string  `json:"published_at"`
	IsActive    int16   `json:"is_active"`
	SortOrder   int     `json:"sort_order"`
	CreatedBy   *int64  `json:"created_by"`
	CreatedAt   *string `json:"created_at"`
	UpdatedAt   *string `json:"updated_at"`
}

func NewAnnouncementResponse(m model.Announcement) AnnouncementResponse {
	return AnnouncementResponse{
		ID:          m.ID,
		TagType:     m.TagType,
		Title:       m.Title,
		Description: m.Description,
		PublishedAt: m.PublishedAt.Format(laravelDate),
		IsActive:    m.IsActive,
		SortOrder:   m.SortOrder,
		CreatedBy:   m.CreatedBy,
		CreatedAt:   fmtTime(m.CreatedAt),
		UpdatedAt:   fmtTime(m.UpdatedAt),
	}
}