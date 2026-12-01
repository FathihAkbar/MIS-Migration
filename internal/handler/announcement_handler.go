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

type AnnouncementHandler struct {
	service service.AnnouncementService
}

func NewAnnouncementHandler(s service.AnnouncementService) *AnnouncementHandler {
	return &AnnouncementHandler{service: s}
}

func (h *AnnouncementHandler) GetActive(c *gin.Context) {
	data, err := h.service.GetActive()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *AnnouncementHandler) GetAll(c *gin.Context) {
	data, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *AnnouncementHandler) GetByID(c *gin.Context) {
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

func (h *AnnouncementHandler) Create(c *gin.Context) {
	var req dto.AnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, err.Error()))
		return
	}

	nik := c.GetString("nik")
	data, err := h.service.Create(req, nik)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

func (h *AnnouncementHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, "ID tidak valid"))
		return
	}

	var req dto.AnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, err.Error()))
		return
	}

	nik := c.GetString("nik")
	data, err := h.service.Update(id, req, nik)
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

func (h *AnnouncementHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error(400, "ID tidak valid"))
		return
	}

	if err := h.service.Delete(id); err == apperror.ErrNotFound {
		c.JSON(http.StatusNotFound, response.Error(404, err.Error()))
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success("Announcement berhasil dihapus"))
}