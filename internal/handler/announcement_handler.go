package handler

import (
	"errors"
	"mis-content-service/internal/dto"
	"mis-content-service/internal/service"
	"mis-content-service/pkg/apperror"
	"mis-content-service/pkg/response"
	"strconv"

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
	var req dto.AnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, map[string][]string{
			"error": {err.Error()},
		})
		return
	}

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

	var req dto.AnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, map[string][]string{
			"error": {err.Error()},
		})
		return
	}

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

func parseID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.NotFound(c)
		return 0, false
	}
	return id, true
}