package router

import (
	"mis-content-service/internal/handler"
	"mis-content-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(
	bannerHandler *handler.HomeBannerHandler,
	announcementHandler *handler.AnnouncementHandler,
	uploadDir string,
) *gin.Engine {
	r := gin.Default()

	r.Static("/images/home-banner", uploadDir)

	v1 := r.Group("/api/v1")
	v1.Use(middleware.SSO())

	hb := v1.Group("/home-banner")
	{
		hb.POST("", bannerHandler.GetActive)
		hb.POST("/list-all", bannerHandler.GetAll)
		hb.POST("/create", bannerHandler.Create)
		hb.POST("/:id", bannerHandler.GetByID)
		hb.POST("/:id/edit", bannerHandler.Update)
		hb.POST("/:id/activate", bannerHandler.Activate)
		hb.POST("/:id/destroy", bannerHandler.Delete)
	}

	an := v1.Group("/announcement")
	{
		an.POST("", announcementHandler.GetActive)
		an.POST("/list-all", announcementHandler.GetAll)
		an.POST("/create", announcementHandler.Create)
		an.POST("/:id", announcementHandler.GetByID)
		an.POST("/:id/edit", announcementHandler.Update)
		an.POST("/:id/destroy", announcementHandler.Delete)
	}

	return r
}