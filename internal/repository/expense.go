package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
)

type ExpenseFilter struct {
	Month           domain.Month
	AreaID          int64
	ItemID          int64
	Query           string
	Limit           int
	IncludeInactive bool
}

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

func (r *ExpenseRepository) CreateExpense(ctx context.Context, exp domain.Expense) (domain.Expense, error) {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO monthly_periods (month) VALUES (?) ON CONFLICT(month) DO NOTHING
	`, string(exp.Month)); err != nil {
		return domain.Expense{}, fmt.Errorf("ensure period %s: %w", exp.Month, err)
	}

	res, err := r.db.ExecContext(ctx, `
		INSERT INTO expenses (
			month, item_id, description, amount_base_cents,
			original_currency, original_amount_cents, exchange_rate,
			expense_date, source
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, string(exp.Month), exp.ItemID, exp.Description, exp.AmountBaseCents,
		exp.OriginalCurrency, exp.OriginalAmountCents, exp.ExchangeRate,
		exp.ExpenseDate, string(exp.Source))
	if err != nil {
		if isForeignKeyErr(err) {
			return domain.Expense{}, domain.NotFoundErrorf("item %d not found", exp.ItemID)
		}
		return domain.Expense{}, fmt.Errorf("insert expense: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Expense{}, fmt.Errorf("expense last insert id: %w", err)
	}
	return r.GetExpenseByID(ctx, id)
}

func (r *ExpenseRepository) GetExpenseByID(ctx context.Context, id int64) (domain.Expense, error) {
	var e domain.Expense
	var m, src string
	var origCur sql.NullString
	var origAmt sql.NullInt64
	var exRate sql.NullFloat64

	err := r.db.QueryRowContext(ctx, `
		SELECT e.id, e.month, e.item_id, i.name, i.area_id, a.name,
		       e.description, e.amount_base_cents,
		       e.original_currency, e.original_amount_cents, e.exchange_rate,
		       e.expense_date, e.source, e.created_at
		FROM expenses e
		JOIN items i ON i.id = e.item_id
		JOIN areas a ON a.id = i.area_id
		WHERE e.id = ?
	`, id).Scan(
		&e.ID, &m, &e.ItemID, &e.ItemName, &e.AreaID, &e.AreaName,
		&e.Description, &e.AmountBaseCents,
		&origCur, &origAmt, &exRate,
		&e.ExpenseDate, &src, &e.CreatedAt,
	)
	if err != nil {
		return domain.Expense{}, mapNotFound(err, fmt.Sprintf("expense %d not found", id))
	}
	e.Month = domain.Month(m)
	e.Source = domain.Source(src)
	if origCur.Valid {
		v := origCur.String
		e.OriginalCurrency = &v
	}
	if origAmt.Valid {
		v := origAmt.Int64
		e.OriginalAmountCents = &v
	}
	if exRate.Valid {
		v := exRate.Float64
		e.ExchangeRate = &v
	}
	return e, nil
}

func (r *ExpenseRepository) UpdateExpense(ctx context.Context, exp domain.Expense) (domain.Expense, error) {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO monthly_periods (month) VALUES (?) ON CONFLICT(month) DO NOTHING
	`, string(exp.Month)); err != nil {
		return domain.Expense{}, fmt.Errorf("ensure period %s: %w", exp.Month, err)
	}

	res, err := r.db.ExecContext(ctx, `
		UPDATE expenses
		SET month = ?, item_id = ?, description = ?, amount_base_cents = ?,
		    original_currency = ?, original_amount_cents = ?, exchange_rate = ?,
		    expense_date = ?
		WHERE id = ?
	`, string(exp.Month), exp.ItemID, exp.Description, exp.AmountBaseCents,
		exp.OriginalCurrency, exp.OriginalAmountCents, exp.ExchangeRate,
		exp.ExpenseDate, exp.ID)
	if err != nil {
		if isForeignKeyErr(err) {
			return domain.Expense{}, domain.NotFoundErrorf("item %d not found", exp.ItemID)
		}
		return domain.Expense{}, fmt.Errorf("update expense %d: %w", exp.ID, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.Expense{}, domain.NotFoundErrorf("expense %d not found", exp.ID)
	}
	return r.GetExpenseByID(ctx, exp.ID)
}

func (r *ExpenseRepository) DeleteExpense(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM expenses WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete expense %d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.NotFoundErrorf("expense %d not found", id)
	}
	return nil
}

func (r *ExpenseRepository) ListExpenses(ctx context.Context, filter ExpenseFilter) ([]domain.Expense, error) {
	var conds []string
	var args []any

	if !filter.IncludeInactive {
		conds = append(conds, "a.is_active = 1")
	}
	if filter.Month != "" {
		conds = append(conds, "e.month = ?")
		args = append(args, string(filter.Month))
	}
	if filter.AreaID > 0 {
		conds = append(conds, "i.area_id = ?")
		args = append(args, filter.AreaID)
	}
	if filter.ItemID > 0 {
		conds = append(conds, "e.item_id = ?")
		args = append(args, filter.ItemID)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		conds = append(conds, "(LOWER(e.description) LIKE ? OR LOWER(i.name) LIKE ? OR LOWER(a.name) LIKE ?)")
		pattern := "%" + strings.ToLower(q) + "%"
		args = append(args, pattern, pattern, pattern)
	}

	query := `
		SELECT e.id, e.month, e.item_id, i.name, i.area_id, a.name,
		       e.description, e.amount_base_cents,
		       e.original_currency, e.original_amount_cents, e.exchange_rate,
		       e.expense_date, e.source, e.created_at
		FROM expenses e
		JOIN items i ON i.id = e.item_id
		JOIN areas a ON a.id = i.area_id
	`
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY e.expense_date DESC, e.id DESC"
	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list expenses: %w", err)
	}
	defer rows.Close()

	list := []domain.Expense{}
	for rows.Next() {
		var e domain.Expense
		var m, src string
		var origCur sql.NullString
		var origAmt sql.NullInt64
		var exRate sql.NullFloat64
		if err := rows.Scan(
			&e.ID, &m, &e.ItemID, &e.ItemName, &e.AreaID, &e.AreaName,
			&e.Description, &e.AmountBaseCents,
			&origCur, &origAmt, &exRate,
			&e.ExpenseDate, &src, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan expense: %w", err)
		}
		e.Month = domain.Month(m)
		e.Source = domain.Source(src)
		if origCur.Valid {
			v := origCur.String
			e.OriginalCurrency = &v
		}
		if origAmt.Valid {
			v := origAmt.Int64
			e.OriginalAmountCents = &v
		}
		if exRate.Valid {
			v := exRate.Float64
			e.ExchangeRate = &v
		}
		list = append(list, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expenses: %w", err)
	}
	return list, nil
}

func (r *ExpenseRepository) SumByMonthAndItem(ctx context.Context, month domain.Month, itemID int64) (int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount_base_cents), 0)
		FROM expenses
		WHERE month = ? AND item_id = ?
	`, string(month), itemID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum expenses (%s, %d): %w", month, itemID, err)
	}
	return total, nil
}
