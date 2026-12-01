package dto

type HomeBannerRequest struct {
	Title            string  `form:"title" binding:"required,max=200"`
	Description      string  `form:"description" binding:"required"`
	ButtonLabel      *string `form:"button_label"`
	DocumentURL      *string `form:"document_url"`
	IsActive         *uint8  `form:"is_active"`
	RemoveBackground *uint8  `form:"remove_background"`
}

type HomeBannerResponse struct {
	ID                 *uint64 `json:"id,omitempty"`
	Title              string  `json:"title"`
	Description        string  `json:"description"`
	ButtonLabel        *string `json:"button_label"`
	DocumentURL        *string `json:"document_url"`
	BackgroundImage    *string `json:"background_image,omitempty"`
	IsActive           *uint8  `json:"is_active,omitempty"`
	CreatedBy          *string `json:"created_by,omitempty"`
	UpdatedBy          *string `json:"updated_by,omitempty"`
	CreatedAt          *string `json:"created_at,omitempty"`
	UpdatedAt          *string `json:"updated_at,omitempty"`
	BackgroundImageURL string  `json:"background_image_url"`
}