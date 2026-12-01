package router

import (
	"mis-content-service/internal/handler"
	"mis-content-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(
	bannerHandler *handler.HomeBannerHandler,
	announcementHandler *handler.AnnouncementHandler,
) *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	v1.Use(middleware.SSO())

	// Home Banner routes
	banner := v1.Group("/home-banner")
	{
		banner.POST("", bannerHandler.GetActive)
		banner.POST("/list-all", bannerHandler.GetAll)
		banner.POST("/create", bannerHandler.Create)
		banner.POST("/:id", bannerHandler.GetByID)
		banner.POST("/:id/edit", bannerHandler.Update)
		banner.POST("/:id/activate", bannerHandler.Activate)
		banner.POST("/:id/destroy", bannerHandler.Delete)
	}

	// Announcement routes
	announcement := v1.Group("/announcement")
	{
		announcement.POST("", announcementHandler.GetActive)
		announcement.POST("/list-all", announcementHandler.GetAll)
		announcement.POST("/create", announcementHandler.Create)
		announcement.POST("/:id", announcementHandler.GetByID)
		announcement.POST("/:id/edit", announcementHandler.Update)
		announcement.POST("/:id/destroy", announcementHandler.Delete)
	}

	return r
}