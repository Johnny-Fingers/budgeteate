package service

import (
	"context"
	"strings"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
)

type CatalogService struct {
	repo *repository.CatalogRepository
}

func NewCatalogService(repo *repository.CatalogRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

type CreateAreaInput struct {
	Name      string
	SortOrder int
	IsSavings bool
}

type UpdateAreaInput struct {
	Name      *string
	SortOrder *int
	IsActive  *bool
	IsSavings *bool
}

type UpdateItemInput struct {
	AreaID    *int64
	Name      *string
	SortOrder *int
	IsActive  *bool
}

func (s *CatalogService) ListAreasWithItems(ctx context.Context, includeInactive bool) ([]domain.AreaWithItems, error) {
	return s.repo.ListAreasWithItems(ctx, includeInactive)
}

func (s *CatalogService) CreateArea(ctx context.Context, name string, sortOrder int) (domain.Area, error) {
	return s.CreateAreaWithOptions(ctx, CreateAreaInput{
		Name:      name,
		SortOrder: sortOrder,
	})
}

func (s *CatalogService) CreateAreaWithOptions(ctx context.Context, in CreateAreaInput) (domain.Area, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return domain.Area{}, domain.ValidationErrorf("area name is required")
	}
	return s.repo.CreateArea(ctx, name, in.SortOrder, in.IsSavings)
}

func (s *CatalogService) GetAreaByID(ctx context.Context, id int64) (domain.Area, error) {
	if id <= 0 {
		return domain.Area{}, domain.ValidationErrorf("invalid area id")
	}
	return s.repo.GetAreaByID(ctx, id)
}

func (s *CatalogService) UpdateArea(ctx context.Context, id int64, in UpdateAreaInput) (domain.Area, error) {
	if id <= 0 {
		return domain.Area{}, domain.ValidationErrorf("invalid area id")
	}
	if in.Name == nil && in.SortOrder == nil && in.IsActive == nil && in.IsSavings == nil {
		return domain.Area{}, domain.ValidationErrorf("at least one field to update is required")
	}

	existing, err := s.repo.GetAreaByID(ctx, id)
	if err != nil {
		return domain.Area{}, err
	}

	name := existing.Name
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
		if name == "" {
			return domain.Area{}, domain.ValidationErrorf("area name is required")
		}
	}

	sortOrder := existing.SortOrder
	if in.SortOrder != nil {
		sortOrder = *in.SortOrder
	}

	isActive := existing.IsActive
	if in.IsActive != nil {
		isActive = *in.IsActive
	}

	isSavings := existing.IsSavings
	if in.IsSavings != nil {
		isSavings = *in.IsSavings
	}

	return s.repo.UpdateArea(ctx, id, name, sortOrder, isActive, isSavings)
}

func (s *CatalogService) ArchiveArea(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ValidationErrorf("invalid area id")
	}
	return s.repo.SetAreaActive(ctx, id, false)
}

func (s *CatalogService) CreateItem(ctx context.Context, areaID int64, name string, sortOrder int) (domain.Item, error) {
	if areaID <= 0 {
		return domain.Item{}, domain.ValidationErrorf("area_id is required")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Item{}, domain.ValidationErrorf("item name is required")
	}
	return s.repo.CreateItem(ctx, areaID, name, sortOrder)
}

func (s *CatalogService) GetItemByID(ctx context.Context, id int64) (domain.Item, error) {
	if id <= 0 {
		return domain.Item{}, domain.ValidationErrorf("invalid item id")
	}
	return s.repo.GetItemByID(ctx, id)
}

func (s *CatalogService) UpdateItem(ctx context.Context, id int64, in UpdateItemInput) (domain.Item, error) {
	if id <= 0 {
		return domain.Item{}, domain.ValidationErrorf("invalid item id")
	}
	if in.AreaID == nil && in.Name == nil && in.SortOrder == nil && in.IsActive == nil {
		return domain.Item{}, domain.ValidationErrorf("at least one field to update is required")
	}

	existing, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		return domain.Item{}, err
	}

	areaID := existing.AreaID
	if in.AreaID != nil {
		if *in.AreaID <= 0 {
			return domain.Item{}, domain.ValidationErrorf("valid area_id is required")
		}
		areaID = *in.AreaID
	}

	name := existing.Name
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
		if name == "" {
			return domain.Item{}, domain.ValidationErrorf("item name is required")
		}
	}

	sortOrder := existing.SortOrder
	if in.SortOrder != nil {
		sortOrder = *in.SortOrder
	}

	isActive := existing.IsActive
	if in.IsActive != nil {
		isActive = *in.IsActive
	}

	return s.repo.UpdateItem(ctx, id, areaID, name, sortOrder, isActive)
}

func (s *CatalogService) ArchiveItem(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ValidationErrorf("invalid item id")
	}
	return s.repo.SetItemActive(ctx, id, false)
}

func (s *CatalogService) FindItemsByName(ctx context.Context, query string) ([]domain.Item, error) {
	return s.repo.FindItemsByName(ctx, query)
}
