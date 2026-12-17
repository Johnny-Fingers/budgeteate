package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
)

type IncomeService struct {
	repo         *repository.IncomeRepository
	baseCurrency string
	loc          *time.Location
	nowFn        func() time.Time
}

func NewIncomeService(repo *repository.IncomeRepository, baseCurrency string, loc *time.Location) *IncomeService {
	return &IncomeService{
		repo:         repo,
		baseCurrency: strings.ToUpper(strings.TrimSpace(baseCurrency)),
		loc:          loc,
		nowFn:        time.Now,
	}
}

type VariableIncomeInput struct {
	Description     string
	AmountBaseCents int64
	Foreign         *domain.ForeignAmount
	IncomeDate      string // optional YYYY-MM-DD (defaults to today in configured TZ)
	Source          domain.Source
}

func (s *IncomeService) EnsurePeriod(ctx context.Context, rawMonth string) (domain.Month, error) {
	m, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return "", err
	}
	if err := s.repo.EnsurePeriod(ctx, m); err != nil {
		return "", err
	}
	return m, nil
}

func (s *IncomeService) SetBaseSalary(ctx context.Context, rawMonth string, salaryCents int64) (domain.MonthlyPeriod, error) {
	m, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.MonthlyPeriod{}, err
	}
	if salaryCents < 0 {
		return domain.MonthlyPeriod{}, domain.ValidationErrorf("base_salary_cents must be >= 0")
	}
	return s.repo.SetBaseSalary(ctx, m, salaryCents)
}

func (s *IncomeService) AddVariableIncome(ctx context.Context, in VariableIncomeInput) (domain.VariableIncome, error) {
	desc := strings.TrimSpace(in.Description)
	if desc == "" {
		return domain.VariableIncome{}, domain.ValidationErrorf("description is required")
	}

	resolved, err := domain.ResolveAmount(s.baseCurrency, in.AmountBaseCents, in.Foreign)
	if err != nil {
		return domain.VariableIncome{}, err
	}

	rawDate := strings.TrimSpace(in.IncomeDate)
	if rawDate == "" {
		rawDate = domain.FormatDateToday(s.nowFn(), s.loc)
	}
	validDate, month, err := domain.ValidateDate(rawDate)
	if err != nil {
		return domain.VariableIncome{}, err
	}

	src, err := domain.NormalizeSource(in.Source)
	if err != nil {
		return domain.VariableIncome{}, err
	}

	inc := domain.VariableIncome{
		Month:           month,
		Description:     desc,
		AmountBaseCents: resolved.AmountBaseCents,
		IncomeDate:      validDate,
		Source:          src,
	}
	if resolved.Foreign != nil {
		cur := resolved.Foreign.Currency
		amt := resolved.Foreign.AmountCents
		rate := resolved.Foreign.ExchangeRate
		inc.OriginalCurrency = &cur
		inc.OriginalAmountCents = &amt
		inc.ExchangeRate = &rate
	}

	return s.repo.CreateVariableIncome(ctx, inc)
}

func (s *IncomeService) UpdateVariableIncome(ctx context.Context, id int64, in VariableIncomeInput) (domain.VariableIncome, error) {
	if id <= 0 {
		return domain.VariableIncome{}, domain.ValidationErrorf("invalid variable income id")
	}
	existing, err := s.repo.GetVariableIncomeByID(ctx, id)
	if err != nil {
		return domain.VariableIncome{}, err
	}

	desc := strings.TrimSpace(in.Description)
	if desc == "" {
		return domain.VariableIncome{}, domain.ValidationErrorf("description is required")
	}

	resolved, err := domain.ResolveAmount(s.baseCurrency, in.AmountBaseCents, in.Foreign)
	if err != nil {
		return domain.VariableIncome{}, err
	}

	rawDate := strings.TrimSpace(in.IncomeDate)
	if rawDate == "" {
		rawDate = existing.IncomeDate
	}
	validDate, month, err := domain.ValidateDate(rawDate)
	if err != nil {
		return domain.VariableIncome{}, err
	}

	updated := domain.VariableIncome{
		ID:              id,
		Month:           month,
		Description:     desc,
		AmountBaseCents: resolved.AmountBaseCents,
		IncomeDate:      validDate,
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

	return s.repo.UpdateVariableIncome(ctx, updated)
}

func (s *IncomeService) DeleteVariableIncome(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ValidationErrorf("invalid variable income id")
	}
	return s.repo.DeleteVariableIncome(ctx, id)
}

func (s *IncomeService) GetMonthlyIncomeSummary(ctx context.Context, rawMonth string) (domain.MonthlyIncomeSummary, error) {
	m, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.MonthlyIncomeSummary{}, err
	}

	var baseSalary int64
	p, err := s.repo.GetPeriod(ctx, m)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.MonthlyIncomeSummary{}, err
	}
	if err == nil {
		baseSalary = p.BaseSalaryCents
	}

	vars, err := s.repo.ListVariableIncomes(ctx, m)
	if err != nil {
		return domain.MonthlyIncomeSummary{}, err
	}

	var varTotal int64
	for _, v := range vars {
		varTotal += v.AmountBaseCents
	}

	return domain.MonthlyIncomeSummary{
		Month:              m,
		BaseSalaryCents:    baseSalary,
		VariableTotalCents: varTotal,
		TotalIncomeCents:   baseSalary + varTotal,
		VariableIncomes:    vars,
	}, nil
}
