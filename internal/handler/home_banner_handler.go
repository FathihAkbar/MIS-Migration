package handler

import (
	"mis-content-service/internal/dto"
	"mis-content-service/internal/service"
	"mis-content-service/pkg/apperror"
	"mis-content-service/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type HomeBannerHandler struct {
	service   service.HomeBannerService
	uploadDir string
}

func NewHomeBannerHandler(s service.HomeBannerService, uploadDir string) *HomeBannerHandler {
	return &HomeBannerHandler{service: s, uploadDir: uploadDir}
}

func (h *HomeBannerHandler) GetActive(c *gin.Context) {
	data, err := h.service.GetActive()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *HomeBannerHandler) GetAll(c *gin.Context) {
	data, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *HomeBannerHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, "ID tidak valid"))
		return
	}

	data, err := h.service.GetByID(id)
	if err == apperror.ErrNotFound {
		c.JSON(http.StatusNotFound, response.Error(404, err.Error()))
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *HomeBannerHandler) Create(c *gin.Context) {
	var req dto.HomeBannerRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, err.Error()))
		return
	}

	file, _ := c.FormFile("background_image")
	nik := c.GetString("nik")

	data, err := h.service.Create(req, file, h.uploadDir, nik)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *HomeBannerHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, "ID tidak valid"))
		return
	}

	var req dto.HomeBannerRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, err.Error()))
		return
	}

	file, _ := c.FormFile("background_image")
	nik := c.GetString("nik")

	data, err := h.service.Update(id, req, file, h.uploadDir, nik)
	if err == apperror.ErrNotFound {
		c.JSON(http.StatusNotFound, response.Error(404, err.Error()))
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *HomeBannerHandler) Activate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, "ID tidak valid"))
		return
	}

	nik := c.GetString("nik")
	isActive := uint8(1)
	req := dto.HomeBannerRequest{}

	// Ambil data existing dulu
	existing, err := h.service.GetByID(id)
	if err == apperror.ErrNotFound {
		c.JSON(http.StatusNotFound, response.Error(404, err.Error()))
		return
	}

	req.Title = existing.Title
	req.Description = existing.Description
	req.ButtonLabel = existing.ButtonLabel
	req.DocumentURL = existing.DocumentURL
	req.IsActive = &isActive

	data, err := h.service.Update(id, req, nil, h.uploadDir, nik)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *HomeBannerHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, "ID tidak valid"))
		return
	}

	if err := h.service.Delete(id, h.uploadDir); err == apperror.ErrNotFound {
		c.JSON(http.StatusNotFound, response.Error(404, err.Error()))
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success("Banner berhasil dihapus"))
}