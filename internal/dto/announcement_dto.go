package dto

type AnnouncementRequest struct {
	TagType     string  `json:"tag_type" binding:"required,oneof=penting info update"`
	Title       string  `json:"title" binding:"required,max=150"`
	Description string  `json:"description" binding:"required"`
	PublishedAt string  `json:"published_at" binding:"required"`
	IsActive    *uint8  `json:"is_active"`
	SortOrder   *int    `json:"sort_order"`
}

type AnnouncementResponse struct {
	ID          uint64  `json:"id"`
	TagType     string  `json:"tag_type"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	PublishedAt string  `json:"published_at"`
	IsActive    uint8   `json:"is_active"`
	SortOrder   int     `json:"sort_order"`
	CreatedBy   *uint64 `json:"created_by"`
	CreatedAt   *string `json:"created_at"`
	UpdatedAt   *string `json:"updated_at"`
}