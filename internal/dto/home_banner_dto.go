package dto

import (
	"time"

	"mis-content-service/internal/model"
)

const (
	BannerImageDir   = "/images/home-banner/"
	BannerDefaultImage = "/images/banner-ketentuan-data.jpg"
	laravelDateTime  = "2006-01-02 15:04:05"
)

var jakarta, _ = time.LoadLocation("Asia/Jakarta")

func fmtTime(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.In(jakarta).Format(laravelDateTime)
	return &s
}

type HomeBannerRequest struct {
	Title            string  `form:"title"`
	Description      string  `form:"description"`
	ButtonLabel      *string `form:"button_label"`
	DocumentURL      *string `form:"document_url"`
	IsActive         *int16  `form:"is_active"`
	RemoveBackground *int16  `form:"remove_background"`
}

type HomeBannerResponse struct {
	ID                 uint64  `json:"id"`
	Title              string  `json:"title"`
	Description        string  `json:"description"`
	ButtonLabel        *string `json:"button_label"`
	DocumentURL        *string `json:"document_url"`
	BackgroundImage    *string `json:"background_image"`
	IsActive           int16   `json:"is_active"`
	CreatedBy          *string `json:"created_by"`
	UpdatedBy          *string `json:"updated_by"`
	CreatedAt          *string `json:"created_at"`
	UpdatedAt          *string `json:"updated_at"`
	BackgroundImageURL string  `json:"background_image_url"`
}

type DefaultBannerResponse struct {
	Title              string `json:"title"`
	Description        string `json:"description"`
	ButtonLabel        string `json:"button_label"`
	DocumentURL        string `json:"document_url"`
	BackgroundImageURL string `json:"background_image_url"`
}

var DefaultBanner = DefaultBannerResponse{
	Title:              "Ketentuan Penyediaan Data\nPerusahaan",
	Description:        "Seluruh proses permintaan, penyediaan, dan pertukaran data wajib mengikuti Surat Edaran Nomor 65/SE. Silakan pelajari panduan sebelum mengajukan permintaan data.",
	ButtonLabel:        "Download Dokumen",
	DocumentURL:        "https://drive.google.com/file/d/1aXgoI3ctIhMr8dWQXSlLBw01uD85gg3T/view",
	BackgroundImageURL: BannerDefaultImage,
}

func NewHomeBannerResponse(m model.HomeBanner) HomeBannerResponse {
	url := BannerDefaultImage
	if m.BackgroundImage != nil && *m.BackgroundImage != "" {
		url = BannerImageDir + *m.BackgroundImage
	}
	return HomeBannerResponse{
		ID:                 m.ID,
		Title:              m.Title,
		Description:        m.Description,
		ButtonLabel:        m.ButtonLabel,
		DocumentURL:        m.DocumentURL,
		BackgroundImage:    m.BackgroundImage,
		IsActive:           m.IsActive,
		CreatedBy:          m.CreatedBy,
		UpdatedBy:          m.UpdatedBy,
		CreatedAt:          fmtTime(m.CreatedAt),
		UpdatedAt:          fmtTime(m.UpdatedAt),
		BackgroundImageURL: url,
	}
}