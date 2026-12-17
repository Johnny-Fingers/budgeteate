package service

import (
	"context"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
)

type BudgetService struct {
	repo *repository.BudgetRepository
}

func NewBudgetService(repo *repository.BudgetRepository) *BudgetService {
	return &BudgetService{repo: repo}
}

func (s *BudgetService) UpsertBudgetEntry(ctx context.Context, rawMonth string, itemID int64, budgetedCents int64) (domain.BudgetEntry, error) {
	m, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.BudgetEntry{}, err
	}
	if itemID <= 0 {
		return domain.BudgetEntry{}, domain.ValidationErrorf("valid item_id is required")
	}
	if budgetedCents < 0 {
		return domain.BudgetEntry{}, domain.ValidationErrorf("budgeted_cents must be >= 0")
	}
	return s.repo.UpsertBudgetEntry(ctx, m, itemID, budgetedCents)
}

func (s *BudgetService) SetItemPaid(ctx context.Context, rawMonth string, itemID int64, isPaid bool) (domain.BudgetEntry, error) {
	m, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.BudgetEntry{}, err
	}
	if itemID <= 0 {
		return domain.BudgetEntry{}, domain.ValidationErrorf("valid item_id is required")
	}
	return s.repo.SetItemPaid(ctx, m, itemID, isPaid)
}

func (s *BudgetService) DeleteBudgetEntry(ctx context.Context, rawMonth string, itemID int64) error {
	m, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return err
	}
	if itemID <= 0 {
		return domain.ValidationErrorf("valid item_id is required")
	}
	return s.repo.DeleteBudgetEntry(ctx, m, itemID)
}

func (s *BudgetService) ListByMonth(ctx context.Context, rawMonth string) ([]domain.BudgetEntry, error) {
	m, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return nil, err
	}
	return s.repo.ListByMonth(ctx, m)
}

func (s *BudgetService) CloneFromMonth(ctx context.Context, rawSource, rawTarget string, overwrite bool) (int, error) {
	src, err := domain.ParseMonth(rawSource)
	if err != nil {
		return 0, err
	}
	dst, err := domain.ParseMonth(rawTarget)
	if err != nil {
		return 0, err
	}
	if src == dst {
		return 0, domain.ValidationErrorf("source_month and target_month must be different")
	}
	return s.repo.CloneBudgetEntries(ctx, src, dst, overwrite)
}

func (s *BudgetService) ClonePreviousMonth(ctx context.Context, rawTarget string, overwrite bool) (int, error) {
	dst, err := domain.ParseMonth(rawTarget)
	if err != nil {
		return 0, err
	}
	return s.repo.CloneBudgetEntries(ctx, dst.Prev(), dst, overwrite)
}
