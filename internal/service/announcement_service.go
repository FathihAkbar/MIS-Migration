package service

import (
	"mis-content-service/internal/dto"
	"mis-content-service/internal/model"
	"mis-content-service/internal/repository"
	"mis-content-service/pkg/apperror"
	"time"
)

type AnnouncementService interface {
	GetActive() ([]dto.AnnouncementResponse, error)
	GetAll() ([]dto.AnnouncementResponse, error)
	GetByID(id uint64) (*dto.AnnouncementResponse, error)
	Create(req dto.AnnouncementRequest, nik string) (*dto.AnnouncementResponse, error)
	Update(id uint64, req dto.AnnouncementRequest, nik string) (*dto.AnnouncementResponse, error)
	Delete(id uint64) error
}

type announcementService struct {
	repo repository.AnnouncementRepository
}

func NewAnnouncementService(repo repository.AnnouncementRepository) AnnouncementService {
	return &announcementService{repo: repo}
}

func (s *announcementService) GetActive() ([]dto.AnnouncementResponse, error) {
	announcements, err := s.repo.FindActive()
	if err != nil {
		return nil, err
	}
	return toAnnouncementResponses(announcements), nil
}

func (s *announcementService) GetAll() ([]dto.AnnouncementResponse, error) {
	announcements, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return toAnnouncementResponses(announcements), nil
}

func (s *announcementService) GetByID(id uint64) (*dto.AnnouncementResponse, error) {
	a, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperror.ErrNotFound
	}
	resp := toAnnouncementResponse(a)
	return &resp, nil
}

func (s *announcementService) Create(req dto.AnnouncementRequest, nik string) (*dto.AnnouncementResponse, error) {
	isActive := uint8(1)
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}

	// Parse NIK ke uint64
	var createdBy *uint64
	// Di legacy created_by adalah bigint, kita skip konversi NIK untuk sekarang

	a := &model.Announcement{
		TagType:     req.TagType,
		Title:       req.Title,
		Description: req.Description,
		PublishedAt: req.PublishedAt,
		IsActive:    isActive,
		SortOrder:   sortOrder,
		CreatedBy:   createdBy,
	}

	if err := s.repo.Create(a); err != nil {
		return nil, err
	}

	resp := toAnnouncementResponse(a)
	return &resp, nil
}

func (s *announcementService) Update(id uint64, req dto.AnnouncementRequest, nik string) (*dto.AnnouncementResponse, error) {
	a, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperror.ErrNotFound
	}

	a.TagType = req.TagType
	a.Title = req.Title
	a.Description = req.Description
	a.PublishedAt = req.PublishedAt

	if req.IsActive != nil {
		a.IsActive = *req.IsActive
	}
	if req.SortOrder != nil {
		a.SortOrder = *req.SortOrder
	}

	if err := s.repo.Update(a); err != nil {
		return nil, err
	}

	resp := toAnnouncementResponse(a)
	return &resp, nil
}

func (s *announcementService) Delete(id uint64) error {
	a, err := s.repo.FindByID(id)
	if err != nil {
		return apperror.ErrNotFound
	}
	return s.repo.Delete(a)
}

func toAnnouncementResponse(a *model.Announcement) dto.AnnouncementResponse {
	resp := dto.AnnouncementResponse{
		ID:          a.ID,
		TagType:     a.TagType,
		Title:       a.Title,
		Description: a.Description,
		PublishedAt: a.PublishedAt,
		IsActive:    a.IsActive,
		SortOrder:   a.SortOrder,
		CreatedBy:   a.CreatedBy,
	}

	if a.CreatedAt != nil {
		t := a.CreatedAt.In(time.FixedZone("Asia/Jakarta", 7*60*60)).Format("2006-01-02 15:04:05")
		resp.CreatedAt = &t
	}
	if a.UpdatedAt != nil {
		t := a.UpdatedAt.In(time.FixedZone("Asia/Jakarta", 7*60*60)).Format("2006-01-02 15:04:05")
		resp.UpdatedAt = &t
	}

	return resp
}

func toAnnouncementResponses(list []model.Announcement) []dto.AnnouncementResponse {
	result := make([]dto.AnnouncementResponse, 0)
	for _, a := range list {
		result = append(result, toAnnouncementResponse(&a))
	}
	return result
}