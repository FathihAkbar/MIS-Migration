package service

import (
	"context"
	"mis-content-service/internal/dto"
	"mis-content-service/internal/model"
	"mis-content-service/internal/repository"
	"time"
)

type AnnouncementService interface {
	GetActive(ctx context.Context) ([]dto.AnnouncementResponse, error)
	GetAll(ctx context.Context) ([]dto.AnnouncementResponse, error)
	GetByID(ctx context.Context, id uint64) (*dto.AnnouncementResponse, error)
	Create(ctx context.Context, req dto.AnnouncementRequest) error
	Update(ctx context.Context, id uint64, req dto.AnnouncementRequest) error
	Delete(ctx context.Context, id uint64) error
}

type announcementService struct {
	repo repository.AnnouncementRepository
}

func NewAnnouncementService(repo repository.AnnouncementRepository) AnnouncementService {
	return &announcementService{repo: repo}
}

func (s *announcementService) GetActive(ctx context.Context) ([]dto.AnnouncementResponse, error) {
	rows, err := s.repo.FindActive(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.AnnouncementResponse, 0)
	for _, r := range rows {
		out = append(out, dto.NewAnnouncementResponse(r))
	}
	return out, nil
}

func (s *announcementService) GetAll(ctx context.Context) ([]dto.AnnouncementResponse, error) {
	rows, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.AnnouncementResponse, 0)
	for _, r := range rows {
		out = append(out, dto.NewAnnouncementResponse(r))
	}
	return out, nil
}

func (s *announcementService) GetByID(ctx context.Context, id uint64) (*dto.AnnouncementResponse, error) {
	row, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := dto.NewAnnouncementResponse(*row)
	return &resp, nil
}

func (s *announcementService) Create(ctx context.Context, req dto.AnnouncementRequest) error {
	// Parse published_at
	publishedAt, err := time.Parse("2006-01-02", req.PublishedAt)
	if err != nil {
		return err
	}

	isActive := int16(1)
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}

	m := &model.Announcement{
		TagType:     req.TagType,
		Title:       req.Title,
		Description: req.Description,
		PublishedAt: publishedAt,
		IsActive:    isActive,
		SortOrder:   sortOrder,
		CreatedBy:   req.CreatedBy,
	}

	return s.repo.Create(ctx, m)
}

func (s *announcementService) Update(ctx context.Context, id uint64, req dto.AnnouncementRequest) error {
	// Cek data ada
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Parse published_at
	publishedAt, err := time.Parse("2006-01-02", req.PublishedAt)
	if err != nil {
		return err
	}

	fields := map[string]any{
		"tag_type":     req.TagType,
		"title":        req.Title,
		"description":  req.Description,
		"published_at": publishedAt,
	}

	if req.IsActive != nil {
		fields["is_active"] = *req.IsActive
	}
	if req.SortOrder != nil {
		fields["sort_order"] = *req.SortOrder
	}
	if req.CreatedBy != nil {
		fields["created_by"] = *req.CreatedBy
	}

	return s.repo.Update(ctx, id, fields)
}

func (s *announcementService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}