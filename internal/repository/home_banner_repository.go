package repository

import (
	"mis-content-service/internal/model"

	"gorm.io/gorm"
)

type HomeBannerRepository interface {
	FindActive() (*model.HomeBanner, error)
	FindAll() ([]model.HomeBanner, error)
	FindByID(id uint64) (*model.HomeBanner, error)
	Create(banner *model.HomeBanner) error
	Update(banner *model.HomeBanner) error
	DeactivateAll(excludeID uint64) error
	Delete(banner *model.HomeBanner) error
}

type homeBannerRepository struct {
	db *gorm.DB
}

func NewHomeBannerRepository(db *gorm.DB) HomeBannerRepository {
	return &homeBannerRepository{db: db}
}

func (r *homeBannerRepository) FindActive() (*model.HomeBanner, error) {
	var banner model.HomeBanner
	err := r.db.Where("is_active = ?", 1).
		Order("updated_at DESC, id DESC").
		First(&banner).Error
	if err != nil {
		return nil, err
	}
	return &banner, nil
}

func (r *homeBannerRepository) FindAll() ([]model.HomeBanner, error) {
	var banners []model.HomeBanner
	err := r.db.Order("is_active DESC, updated_at DESC, id DESC").
		Find(&banners).Error
	return banners, err
}

func (r *homeBannerRepository) FindByID(id uint64) (*model.HomeBanner, error) {
	var banner model.HomeBanner
	err := r.db.First(&banner, id).Error
	if err != nil {
		return nil, err
	}
	return &banner, nil
}

func (r *homeBannerRepository) Create(banner *model.HomeBanner) error {
	return r.db.Create(banner).Error
}

func (r *homeBannerRepository) Update(banner *model.HomeBanner) error {
	return r.db.Save(banner).Error
}

func (r *homeBannerRepository) DeactivateAll(excludeID uint64) error {
	return r.db.Model(&model.HomeBanner{}).
		Where("is_active = ? AND id != ?", 1, excludeID).
		Update("is_active", 0).Error
}

func (r *homeBannerRepository) Delete(banner *model.HomeBanner) error {
	return r.db.Delete(banner).Error
}