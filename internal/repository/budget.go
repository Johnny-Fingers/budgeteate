package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
)

type BudgetRepository struct {
	db *sql.DB
}

func NewBudgetRepository(db *sql.DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

func (r *BudgetRepository) UpsertBudgetEntry(ctx context.Context, month domain.Month, itemID int64, budgetedCents int64) (domain.BudgetEntry, error) {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO monthly_periods (month) VALUES (?) ON CONFLICT(month) DO NOTHING
	`, string(month)); err != nil {
		return domain.BudgetEntry{}, fmt.Errorf("ensure month %s: %w", month, err)
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO budget_entries (month, item_id, budgeted_cents)
		VALUES (?, ?, ?)
		ON CONFLICT(month, item_id) DO UPDATE SET
			budgeted_cents = excluded.budgeted_cents,
			updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
	`, string(month), itemID, budgetedCents)
	if err != nil {
		if isForeignKeyErr(err) {
			return domain.BudgetEntry{}, domain.NotFoundErrorf("item %d not found", itemID)
		}
		return domain.BudgetEntry{}, fmt.Errorf("upsert budget entry: %w", err)
	}
	return r.GetBudgetEntry(ctx, month, itemID)
}

func (r *BudgetRepository) GetBudgetEntry(ctx context.Context, month domain.Month, itemID int64) (domain.BudgetEntry, error) {
	var e domain.BudgetEntry
	var m string
	var paid int
	var paidAt sql.NullString

	err := r.db.QueryRowContext(ctx, `
		SELECT id, month, item_id, budgeted_cents, is_paid, paid_at, updated_at
		FROM budget_entries
		WHERE month = ? AND item_id = ?
	`, string(month), itemID).Scan(&e.ID, &m, &e.ItemID, &e.BudgetedCents, &paid, &paidAt, &e.UpdatedAt)
	if err != nil {
		return domain.BudgetEntry{}, mapNotFound(err, fmt.Sprintf("budget entry for %s item %d not found", month, itemID))
	}
	e.Month = domain.Month(m)
	e.IsPaid = paid == 1
	if paidAt.Valid {
		v := paidAt.String
		e.PaidAt = &v
	}
	return e, nil
}

func (r *BudgetRepository) SetItemPaid(ctx context.Context, month domain.Month, itemID int64, isPaid bool) (domain.BudgetEntry, error) {
	var query string
	if isPaid {
		query = `
			UPDATE budget_entries
			SET is_paid = 1,
			    paid_at = COALESCE(paid_at, strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
			    updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
			WHERE month = ? AND item_id = ?
		`
	} else {
		query = `
			UPDATE budget_entries
			SET is_paid = 0,
			    paid_at = NULL,
			    updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
			WHERE month = ? AND item_id = ?
		`
	}

	res, err := r.db.ExecContext(ctx, query, string(month), itemID)
	if err != nil {
		return domain.BudgetEntry{}, fmt.Errorf("set item paid (%s, %d): %w", month, itemID, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.BudgetEntry{}, domain.NotFoundErrorf("budget entry for %s item %d not found", month, itemID)
	}
	return r.GetBudgetEntry(ctx, month, itemID)
}

func (r *BudgetRepository) DeleteBudgetEntry(ctx context.Context, month domain.Month, itemID int64) error {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM budget_entries WHERE month = ? AND item_id = ?
	`, string(month), itemID)
	if err != nil {
		return fmt.Errorf("delete budget entry (%s, %d): %w", month, itemID, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.NotFoundErrorf("budget entry for %s item %d not found", month, itemID)
	}
	return nil
}

func (r *BudgetRepository) ListByMonth(ctx context.Context, month domain.Month) ([]domain.BudgetEntry, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, month, item_id, budgeted_cents, is_paid, paid_at, updated_at
		FROM budget_entries
		WHERE month = ?
		ORDER BY id ASC
	`, string(month))
	if err != nil {
		return nil, fmt.Errorf("list budget entries %s: %w", month, err)
	}
	defer rows.Close()

	entries := []domain.BudgetEntry{}
	for rows.Next() {
		var e domain.BudgetEntry
		var m string
		var paid int
		var paidAt sql.NullString
		if err := rows.Scan(&e.ID, &m, &e.ItemID, &e.BudgetedCents, &paid, &paidAt, &e.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan budget entry: %w", err)
		}
		e.Month = domain.Month(m)
		e.IsPaid = paid == 1
		if paidAt.Valid {
			v := paidAt.String
			e.PaidAt = &v
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate budget entries: %w", err)
	}
	return entries, nil
}

// CloneBudgetEntries copies budget entries of active items from sourceMonth to targetMonth,
// always resetting is_paid = 0 and paid_at = NULL. Returns number of entries copied/updated.
func (r *BudgetRepository) CloneBudgetEntries(ctx context.Context, sourceMonth, targetMonth domain.Month, overwrite bool) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin clone tx: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO monthly_periods (month) VALUES (?) ON CONFLICT(month) DO NOTHING
	`, string(targetMonth)); err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("ensure target month %s: %w", targetMonth, err)
	}

	var query string
	if overwrite {
		query = `
			INSERT INTO budget_entries (month, item_id, budgeted_cents, is_paid, paid_at)
			SELECT ?, be.item_id, be.budgeted_cents, 0, NULL
			FROM budget_entries be
			JOIN items i ON i.id = be.item_id
			JOIN areas a ON a.id = i.area_id
			WHERE be.month = ? AND i.is_active = 1 AND a.is_active = 1
			ON CONFLICT(month, item_id) DO UPDATE SET
				budgeted_cents = excluded.budgeted_cents,
				is_paid = 0,
				paid_at = NULL,
				updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		`
	} else {
		query = `
			INSERT INTO budget_entries (month, item_id, budgeted_cents, is_paid, paid_at)
			SELECT ?, be.item_id, be.budgeted_cents, 0, NULL
			FROM budget_entries be
			JOIN items i ON i.id = be.item_id
			JOIN areas a ON a.id = i.area_id
			WHERE be.month = ? AND i.is_active = 1 AND a.is_active = 1
			ON CONFLICT(month, item_id) DO NOTHING
		`
	}

	res, err := tx.ExecContext(ctx, query, string(targetMonth), string(sourceMonth))
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("clone budget entries %s -> %s: %w", sourceMonth, targetMonth, err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("clone rows affected: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit clone tx: %w", err)
	}
	return int(affected), nil
}
