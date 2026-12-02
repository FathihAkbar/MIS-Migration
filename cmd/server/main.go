package main

import (
	"log"
	"mis-content-service/internal/config"
	"mis-content-service/internal/database"
	"mis-content-service/internal/handler"
	"mis-content-service/internal/repository"
	"mis-content-service/internal/router"
	"mis-content-service/internal/service"
	"mis-content-service/pkg/response"
)

func main() {
	cfg := config.Load()

	response.IsProduction = cfg.AppEnv == "production"

	db := database.Connect(cfg)

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	bannerRepo := repository.NewHomeBannerRepository(db)
	announcementRepo := repository.NewAnnouncementRepository(db)

	bannerService := service.NewHomeBannerService(bannerRepo, db, cfg.UploadDir)
	announcementService := service.NewAnnouncementService(announcementRepo)

	bannerHandler := handler.NewHomeBannerHandler(bannerService)
	announcementHandler := handler.NewAnnouncementHandler(announcementService)

	r := router.Setup(bannerHandler, announcementHandler, cfg.UploadDir)

	log.Println("Server running on port", cfg.AppPort)
	r.Run(":" + cfg.AppPort)
}