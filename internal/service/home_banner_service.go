package service

import (
	"mis-content-service/internal/dto"
	"mis-content-service/internal/model"
	"mis-content-service/internal/repository"
	"mis-content-service/pkg/apperror"
	"mis-content-service/pkg/storage"
	"mime/multipart"
	"time"

	"gorm.io/gorm"
)

type HomeBannerService interface {
	GetActive() (*dto.HomeBannerResponse, error)
	GetAll() ([]dto.HomeBannerResponse, error)
	GetByID(id uint64) (*dto.HomeBannerResponse, error)
	Create(req dto.HomeBannerRequest, file *multipart.FileHeader, uploadDir string, nik string) (*dto.HomeBannerResponse, error)
	Update(id uint64, req dto.HomeBannerRequest, file *multipart.FileHeader, uploadDir string, nik string) (*dto.HomeBannerResponse, error)
	Delete(id uint64, uploadDir string) error
}

type homeBannerService struct {
	repo repository.HomeBannerRepository
	db   *gorm.DB
}

func NewHomeBannerService(repo repository.HomeBannerRepository, db *gorm.DB) HomeBannerService {
	return &homeBannerService{repo: repo, db: db}
}

func (s *homeBannerService) GetActive() (*dto.HomeBannerResponse, error) {
	banner, err := s.repo.FindActive()
	if err != nil {
		// Fallback kalau tidak ada banner aktif
		defaultURL := "/images/banner-ketentuan-data.jpg"
		defaultLabel := "Download Dokumen"
		defaultDocURL := "https://drive.google.com/file/d/1aXgoI3ctIhMr8dWQXSlLBw01uD85gg3T/view"
		return &dto.HomeBannerResponse{
			Title:              "Ketentuan Penyediaan Data\nPerusahaan",
			Description:        "Seluruh proses permintaan, penyediaan, dan pertukaran data wajib mengikuti Surat Edaran Nomor 65/SE. Silakan pelajari panduan sebelum mengajukan permintaan data.",
			ButtonLabel:        &defaultLabel,
			DocumentURL:        &defaultDocURL,
			BackgroundImageURL: defaultURL,
		}, nil
	}
	return toHomeBannerResponse(banner), nil
}

func (s *homeBannerService) GetAll() ([]dto.HomeBannerResponse, error) {
	banners, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	result := make([]dto.HomeBannerResponse, 0)
	for _, b := range banners {
		result = append(result, *toHomeBannerResponse(&b))
	}
	return result, nil
}

func (s *homeBannerService) GetByID(id uint64) (*dto.HomeBannerResponse, error) {
	banner, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperror.ErrNotFound
	}
	return toHomeBannerResponse(banner), nil
}

func (s *homeBannerService) Create(req dto.HomeBannerRequest, file *multipart.FileHeader, uploadDir string, nik string) (*dto.HomeBannerResponse, error) {
	defaultLabel := "Download Dokumen"
	banner := &model.HomeBanner{
		Title:       req.Title,
		Description: req.Description,
		ButtonLabel: &defaultLabel,
		DocumentURL: req.DocumentURL,
		IsActive:    0,
		CreatedBy:   &nik,
	}

	if req.ButtonLabel != nil && *req.ButtonLabel != "" {
		banner.ButtonLabel = req.ButtonLabel
	}

	if req.IsActive != nil {
		banner.IsActive = *req.IsActive
	}

	// Handle file upload
	var newFilename string
	if file != nil {
		filename, err := storage.SaveFile(file, uploadDir)
		if err != nil {
			return nil, err
		}
		newFilename = filename
		banner.BackgroundImage = &newFilename
	}

	// Transaksi
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if banner.IsActive == 1 {
			if err := s.repo.DeactivateAll(0); err != nil {
				return err
			}
		}
		return s.repo.Create(banner)
	})

	if err != nil {
		// Rollback: hapus file yang sudah diupload
		if newFilename != "" {
			storage.DeleteFile(uploadDir, newFilename)
		}
		return nil, err
	}

	return toHomeBannerResponse(banner), nil
}

func (s *homeBannerService) Update(id uint64, req dto.HomeBannerRequest, file *multipart.FileHeader, uploadDir string, nik string) (*dto.HomeBannerResponse, error) {
	banner, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperror.ErrNotFound
	}

	oldImage := ""
	if banner.BackgroundImage != nil {
		oldImage = *banner.BackgroundImage
	}

	banner.Title = req.Title
	banner.Description = req.Description
	banner.DocumentURL = req.DocumentURL
	banner.UpdatedBy = &nik

	defaultLabel := "Download Dokumen"
	if req.ButtonLabel != nil && *req.ButtonLabel != "" {
		banner.ButtonLabel = req.ButtonLabel
	} else {
		banner.ButtonLabel = &defaultLabel
	}

	if req.IsActive != nil {
		banner.IsActive = *req.IsActive
	}

	// Handle file upload
	var newFilename string
	if file != nil {
		filename, err := storage.SaveFile(file, uploadDir)
		if err != nil {
			return nil, err
		}
		newFilename = filename
		banner.BackgroundImage = &newFilename
	} else if req.RemoveBackground != nil && *req.RemoveBackground == 1 {
		banner.BackgroundImage = nil
	}

	// Transaksi
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if banner.IsActive == 1 {
			if err := s.repo.DeactivateAll(id); err != nil {
				return err
			}
		}
		return s.repo.Update(banner)
	})

	if err != nil {
		if newFilename != "" {
			storage.DeleteFile(uploadDir, newFilename)
		}
		return nil, err
	}

	// Hapus file lama kalau diganti
	if oldImage != "" && newFilename != "" && oldImage != newFilename {
		storage.DeleteFile(uploadDir, oldImage)
	}

	return toHomeBannerResponse(banner), nil
}

func (s *homeBannerService) Delete(id uint64, uploadDir string) error {
	banner, err := s.repo.FindByID(id)
	if err != nil {
		return apperror.ErrNotFound
	}

	oldImage := ""
	if banner.BackgroundImage != nil {
		oldImage = *banner.BackgroundImage
	}

	if err := s.repo.Delete(banner); err != nil {
		return err
	}

	storage.DeleteFile(uploadDir, oldImage)
	return nil
}

// Helper: convert model ke response DTO
func toHomeBannerResponse(b *model.HomeBanner) *dto.HomeBannerResponse {
	resp := &dto.HomeBannerResponse{
		ID:          &b.ID,
		Title:       b.Title,
		Description: b.Description,
		ButtonLabel: b.ButtonLabel,
		DocumentURL: b.DocumentURL,
		BackgroundImage: b.BackgroundImage,
		IsActive:    &b.IsActive,
		CreatedBy:   b.CreatedBy,
		UpdatedBy:   b.UpdatedBy,
	}

	// Format timestamp
	if b.CreatedAt != nil {
		t := b.CreatedAt.In(time.FixedZone("Asia/Jakarta", 7*60*60)).Format("2006-01-02 15:04:05")
		resp.CreatedAt = &t
	}
	if b.UpdatedAt != nil {
		t := b.UpdatedAt.In(time.FixedZone("Asia/Jakarta", 7*60*60)).Format("2006-01-02 15:04:05")
		resp.UpdatedAt = &t
	}

	// Background image URL
	if b.BackgroundImage == nil || *b.BackgroundImage == "" {
		resp.BackgroundImageURL = "/images/banner-ketentuan-data.jpg"
	} else {
		resp.BackgroundImageURL = "/images/home-banner/" + *b.BackgroundImage
	}

	return resp
}