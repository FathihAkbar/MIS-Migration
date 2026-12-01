package main

import (
	"log"
	"mis-content-service/internal/config"
	"mis-content-service/internal/database"
	"mis-content-service/internal/handler"
	"mis-content-service/internal/repository"
	"mis-content-service/internal/router"
	"mis-content-service/internal/service"
)

func main() {
	// Load config
	cfg := config.Load()

	// Connect database
	db := database.Connect(cfg)

	// Repository
	bannerRepo := repository.NewHomeBannerRepository(db)
	announcementRepo := repository.NewAnnouncementRepository(db)

	// Service
	bannerService := service.NewHomeBannerService(bannerRepo, db)
	announcementService := service.NewAnnouncementService(announcementRepo)

	// Handler
	bannerHandler := handler.NewHomeBannerHandler(bannerService, cfg.UploadDir)
	announcementHandler := handler.NewAnnouncementHandler(announcementService)

	// Router
	r := router.Setup(bannerHandler, announcementHandler)

	// Run server
	log.Println("Server running on port", cfg.AppPort)
	r.Run(":" + cfg.AppPort)
}