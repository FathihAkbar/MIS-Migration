package repository

import (
	"context"
	"errors"
	"mis-content-service/internal/model"
	"mis-content-service/pkg/apperror"
	"time"

	"gorm.io/gorm"
)

type HomeBannerRepository interface {
	WithTx(tx *gorm.DB) HomeBannerRepository
	FindActive(ctx context.Context) (*model.HomeBanner, error)
	FindAll(ctx context.Context) ([]model.HomeBanner, error)
	FindByID(ctx context.Context, id uint64) (*model.HomeBanner, error)
	Save(ctx context.Context, m *model.HomeBanner) error
	DeactivateOthers(ctx context.Context, exceptID uint64) error
	Delete(ctx context.Context, id uint64) error
}

type homeBannerRepository struct {
	db *gorm.DB
}

func NewHomeBannerRepository(db *gorm.DB) HomeBannerRepository {
	return &homeBannerRepository{db: db}
}

func (r *homeBannerRepository) WithTx(tx *gorm.DB) HomeBannerRepository {
	return &homeBannerRepository{db: tx}
}

func (r *homeBannerRepository) FindActive(ctx context.Context) (*model.HomeBanner, error) {
	var m model.HomeBanner
	res := r.db.WithContext(ctx).Where("is_active = ?", 1).
		Order("updated_at DESC, id DESC").Limit(1).Find(&m)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, nil
	}
	return &m, nil
}

func (r *homeBannerRepository) FindAll(ctx context.Context) ([]model.HomeBanner, error) {
	out := make([]model.HomeBanner, 0)
	err := r.db.WithContext(ctx).Order("is_active DESC, updated_at DESC, id DESC").Find(&out).Error
	return out, err
}

func (r *homeBannerRepository) FindByID(ctx context.Context, id uint64) (*model.HomeBanner, error) {
	var m model.HomeBanner
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *homeBannerRepository) Save(ctx context.Context, m *model.HomeBanner) error {
	return r.db.WithContext(ctx).Save(m).Error
}

func (r *homeBannerRepository) DeactivateOthers(ctx context.Context, exceptID uint64) error {
	q := r.db.WithContext(ctx).Model(&model.HomeBanner{}).Where("is_active = ?", 1)
	if exceptID > 0 {
		q = q.Where("id <> ?", exceptID)
	}
	return q.Updates(map[string]any{
		"is_active":  0,
		"updated_at": time.Now(),
	}).Error
}

func (r *homeBannerRepository) Delete(ctx context.Context, id uint64) error {
	res := r.db.WithContext(ctx).Delete(&model.HomeBanner{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperror.ErrNotFound
	}
	return nil
}