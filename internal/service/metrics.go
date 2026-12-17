package service

import (
	"context"
	"math"
	"strings"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
)

type MetricsService struct {
	repo         *repository.MetricsRepository
	baseCurrency string
}

func NewMetricsService(repo *repository.MetricsRepository, baseCurrency string) *MetricsService {
	return &MetricsService{
		repo:         repo,
		baseCurrency: strings.ToUpper(strings.TrimSpace(baseCurrency)),
	}
}

// GetMonthlyDashboard computes the canonical monthly financial dashboard reused by HTTP and AI tools.
//
// Business rules:
//   - TotalIncomeCents = BaseSalaryCents + VariableIncomeCents
//   - CurrentBalanceCents = TotalIncomeCents - TotalSpentCents
//   - For each budgeted item: PendingCents = 0 if IsPaid, else max(0, BudgetedCents - SpentCents)
//   - PendingExpensesCents = sum of PendingCents across all budgeted items
//   - ProjectedClosingBalanceCents = CurrentBalanceCents - PendingExpensesCents
func (s *MetricsService) GetMonthlyDashboard(ctx context.Context, rawMonth string) (domain.MonthlyDashboard, error) {
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.MonthlyDashboard{}, err
	}

	baseSalary, varIncome, err := s.repo.GetMonthlyIncomeTotals(ctx, month)
	if err != nil {
		return domain.MonthlyDashboard{}, err
	}

	rows, err := s.repo.GetMonthlyItemBreakdown(ctx, month)
	if err != nil {
		return domain.MonthlyDashboard{}, err
	}

	dash := domain.MonthlyDashboard{
		Month:               month,
		BaseCurrency:        s.baseCurrency,
		BaseSalaryCents:     baseSalary,
		VariableIncomeCents: varIncome,
		TotalIncomeCents:    baseSalary + varIncome,
		Areas:               []domain.AreaMetric{},
	}

	areaIdx := make(map[int64]int)

	for _, r := range rows {
		idx, exists := areaIdx[r.AreaID]
		if !exists {
			idx = len(dash.Areas)
			areaIdx[r.AreaID] = idx
			dash.Areas = append(dash.Areas, domain.AreaMetric{
				AreaID:   r.AreaID,
				AreaName: r.AreaName,
				Items:    []domain.ItemMetric{},
			})
		}

		if !r.HasItem {
			continue
		}

		var pending int64
		if r.HasBudget && !r.IsPaid && r.BudgetedCents > r.SpentCents {
			pending = r.BudgetedCents - r.SpentCents
		}

		variance := r.SpentCents - r.BudgetedCents
		var pct float64
		if r.BudgetedCents > 0 {
			pct = roundOneDecimal((float64(r.SpentCents) / float64(r.BudgetedCents)) * 100.0)
		}

		itemMetric := domain.ItemMetric{
			ItemID:        r.ItemID,
			ItemName:      r.ItemName,
			IsActive:      r.ItemActive,
			HasBudget:     r.HasBudget,
			BudgetedCents: r.BudgetedCents,
			SpentCents:    r.SpentCents,
			PendingCents:  pending,
			VarianceCents: variance,
			PercentUsed:   pct,
			IsPaid:        r.IsPaid,
			PaidAt:        r.PaidAt,
		}

		area := &dash.Areas[idx]
		area.Items = append(area.Items, itemMetric)
		area.BudgetedCents += r.BudgetedCents
		area.SpentCents += r.SpentCents
		area.PendingCents += pending

		dash.TotalBudgetedCents += r.BudgetedCents
		dash.TotalSpentCents += r.SpentCents
		dash.PendingExpensesCents += pending
	}

	for i := range dash.Areas {
		a := &dash.Areas[i]
		a.VarianceCents = a.SpentCents - a.BudgetedCents
		if a.BudgetedCents > 0 {
			a.PercentUsed = roundOneDecimal((float64(a.SpentCents) / float64(a.BudgetedCents)) * 100.0)
		}
	}

	dash.CurrentBalanceCents = dash.TotalIncomeCents - dash.TotalSpentCents
	dash.ProjectedClosingBalanceCents = dash.CurrentBalanceCents - dash.PendingExpensesCents

	return dash, nil
}

// GetEvolutionSeries returns chronological monthly totals for countMonths ending at endMonth,
// zero-filling months with no activity and computing month-over-month percentage deltas.
func (s *MetricsService) GetEvolutionSeries(ctx context.Context, rawEndMonth string, countMonths int) ([]domain.EvolutionPoint, error) {
	endMonth, err := domain.ParseMonth(rawEndMonth)
	if err != nil {
		return nil, err
	}
	if countMonths <= 0 || countMonths > 60 {
		return nil, domain.ValidationErrorf("months must be between 1 and 60 (got %d)", countMonths)
	}

	months, err := endMonth.RangeEndingAt(countMonths)
	if err != nil {
		return nil, err
	}

	// Fetch one preceding month so the first point in the chart also gets an accurate delta if prior data exists.
	prevBeforeStart := months[0].Prev()
	totalsMap, err := s.repo.GetRangeMonthlyTotals(ctx, prevBeforeStart, endMonth)
	if err != nil {
		return nil, err
	}

	prevTotals := totalsMap[prevBeforeStart]
	prevIncome := prevTotals.BaseSalaryCents + prevTotals.VariableIncomeCents
	prevSpent := prevTotals.TotalSpentCents

	points := make([]domain.EvolutionPoint, len(months))
	for i, m := range months {
		row := totalsMap[m]
		totalInc := row.BaseSalaryCents + row.VariableIncomeCents
		totalSpent := row.TotalSpentCents

		points[i] = domain.EvolutionPoint{
			Month:               m,
			BaseSalaryCents:     row.BaseSalaryCents,
			VariableIncomeCents: row.VariableIncomeCents,
			TotalIncomeCents:    totalInc,
			TotalSpentCents:     totalSpent,
			NetBalanceCents:     totalInc - totalSpent,
			IncomeDeltaPct:      percentDelta(prevIncome, totalInc),
			SpentDeltaPct:       percentDelta(prevSpent, totalSpent),
		}

		prevIncome = totalInc
		prevSpent = totalSpent
	}

	return points, nil
}

func percentDelta(previous, current int64) *float64 {
	if previous <= 0 {
		return nil
	}
	delta := (float64(current-previous) / float64(previous)) * 100.0
	rounded := roundOneDecimal(delta)
	return &rounded
}

func roundOneDecimal(v float64) float64 {
	return math.Round(v*10) / 10
}
