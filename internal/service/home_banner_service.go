package service

import (
	"context"
	"mime/multipart"
	"mis-content-service/internal/dto"
	"mis-content-service/internal/model"
	"mis-content-service/internal/repository"
	"mis-content-service/pkg/storage"
	"time"

	"gorm.io/gorm"
)

type SaveBannerInput struct {
	Title            string
	Description      string
	ButtonLabel      *string
	DocumentURL      *string
	IsActive         int16
	RemoveBackground bool
	Image            *multipart.FileHeader
	UserNIK          *string
}

type HomeBannerService interface {
	GetActive(ctx context.Context) (any, error)
	GetAll(ctx context.Context) ([]dto.HomeBannerResponse, error)
	GetByID(ctx context.Context, id uint64) (*dto.HomeBannerResponse, error)
	Save(ctx context.Context, in SaveBannerInput, id *uint64) (*dto.HomeBannerResponse, error)
	Activate(ctx context.Context, id uint64, userNIK *string) error
	Delete(ctx context.Context, id uint64) error
}

type homeBannerService struct {
	db        *gorm.DB
	repo      repository.HomeBannerRepository
	uploadDir string
}

func NewHomeBannerService(repo repository.HomeBannerRepository, db *gorm.DB, uploadDir string) HomeBannerService {
	return &homeBannerService{repo: repo, db: db, uploadDir: uploadDir}
}

const defaultButtonLabel = "Download Dokumen"

func (s *homeBannerService) GetActive(ctx context.Context) (any, error) {
	banner, err := s.repo.FindActive(ctx)
	if err != nil || banner == nil {
		return dto.DefaultBanner, nil
	}
	resp := dto.NewHomeBannerResponse(*banner)
	return resp, nil
}

func (s *homeBannerService) GetAll(ctx context.Context) ([]dto.HomeBannerResponse, error) {
	banners, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.HomeBannerResponse, 0)
	for _, b := range banners {
		out = append(out, dto.NewHomeBannerResponse(b))
	}
	return out, nil
}

func (s *homeBannerService) GetByID(ctx context.Context, id uint64) (*dto.HomeBannerResponse, error) {
	banner, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := dto.NewHomeBannerResponse(*banner)
	return &resp, nil
}

func (s *homeBannerService) Save(ctx context.Context, in SaveBannerInput, id *uint64) (*dto.HomeBannerResponse, error) {
	banner := &model.HomeBanner{}
	if id != nil {
		found, err := s.repo.FindByID(ctx, *id)
		if err != nil {
			return nil, err
		}
		banner = found
	}

	oldImage := banner.BackgroundImage

	label := defaultButtonLabel
	if in.ButtonLabel != nil && *in.ButtonLabel != "" {
		label = *in.ButtonLabel
	}

	banner.Title = in.Title
	banner.Description = in.Description
	banner.ButtonLabel = &label
	banner.DocumentURL = in.DocumentURL
	banner.IsActive = in.IsActive

	if id != nil {
		banner.UpdatedBy = in.UserNIK
	} else {
		banner.CreatedBy = in.UserNIK
	}

	// Handle file upload
	var newImage *string
	if in.Image != nil {
		name, err := storage.SaveFile(in.Image, s.uploadDir)
		if err != nil {
			return nil, err
		}
		newImage = &name
		banner.BackgroundImage = newImage
	} else if in.RemoveBackground {
		banner.BackgroundImage = nil
	}

	// Transaksi
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r := s.repo.WithTx(tx)
		if banner.IsActive == 1 {
			exceptID := uint64(0)
			if id != nil {
				exceptID = *id
			}
			if err := r.DeactivateOthers(ctx, exceptID); err != nil {
				return err
			}
		}
		return r.Save(ctx, banner)
	})

	if err != nil {
		if newImage != nil {
			storage.DeleteFile(s.uploadDir, *newImage)
		}
		return nil, err
	}

	// Hapus file lama kalau diganti
	if oldImage != nil && (banner.BackgroundImage == nil || *oldImage != *banner.BackgroundImage) {
		storage.DeleteFile(s.uploadDir, *oldImage)
	}

	resp := dto.NewHomeBannerResponse(*banner)
	return &resp, nil
}

func (s *homeBannerService) Activate(ctx context.Context, id uint64, userNIK *string) error {
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r := s.repo.WithTx(tx)
		if err := r.DeactivateOthers(ctx, id); err != nil {
			return err
		}
		fields := map[string]any{
			"is_active":  1,
			"updated_by": userNIK,
			"updated_at": time.Now(),
		}
		return tx.Model(&model.HomeBanner{}).Where("id = ?", id).Updates(fields).Error
	})
}

func (s *homeBannerService) Delete(ctx context.Context, id uint64) error {
	banner, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	oldImage := ""
	if banner.BackgroundImage != nil {
		oldImage = *banner.BackgroundImage
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	storage.DeleteFile(s.uploadDir, oldImage)
	return nil
}