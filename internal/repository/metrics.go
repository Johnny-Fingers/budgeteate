package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
)

type MonthlyItemRow struct {
	AreaID        int64
	AreaName      string
	AreaSort      int
	AreaIsSavings bool
	HasItem       bool
	ItemID        int64
	ItemName      string
	ItemSort      int
	ItemActive    bool
	HasBudget     bool
	BudgetedCents int64
	IsPaid        bool
	PaidAt        *string
	SpentCents    int64
}

type SavingsExpenseRow struct {
	Month               domain.Month
	AmountBaseCents     int64
	OriginalCurrency    *string
	OriginalAmountCents *int64
}

type DailySpentRow struct {
	Date       string
	SpentCents int64
}

type MonthlyTotalsRow struct {
	Month               domain.Month
	BaseSalaryCents     int64
	VariableIncomeCents int64
	TotalSpentCents     int64
}

type MetricsRepository struct {
	db *sql.DB
}

func NewMetricsRepository(db *sql.DB) *MetricsRepository {
	return &MetricsRepository{db: db}
}

// GetMonthlyIncomeTotals returns base salary and variable income totals for a single month.
func (r *MetricsRepository) GetMonthlyIncomeTotals(ctx context.Context, month domain.Month) (baseSalaryCents, variableIncomeCents int64, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE((SELECT base_salary_cents FROM monthly_periods WHERE month = ?), 0),
			COALESCE((SELECT SUM(amount_base_cents) FROM variable_incomes WHERE month = ?), 0)
	`, string(month), string(month)).Scan(&baseSalaryCents, &variableIncomeCents)
	if err != nil {
		return 0, 0, fmt.Errorf("monthly income totals %s: %w", month, err)
	}
	return baseSalaryCents, variableIncomeCents, nil
}

// GetMonthlyItemBreakdown returns all active areas (even when they have zero items yet)
// along with every active item plus any archived item that has a budget entry or expense in that month.
func (r *MetricsRepository) GetMonthlyItemBreakdown(ctx context.Context, month domain.Month) ([]MonthlyItemRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH spent_by_item AS (
			SELECT item_id, SUM(amount_base_cents) AS spent_cents
			FROM expenses
			WHERE month = ?
			GROUP BY item_id
		),
		relevant_items AS (
			SELECT
				i.area_id,
				i.id AS item_id,
				i.name AS item_name,
				i.sort_order AS item_sort,
				i.is_active AS item_active,
				CASE WHEN be.id IS NOT NULL THEN 1 ELSE 0 END AS has_budget,
				COALESCE(be.budgeted_cents, 0) AS budgeted_cents,
				COALESCE(be.is_paid, 0) AS is_paid,
				be.paid_at,
				COALESCE(s.spent_cents, 0) AS spent_cents
			FROM items i
			JOIN areas a ON a.id = i.area_id
			LEFT JOIN budget_entries be ON be.item_id = i.id AND be.month = ?
			LEFT JOIN spent_by_item s ON s.item_id = i.id
			WHERE (a.is_active = 1 AND i.is_active = 1)
			   OR be.id IS NOT NULL
			   OR s.spent_cents IS NOT NULL
		)
		SELECT
			a.id, a.name, a.sort_order, a.is_savings,
			ri.item_id, ri.item_name, ri.item_sort, ri.item_active,
			ri.has_budget, ri.budgeted_cents, ri.is_paid, ri.paid_at, ri.spent_cents
		FROM areas a
		LEFT JOIN relevant_items ri ON ri.area_id = a.id
		WHERE a.is_active = 1 OR ri.item_id IS NOT NULL
		ORDER BY a.sort_order ASC, a.name ASC, ri.item_sort ASC, ri.item_name ASC
	`, string(month), string(month))
	if err != nil {
		return nil, fmt.Errorf("monthly item breakdown %s: %w", month, err)
	}
	defer rows.Close()

	var out []MonthlyItemRow
	for rows.Next() {
		var row MonthlyItemRow
		var areaIsSavings int
		var itemID, itemSort, itemActive, hasBudget, budgetedCents, isPaid, spentCents sql.NullInt64
		var itemName, paidAt sql.NullString
		if err := rows.Scan(
			&row.AreaID, &row.AreaName, &row.AreaSort, &areaIsSavings,
			&itemID, &itemName, &itemSort, &itemActive,
			&hasBudget, &budgetedCents, &isPaid, &paidAt, &spentCents,
		); err != nil {
			return nil, fmt.Errorf("scan monthly item breakdown: %w", err)
		}
		row.AreaIsSavings = areaIsSavings == 1
		if itemID.Valid {
			row.HasItem = true
			row.ItemID = itemID.Int64
			row.ItemName = itemName.String
			row.ItemSort = int(itemSort.Int64)
			row.ItemActive = itemActive.Int64 == 1
			row.HasBudget = hasBudget.Int64 == 1
			row.BudgetedCents = budgetedCents.Int64
			row.IsPaid = isPaid.Int64 == 1
			row.SpentCents = spentCents.Int64
			if paidAt.Valid {
				v := paidAt.String
				row.PaidAt = &v
			}
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monthly item breakdown: %w", err)
	}
	return out, nil
}

// GetRangeMonthlyTotals returns aggregated income and expense totals by month within [startMonth, endMonth].
func (r *MetricsRepository) GetRangeMonthlyTotals(ctx context.Context, startMonth, endMonth domain.Month) (map[domain.Month]MonthlyTotalsRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH months_in_range AS (
			SELECT month FROM monthly_periods WHERE month BETWEEN ? AND ?
			UNION
			SELECT DISTINCT month FROM variable_incomes WHERE month BETWEEN ? AND ?
			UNION
			SELECT DISTINCT month FROM expenses WHERE month BETWEEN ? AND ?
		),
		var_totals AS (
			SELECT month, SUM(amount_base_cents) AS total_var
			FROM variable_incomes
			WHERE month BETWEEN ? AND ?
			GROUP BY month
		),
		exp_totals AS (
			SELECT month, SUM(amount_base_cents) AS total_exp
			FROM expenses
			WHERE month BETWEEN ? AND ?
			GROUP BY month
		)
		SELECT
			m.month,
			COALESCE(mp.base_salary_cents, 0) AS base_salary_cents,
			COALESCE(v.total_var, 0) AS variable_income_cents,
			COALESCE(e.total_exp, 0) AS total_spent_cents
		FROM months_in_range m
		LEFT JOIN monthly_periods mp ON mp.month = m.month
		LEFT JOIN var_totals v ON v.month = m.month
		LEFT JOIN exp_totals e ON e.month = m.month
	`,
		string(startMonth), string(endMonth),
		string(startMonth), string(endMonth),
		string(startMonth), string(endMonth),
		string(startMonth), string(endMonth),
		string(startMonth), string(endMonth),
	)
	if err != nil {
		return nil, fmt.Errorf("range monthly totals %s..%s: %w", startMonth, endMonth, err)
	}
	defer rows.Close()

	result := make(map[domain.Month]MonthlyTotalsRow)
	for rows.Next() {
		var m string
		var row MonthlyTotalsRow
		if err := rows.Scan(&m, &row.BaseSalaryCents, &row.VariableIncomeCents, &row.TotalSpentCents); err != nil {
			return nil, fmt.Errorf("scan range monthly totals: %w", err)
		}
		row.Month = domain.Month(m)
		result[row.Month] = row
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate range monthly totals: %w", err)
	}
	return result, nil
}

// HasActiveSavingsAreas checks whether at least one active savings area exists.
func (r *MetricsRepository) HasActiveSavingsAreas(ctx context.Context) (bool, error) {
	var total int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM areas
		WHERE is_active = 1 AND is_savings = 1
	`).Scan(&total)
	if err != nil {
		return false, fmt.Errorf("query savings area count: %w", err)
	}
	return total > 0, nil
}

// GetRangeSavingsExpenses returns individual expenses in [startMonth, endMonth]
// belonging to active savings areas so the service can aggregate base and exact USD amounts.
func (r *MetricsRepository) GetRangeSavingsExpenses(ctx context.Context, startMonth, endMonth domain.Month) ([]SavingsExpenseRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT e.month, e.amount_base_cents, e.original_currency, e.original_amount_cents
		FROM expenses e
		JOIN items i ON i.id = e.item_id
		JOIN areas a ON a.id = i.area_id
		WHERE a.is_active = 1
		  AND a.is_savings = 1
		  AND e.month BETWEEN ? AND ?
		ORDER BY e.month ASC, e.id ASC
	`, string(startMonth), string(endMonth))
	if err != nil {
		return nil, fmt.Errorf("range savings expenses %s..%s: %w", startMonth, endMonth, err)
	}
	defer rows.Close()

	var out []SavingsExpenseRow
	for rows.Next() {
		var m string
		var row SavingsExpenseRow
		var origCur sql.NullString
		var origAmt sql.NullInt64
		if err := rows.Scan(&m, &row.AmountBaseCents, &origCur, &origAmt); err != nil {
			return nil, fmt.Errorf("scan savings expense: %w", err)
		}
		row.Month = domain.Month(m)
		if origCur.Valid {
			v := origCur.String
			row.OriginalCurrency = &v
		}
		if origAmt.Valid {
			v := origAmt.Int64
			row.OriginalAmountCents = &v
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate savings expenses: %w", err)
	}
	return out, nil
}

// GetMonthlyNonSavingsDailySpending returns daily expense totals for active non-savings areas.
func (r *MetricsRepository) GetMonthlyNonSavingsDailySpending(ctx context.Context, month domain.Month) ([]DailySpentRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT e.expense_date, SUM(e.amount_base_cents)
		FROM expenses e
		JOIN items i ON i.id = e.item_id
		JOIN areas a ON a.id = i.area_id
		WHERE e.month = ?
		  AND a.is_active = 1
		  AND a.is_savings = 0
		GROUP BY e.expense_date
		ORDER BY e.expense_date ASC
	`, string(month))
	if err != nil {
		return nil, fmt.Errorf("monthly daily spending %s: %w", month, err)
	}
	defer rows.Close()

	var out []DailySpentRow
	for rows.Next() {
		var row DailySpentRow
		if err := rows.Scan(&row.Date, &row.SpentCents); err != nil {
			return nil, fmt.Errorf("scan daily spending: %w", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily spending: %w", err)
	}
	return out, nil
}

// GetMonthlyNonSavingsBudgetTotal returns total budgeted cents for active non-savings areas in a month.
func (r *MetricsRepository) GetMonthlyNonSavingsBudgetTotal(ctx context.Context, month domain.Month) (int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(be.budgeted_cents), 0)
		FROM budget_entries be
		JOIN items i ON i.id = be.item_id
		JOIN areas a ON a.id = i.area_id
		WHERE be.month = ?
		  AND a.is_active = 1
		  AND a.is_savings = 0
	`, string(month)).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("monthly non-savings budget %s: %w", month, err)
	}
	return total, nil
}
