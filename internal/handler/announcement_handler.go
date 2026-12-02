package handler

import (
	"errors"
	"mis-content-service/internal/dto"
	"mis-content-service/internal/service"
	"mis-content-service/pkg/apperror"
	"mis-content-service/pkg/response"
	"mis-content-service/pkg/validator"

	"github.com/gin-gonic/gin"
)

type AnnouncementHandler struct {
	svc service.AnnouncementService
}

func NewAnnouncementHandler(s service.AnnouncementService) *AnnouncementHandler {
	return &AnnouncementHandler{svc: s}
}

func (h *AnnouncementHandler) GetActive(c *gin.Context) {
	data, err := h.svc.GetActive(c.Request.Context())
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *AnnouncementHandler) GetAll(c *gin.Context) {
	data, err := h.svc.GetAll(c.Request.Context())
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *AnnouncementHandler) GetByID(c *gin.Context) {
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

func (h *AnnouncementHandler) Create(c *gin.Context) {
	// Bind JSON ke map dulu untuk validasi manual
	var raw map[string]any
	if err := c.ShouldBindJSON(&raw); err != nil {
		response.ValidationError(c, map[string][]string{
			"error": {err.Error()},
		})
		return
	}

	// Validasi format Laravel
	errs := validator.ValidateAnnouncement(raw)
	if len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}

	// Convert map ke DTO
	req := mapToAnnouncementRequest(raw)

	if err := h.svc.Create(c.Request.Context(), req); err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *AnnouncementHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var raw map[string]any
	if err := c.ShouldBindJSON(&raw); err != nil {
		response.ValidationError(c, map[string][]string{
			"error": {err.Error()},
		})
		return
	}

	errs := validator.ValidateAnnouncement(raw)
	if len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}

	req := mapToAnnouncementRequest(raw)

	if err := h.svc.Update(c.Request.Context(), id, req); err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			response.NotFound(c)
			return
		}
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *AnnouncementHandler) Delete(c *gin.Context) {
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

// Helper: convert map ke AnnouncementRequest
func mapToAnnouncementRequest(raw map[string]any) dto.AnnouncementRequest {
	req := dto.AnnouncementRequest{}

	if v, ok := raw["tag_type"].(string); ok {
		req.TagType = v
	}
	if v, ok := raw["title"].(string); ok {
		req.Title = v
	}
	if v, ok := raw["description"].(string); ok {
		req.Description = v
	}
	if v, ok := raw["published_at"].(string); ok {
		req.PublishedAt = v
	}
	if v, ok := raw["is_active"].(float64); ok {
		isActive := int16(v)
		req.IsActive = &isActive
	}
	if v, ok := raw["sort_order"].(float64); ok {
		sortOrder := int(v)
		req.SortOrder = &sortOrder
	}
	if v, ok := raw["created_by"].(float64); ok {
		createdBy := int64(v)
		req.CreatedBy = &createdBy
	}

	return req
}