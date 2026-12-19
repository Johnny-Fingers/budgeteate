package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
)

type ExpenseService struct {
	expenses     *repository.ExpenseRepository
	budgets      *repository.BudgetRepository
	baseCurrency string
	loc          *time.Location
	nowFn        func() time.Time
}

func NewExpenseService(
	expenses *repository.ExpenseRepository,
	budgets *repository.BudgetRepository,
	baseCurrency string,
	loc *time.Location,
) *ExpenseService {
	return &ExpenseService{
		expenses:     expenses,
		budgets:      budgets,
		baseCurrency: strings.ToUpper(strings.TrimSpace(baseCurrency)),
		loc:          loc,
		nowFn:        time.Now,
	}
}

type ExpenseInput struct {
	ItemID          int64
	Description     string
	AmountBaseCents int64
	Foreign         *domain.ForeignAmount
	ExpenseDate     string // optional YYYY-MM-DD (defaults to today in configured TZ)
	Source          domain.Source
}

type ExpenseListFilter struct {
	Month           string
	AreaID          int64
	ItemID          int64
	Query           string
	Limit           int
	IncludeInactive bool
}

func (s *ExpenseService) CreateExpense(ctx context.Context, in ExpenseInput) (domain.CreateExpenseResult, error) {
	if in.ItemID <= 0 {
		return domain.CreateExpenseResult{}, domain.ValidationErrorf("valid item_id is required")
	}
	desc := strings.TrimSpace(in.Description)
	if desc == "" {
		return domain.CreateExpenseResult{}, domain.ValidationErrorf("description is required")
	}

	resolved, err := domain.ResolveAmount(s.baseCurrency, in.AmountBaseCents, in.Foreign)
	if err != nil {
		return domain.CreateExpenseResult{}, err
	}

	rawDate := strings.TrimSpace(in.ExpenseDate)
	if rawDate == "" {
		rawDate = domain.FormatDateToday(s.nowFn(), s.loc)
	}
	validDate, month, err := domain.ValidateDate(rawDate)
	if err != nil {
		return domain.CreateExpenseResult{}, err
	}

	src, err := domain.NormalizeSource(in.Source)
	if err != nil {
		return domain.CreateExpenseResult{}, err
	}

	exp := domain.Expense{
		Month:           month,
		ItemID:          in.ItemID,
		Description:     desc,
		AmountBaseCents: resolved.AmountBaseCents,
		ExpenseDate:     validDate,
		Source:          src,
	}
	if resolved.Foreign != nil {
		cur := resolved.Foreign.Currency
		amt := resolved.Foreign.AmountCents
		rate := resolved.Foreign.ExchangeRate
		exp.OriginalCurrency = &cur
		exp.OriginalAmountCents = &amt
		exp.ExchangeRate = &rate
	}

	created, err := s.expenses.CreateExpense(ctx, exp)
	if err != nil {
		return domain.CreateExpenseResult{}, err
	}

	alert, err := s.computeItemBudgetAlert(ctx, created)
	if err != nil {
		return domain.CreateExpenseResult{}, err
	}

	return domain.CreateExpenseResult{
		Expense: created,
		Alert:   alert,
	}, nil
}

func (s *ExpenseService) GetExpenseByID(ctx context.Context, id int64) (domain.Expense, error) {
	if id <= 0 {
		return domain.Expense{}, domain.ValidationErrorf("invalid expense id")
	}
	return s.expenses.GetExpenseByID(ctx, id)
}

func (s *ExpenseService) UpdateExpense(ctx context.Context, id int64, in ExpenseInput) (domain.Expense, error) {
	if id <= 0 {
		return domain.Expense{}, domain.ValidationErrorf("invalid expense id")
	}
	existing, err := s.expenses.GetExpenseByID(ctx, id)
	if err != nil {
		return domain.Expense{}, err
	}

	itemID := in.ItemID
	if itemID <= 0 {
		itemID = existing.ItemID
	}

	desc := strings.TrimSpace(in.Description)
	if desc == "" {
		return domain.Expense{}, domain.ValidationErrorf("description is required")
	}

	resolved, err := domain.ResolveAmount(s.baseCurrency, in.AmountBaseCents, in.Foreign)
	if err != nil {
		return domain.Expense{}, err
	}

	rawDate := strings.TrimSpace(in.ExpenseDate)
	if rawDate == "" {
		rawDate = existing.ExpenseDate
	}
	validDate, month, err := domain.ValidateDate(rawDate)
	if err != nil {
		return domain.Expense{}, err
	}

	updated := domain.Expense{
		ID:              id,
		Month:           month,
		ItemID:          itemID,
		Description:     desc,
		AmountBaseCents: resolved.AmountBaseCents,
		ExpenseDate:     validDate,
		Source:          existing.Source,
	}
	if resolved.Foreign != nil {
		cur := resolved.Foreign.Currency
		amt := resolved.Foreign.AmountCents
		rate := resolved.Foreign.ExchangeRate
		updated.OriginalCurrency = &cur
		updated.OriginalAmountCents = &amt
		updated.ExchangeRate = &rate
	}

	return s.expenses.UpdateExpense(ctx, updated)
}

func (s *ExpenseService) DeleteExpense(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ValidationErrorf("invalid expense id")
	}
	return s.expenses.DeleteExpense(ctx, id)
}

func (s *ExpenseService) ListExpenses(ctx context.Context, f ExpenseListFilter) ([]domain.Expense, error) {
	repoFilter := repository.ExpenseFilter{
		AreaID:          f.AreaID,
		ItemID:          f.ItemID,
		Query:           f.Query,
		Limit:           f.Limit,
		IncludeInactive: f.IncludeInactive,
	}
	if strings.TrimSpace(f.Month) != "" {
		m, err := domain.ParseMonth(strings.TrimSpace(f.Month))
		if err != nil {
			return nil, err
		}
		repoFilter.Month = m
	}
	return s.expenses.ListExpenses(ctx, repoFilter)
}

func (s *ExpenseService) computeItemBudgetAlert(ctx context.Context, exp domain.Expense) (domain.ItemBudgetAlert, error) {
	spent, err := s.expenses.SumByMonthAndItem(ctx, exp.Month, exp.ItemID)
	if err != nil {
		return domain.ItemBudgetAlert{}, err
	}

	alert := domain.ItemBudgetAlert{
		ItemID:     exp.ItemID,
		ItemName:   exp.ItemName,
		AreaName:   exp.AreaName,
		Month:      exp.Month,
		SpentCents: spent,
		Status:     domain.AlertNoBudget,
	}

	entry, err := s.budgets.GetBudgetEntry(ctx, exp.Month, exp.ItemID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return alert, nil
		}
		return domain.ItemBudgetAlert{}, err
	}

	alert.BudgetedCents = entry.BudgetedCents
	if entry.BudgetedCents <= 0 {
		return alert, nil
	}

	pct := (float64(spent) / float64(entry.BudgetedCents)) * 100.0
	alert.PercentUsed = math.Round(pct*10) / 10

	switch {
	case spent > entry.BudgetedCents:
		alert.Status = domain.AlertExceeded
		alert.ExceededCents = spent - entry.BudgetedCents
	case pct >= 80.0:
		alert.Status = domain.AlertWarning80
	default:
		alert.Status = domain.AlertOK
	}

	return alert, nil
}
