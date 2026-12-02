package repository

import (
	"context"
	"errors"
	"mis-content-service/internal/model"
	"mis-content-service/pkg/apperror"

	"gorm.io/gorm"
)

type AnnouncementRepository interface {
	FindActive(ctx context.Context) ([]model.Announcement, error)
	FindAll(ctx context.Context) ([]model.Announcement, error)
	FindByID(ctx context.Context, id uint64) (*model.Announcement, error)
	Create(ctx context.Context, m *model.Announcement) error
	Update(ctx context.Context, id uint64, fields map[string]any) error
	Delete(ctx context.Context, id uint64) error
}

type announcementRepository struct {
	db *gorm.DB
}

func NewAnnouncementRepository(db *gorm.DB) AnnouncementRepository {
	return &announcementRepository{db: db}
}

const announcementOrder = "sort_order ASC, published_at DESC, id DESC"

func (r *announcementRepository) FindActive(ctx context.Context) ([]model.Announcement, error) {
	out := make([]model.Announcement, 0)
	err := r.db.WithContext(ctx).Where("is_active = ?", 1).Order(announcementOrder).Find(&out).Error
	return out, err
}

func (r *announcementRepository) FindAll(ctx context.Context) ([]model.Announcement, error) {
	out := make([]model.Announcement, 0)
	err := r.db.WithContext(ctx).Order(announcementOrder).Find(&out).Error
	return out, err
}

func (r *announcementRepository) FindByID(ctx context.Context, id uint64) (*model.Announcement, error) {
	var m model.Announcement
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *announcementRepository) Create(ctx context.Context, m *model.Announcement) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *announcementRepository) Update(ctx context.Context, id uint64, fields map[string]any) error {
	res := r.db.WithContext(ctx).Model(&model.Announcement{}).Where("id = ?", id).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *announcementRepository) Delete(ctx context.Context, id uint64) error {
	res := r.db.WithContext(ctx).Delete(&model.Announcement{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperror.ErrNotFound
	}
	return nil
}