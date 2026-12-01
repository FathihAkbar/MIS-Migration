package repository

import (
	"mis-content-service/internal/model"

	"gorm.io/gorm"
)

type AnnouncementRepository interface {
	FindActive() ([]model.Announcement, error)
	FindAll() ([]model.Announcement, error)
	FindByID(id uint64) (*model.Announcement, error)
	Create(announcement *model.Announcement) error
	Update(announcement *model.Announcement) error
	Delete(announcement *model.Announcement) error
}

type announcementRepository struct {
	db *gorm.DB
}

func NewAnnouncementRepository(db *gorm.DB) AnnouncementRepository {
	return &announcementRepository{db: db}
}

func (r *announcementRepository) FindActive() ([]model.Announcement, error) {
	var announcements []model.Announcement
	err := r.db.Where("is_active = ?", 1).
		Order("sort_order ASC, published_at DESC, id DESC").
		Find(&announcements).Error
	return announcements, err
}

func (r *announcementRepository) FindAll() ([]model.Announcement, error) {
	var announcements []model.Announcement
	err := r.db.Order("sort_order ASC, published_at DESC, id DESC").
		Find(&announcements).Error
	return announcements, err
}

func (r *announcementRepository) FindByID(id uint64) (*model.Announcement, error) {
	var announcement model.Announcement
	err := r.db.First(&announcement, id).Error
	if err != nil {
		return nil, err
	}
	return &announcement, nil
}

func (r *announcementRepository) Create(announcement *model.Announcement) error {
	return r.db.Create(announcement).Error
}

func (r *announcementRepository) Update(announcement *model.Announcement) error {
	return r.db.Save(announcement).Error
}

func (r *announcementRepository) Delete(announcement *model.Announcement) error {
	return r.db.Delete(announcement).Error
}