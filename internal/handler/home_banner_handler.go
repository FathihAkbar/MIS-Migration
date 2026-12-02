package handler

import (
	"errors"
	"mis-content-service/internal/dto"
	"mis-content-service/internal/middleware"
	"mis-content-service/internal/service"
	"mis-content-service/pkg/apperror"
	"mis-content-service/pkg/response"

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
	var req dto.HomeBannerRequest
	if err := c.ShouldBind(&req); err != nil {
		response.ValidationError(c, map[string][]string{
			"error": {err.Error()},
		})
		return
	}

	nik := c.GetString(middleware.CtxUserNIK)
	file, _ := c.FormFile("background_image")

	in := service.SaveBannerInput{
		Title:       req.Title,
		Description: req.Description,
		ButtonLabel: req.ButtonLabel,
		DocumentURL: req.DocumentURL,
		IsActive:    0,
		Image:       file,
		UserNIK:     &nik,
	}
	if req.IsActive != nil {
		in.IsActive = *req.IsActive
	}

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

	var req dto.HomeBannerRequest
	if err := c.ShouldBind(&req); err != nil {
		response.ValidationError(c, map[string][]string{
			"error": {err.Error()},
		})
		return
	}

	nik := c.GetString(middleware.CtxUserNIK)
	file, _ := c.FormFile("background_image")

	in := service.SaveBannerInput{
		Title:            req.Title,
		Description:      req.Description,
		ButtonLabel:      req.ButtonLabel,
		DocumentURL:      req.DocumentURL,
		IsActive:         0,
		RemoveBackground: req.RemoveBackground != nil && *req.RemoveBackground == 1,
		Image:            file,
		UserNIK:          &nik,
	}
	if req.IsActive != nil {
		in.IsActive = *req.IsActive
	}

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