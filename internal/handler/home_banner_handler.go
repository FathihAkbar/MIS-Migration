package handler

import (
	"errors"
	"fmt"
	"mime/multipart"
	"mis-content-service/internal/middleware"
	"mis-content-service/internal/service"
	"mis-content-service/pkg/apperror"
	"mis-content-service/pkg/response"
	"mis-content-service/pkg/validator"
	"strings"

	"github.com/gin-gonic/gin"
)

type HomeBannerHandler struct {
	svc service.HomeBannerService
}

func NewHomeBannerHandler(s service.HomeBannerService) *HomeBannerHandler {
	return &HomeBannerHandler{svc: s}
}

func (h *HomeBannerHandler) GetActive(c *gin.Context) {
	data, err := h.svc.GetActive(c.Request.Context())
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *HomeBannerHandler) GetAll(c *gin.Context) {
	data, err := h.svc.GetAll(c.Request.Context())
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *HomeBannerHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetByID(c.Request.Context(), id)
	if errors.Is(err, apperror.ErrNotFound) {
		response.NotFound(c)
		return
	}
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *HomeBannerHandler) Create(c *gin.Context) {
	// Ambil form data ke map
	raw := formToMap(c)
	file, _ := c.FormFile("background_image")

	// Validasi format Laravel
	errs := validator.ValidateBanner(raw, file)
	if len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}

	nik := c.GetString(middleware.CtxUserNIK)
	in := mapToSaveBannerInput(raw, file, &nik)

	data, err := h.svc.Save(c.Request.Context(), in, nil)
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *HomeBannerHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	raw := formToMap(c)
	file, _ := c.FormFile("background_image")

	errs := validator.ValidateBanner(raw, file)
	if len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}

	nik := c.GetString(middleware.CtxUserNIK)
	in := mapToSaveBannerInput(raw, file, &nik)

	data, err := h.svc.Save(c.Request.Context(), in, &id)
	if errors.Is(err, apperror.ErrNotFound) {
		response.NotFound(c)
		return
	}
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *HomeBannerHandler) Activate(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	nik := c.GetString(middleware.CtxUserNIK)
	if err := h.svc.Activate(c.Request.Context(), id, &nik); err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			response.NotFound(c)
			return
		}
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *HomeBannerHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			response.NotFound(c)
			return
		}
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}

// Helper: ambil semua form field ke map
func formToMap(c *gin.Context) map[string]any {
	raw := map[string]any{}
	if err := c.Request.ParseMultipartForm(32 << 20); err == nil {
		for k, v := range c.Request.MultipartForm.Value {
			if len(v) > 0 {
				raw[k] = v[0]
			}
		}
	}
	return raw
}

// Helper: convert map ke SaveBannerInput
func mapToSaveBannerInput(raw map[string]any, file *multipart.FileHeader, nik *string) service.SaveBannerInput {
	in := service.SaveBannerInput{
		UserNIK: nik,
		Image:   file,
	}

	if v, ok := raw["title"].(string); ok {
		in.Title = strings.TrimSpace(v)
	}
	if v, ok := raw["description"].(string); ok {
		in.Description = strings.TrimSpace(v)
	}
	if v, ok := raw["button_label"].(string); ok {
		s := strings.TrimSpace(v)
		in.ButtonLabel = &s
	}
	if v, ok := raw["document_url"].(string); ok {
		s := strings.TrimSpace(v)
		if s != "" {
			in.DocumentURL = &s
		}
	}
	if v, ok := raw["is_active"].(string); ok {
		if v == "1" {
			in.IsActive = 1
		}
	}
	if v, ok := raw["remove_background"].(string); ok {
		in.RemoveBackground = v == "1"
	}

	return in
}

func parseID(c *gin.Context) (uint64, bool) {
	var id uint64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil || id == 0 {
		response.NotFound(c)
		return 0, false
	}
	return id, true
}