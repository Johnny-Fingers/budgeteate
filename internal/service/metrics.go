package service

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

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
				AreaID:    r.AreaID,
				AreaName:  r.AreaName,
				IsSavings: r.AreaIsSavings,
				Items:     []domain.ItemMetric{},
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

// GetSavingsOverview computes monthly savings evolution across active areas flagged with is_savings=true.
// USD equivalent uses each expense's recorded USD amount (either entered directly in USD or computed
// from base currency + the purchase day's exchange_rate), or amount_base_cents when baseCurrency is USD.
func (s *MetricsService) GetSavingsOverview(ctx context.Context, rawEndMonth string, countMonths int) (domain.SavingsOverview, error) {
	endMonth, err := domain.ParseMonth(rawEndMonth)
	if err != nil {
		return domain.SavingsOverview{}, err
	}
	if countMonths <= 0 || countMonths > 60 {
		return domain.SavingsOverview{}, domain.ValidationErrorf("months must be between 1 and 60 (got %d)", countMonths)
	}

	months, err := endMonth.RangeEndingAt(countMonths)
	if err != nil {
		return domain.SavingsOverview{}, err
	}

	hasSavings, err := s.repo.HasActiveSavingsAreas(ctx)
	if err != nil {
		return domain.SavingsOverview{}, err
	}

	rows, err := s.repo.GetRangeSavingsExpenses(ctx, months[0], endMonth)
	if err != nil {
		return domain.SavingsOverview{}, err
	}

	baseByMonth := make(map[domain.Month]int64, len(months))
	usdByMonth := make(map[domain.Month]int64, len(months))
	hasUSDData := s.baseCurrency == "USD"

	for _, row := range rows {
		baseByMonth[row.Month] += row.AmountBaseCents

		switch {
		case row.OriginalCurrency != nil && strings.EqualFold(*row.OriginalCurrency, "USD") && row.OriginalAmountCents != nil:
			usdByMonth[row.Month] += *row.OriginalAmountCents
			hasUSDData = true
		case s.baseCurrency == "USD":
			usdByMonth[row.Month] += row.AmountBaseCents
			hasUSDData = true
		}
	}

	showUSD := hasSavings && hasUSDData
	series := make([]domain.SavingsPoint, len(months))
	var totalBase, totalUSD int64

	for i, m := range months {
		base := baseByMonth[m]
		totalBase += base
		pt := domain.SavingsPoint{
			Month:          m,
			SavedBaseCents: base,
		}
		if showUSD {
			u := usdByMonth[m]
			totalUSD += u
			pt.SavedUSDCents = &u
		}
		series[i] = pt
	}

	out := domain.SavingsOverview{
		BaseCurrency:          s.baseCurrency,
		HasSavingsAreas:       hasSavings,
		HasUSDConversion:      showUSD,
		TotalSavedBaseCents:   totalBase,
		CurrentMonthBaseCents: baseByMonth[endMonth],
		Series:                series,
	}
	if showUSD {
		out.TotalSavedUSDCents = &totalUSD
		curUSD := usdByMonth[endMonth]
		out.CurrentMonthUSDCents = &curUSD
	}

	return out, nil
}

// GetMonthlyBurnRate computes daily cumulative spending pace for active non-savings areas in a month.
func (s *MetricsService) GetMonthlyBurnRate(ctx context.Context, rawMonth string, now time.Time, loc *time.Location) (domain.MonthlyBurnRate, error) {
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.MonthlyBurnRate{}, err
	}
	if loc == nil {
		loc = time.UTC
	}

	dailyRows, err := s.repo.GetMonthlyNonSavingsDailySpending(ctx, month)
	if err != nil {
		return domain.MonthlyBurnRate{}, err
	}
	budgeted, err := s.repo.GetMonthlyNonSavingsBudgetTotal(ctx, month)
	if err != nil {
		return domain.MonthlyBurnRate{}, err
	}

	year, mon := month.YearMonth()
	daysInMonth := time.Date(year, time.Month(mon)+1, 0, 0, 0, 0, 0, loc).Day()

	localNow := now.In(loc)
	curMonth := domain.CurrentMonth(localNow, loc)

	var daysElapsed int
	switch {
	case month < curMonth:
		daysElapsed = daysInMonth
	case month == curMonth:
		daysElapsed = localNow.Day()
		if daysElapsed > daysInMonth {
			daysElapsed = daysInMonth
		}
	default:
		daysElapsed = 0
	}
	daysRemaining := daysInMonth - daysElapsed

	spentByDay := make(map[int]int64, len(dailyRows))
	var totalSpent int64
	maxExpenseDay := 0
	for _, r := range dailyRows {
		totalSpent += r.SpentCents
		if len(r.Date) == 10 {
			if d, parseErr := strconv.Atoi(r.Date[8:10]); parseErr == nil && d >= 1 && d <= daysInMonth {
				spentByDay[d] += r.SpentCents
				if d > maxExpenseDay {
					maxExpenseDay = d
				}
			}
		}
	}

	plotEndDay := daysElapsed
	if maxExpenseDay > plotEndDay {
		plotEndDay = maxExpenseDay
	}

	points := make([]domain.BurnRateDay, 0, plotEndDay)
	var cum int64
	for d := 1; d <= plotEndDay; d++ {
		daySpent := spentByDay[d]
		cum += daySpent
		points = append(points, domain.BurnRateDay{
			Day:             d,
			Date:            fmt.Sprintf("%s-%02d", month, d),
			DailySpentCents: daySpent,
			CumSpentCents:   cum,
		})
	}

	var dailyAvg, idealDaily, remainingDaily, projected int64
	if daysElapsed > 0 {
		dailyAvg = int64(math.Round(float64(totalSpent) / float64(daysElapsed)))
		projected = int64(math.Round((float64(totalSpent) / float64(daysElapsed)) * float64(daysInMonth)))
	}
	if budgeted > 0 {
		idealDaily = int64(math.Round(float64(budgeted) / float64(daysInMonth)))
		if daysRemaining > 0 && budgeted > totalSpent {
			remainingDaily = int64(math.Round(float64(budgeted-totalSpent) / float64(daysRemaining)))
		}
	}

	return domain.MonthlyBurnRate{
		Month:               month,
		BaseCurrency:        s.baseCurrency,
		DaysInMonth:         daysInMonth,
		DaysElapsed:         daysElapsed,
		DaysRemaining:       daysRemaining,
		TotalSpentCents:     totalSpent,
		BudgetedCents:       budgeted,
		DailyAverageCents:   dailyAvg,
		IdealDailyCents:     idealDaily,
		RemainingDailyCents: remainingDaily,
		ProjectedMonthCents: projected,
		Points:              points,
	}, nil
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
