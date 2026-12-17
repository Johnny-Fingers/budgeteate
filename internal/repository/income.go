package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
)

type IncomeRepository struct {
	db *sql.DB
}

func NewIncomeRepository(db *sql.DB) *IncomeRepository {
	return &IncomeRepository{db: db}
}

func (r *IncomeRepository) EnsurePeriod(ctx context.Context, month domain.Month) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO monthly_periods (month) VALUES (?)
		ON CONFLICT(month) DO NOTHING
	`, string(month))
	if err != nil {
		return fmt.Errorf("ensure monthly period %s: %w", month, err)
	}
	return nil
}

func (r *IncomeRepository) GetPeriod(ctx context.Context, month domain.Month) (domain.MonthlyPeriod, error) {
	var p domain.MonthlyPeriod
	var m string
	err := r.db.QueryRowContext(ctx, `
		SELECT month, base_salary_cents, notes, created_at, updated_at
		FROM monthly_periods
		WHERE month = ?
	`, string(month)).Scan(&m, &p.BaseSalaryCents, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return domain.MonthlyPeriod{}, mapNotFound(err, fmt.Sprintf("monthly period %s not found", month))
	}
	p.Month = domain.Month(m)
	return p, nil
}

func (r *IncomeRepository) SetBaseSalary(ctx context.Context, month domain.Month, salaryCents int64) (domain.MonthlyPeriod, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO monthly_periods (month, base_salary_cents)
		VALUES (?, ?)
		ON CONFLICT(month) DO UPDATE SET
			base_salary_cents = excluded.base_salary_cents,
			updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
	`, string(month), salaryCents)
	if err != nil {
		return domain.MonthlyPeriod{}, fmt.Errorf("set base salary %s: %w", month, err)
	}
	return r.GetPeriod(ctx, month)
}

func (r *IncomeRepository) CreateVariableIncome(ctx context.Context, inc domain.VariableIncome) (domain.VariableIncome, error) {
	if err := r.EnsurePeriod(ctx, inc.Month); err != nil {
		return domain.VariableIncome{}, err
	}

	res, err := r.db.ExecContext(ctx, `
		INSERT INTO variable_incomes (
			month, description, amount_base_cents,
			original_currency, original_amount_cents, exchange_rate,
			income_date, source
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, string(inc.Month), inc.Description, inc.AmountBaseCents,
		inc.OriginalCurrency, inc.OriginalAmountCents, inc.ExchangeRate,
		inc.IncomeDate, string(inc.Source))
	if err != nil {
		return domain.VariableIncome{}, fmt.Errorf("insert variable income: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.VariableIncome{}, fmt.Errorf("variable income last insert id: %w", err)
	}
	return r.GetVariableIncomeByID(ctx, id)
}

func (r *IncomeRepository) GetVariableIncomeByID(ctx context.Context, id int64) (domain.VariableIncome, error) {
	var inc domain.VariableIncome
	var m, src string
	var origCur sql.NullString
	var origAmt sql.NullInt64
	var exRate sql.NullFloat64

	err := r.db.QueryRowContext(ctx, `
		SELECT id, month, description, amount_base_cents,
		       original_currency, original_amount_cents, exchange_rate,
		       income_date, source, created_at
		FROM variable_incomes
		WHERE id = ?
	`, id).Scan(
		&inc.ID, &m, &inc.Description, &inc.AmountBaseCents,
		&origCur, &origAmt, &exRate,
		&inc.IncomeDate, &src, &inc.CreatedAt,
	)
	if err != nil {
		return domain.VariableIncome{}, mapNotFound(err, fmt.Sprintf("variable income %d not found", id))
	}
	inc.Month = domain.Month(m)
	inc.Source = domain.Source(src)
	if origCur.Valid {
		v := origCur.String
		inc.OriginalCurrency = &v
	}
	if origAmt.Valid {
		v := origAmt.Int64
		inc.OriginalAmountCents = &v
	}
	if exRate.Valid {
		v := exRate.Float64
		inc.ExchangeRate = &v
	}
	return inc, nil
}

func (r *IncomeRepository) UpdateVariableIncome(ctx context.Context, inc domain.VariableIncome) (domain.VariableIncome, error) {
	if err := r.EnsurePeriod(ctx, inc.Month); err != nil {
		return domain.VariableIncome{}, err
	}

	res, err := r.db.ExecContext(ctx, `
		UPDATE variable_incomes
		SET month = ?, description = ?, amount_base_cents = ?,
		    original_currency = ?, original_amount_cents = ?, exchange_rate = ?,
		    income_date = ?
		WHERE id = ?
	`, string(inc.Month), inc.Description, inc.AmountBaseCents,
		inc.OriginalCurrency, inc.OriginalAmountCents, inc.ExchangeRate,
		inc.IncomeDate, inc.ID)
	if err != nil {
		return domain.VariableIncome{}, fmt.Errorf("update variable income %d: %w", inc.ID, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.VariableIncome{}, domain.NotFoundErrorf("variable income %d not found", inc.ID)
	}
	return r.GetVariableIncomeByID(ctx, inc.ID)
}

func (r *IncomeRepository) DeleteVariableIncome(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM variable_incomes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete variable income %d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.NotFoundErrorf("variable income %d not found", id)
	}
	return nil
}

func (r *IncomeRepository) ListVariableIncomes(ctx context.Context, month domain.Month) ([]domain.VariableIncome, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, month, description, amount_base_cents,
		       original_currency, original_amount_cents, exchange_rate,
		       income_date, source, created_at
		FROM variable_incomes
		WHERE month = ?
		ORDER BY income_date DESC, id DESC
	`, string(month))
	if err != nil {
		return nil, fmt.Errorf("list variable incomes %s: %w", month, err)
	}
	defer rows.Close()

	list := []domain.VariableIncome{}
	for rows.Next() {
		var inc domain.VariableIncome
		var m, src string
		var origCur sql.NullString
		var origAmt sql.NullInt64
		var exRate sql.NullFloat64
		if err := rows.Scan(
			&inc.ID, &m, &inc.Description, &inc.AmountBaseCents,
			&origCur, &origAmt, &exRate,
			&inc.IncomeDate, &src, &inc.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan variable income: %w", err)
		}
		inc.Month = domain.Month(m)
		inc.Source = domain.Source(src)
		if origCur.Valid {
			v := origCur.String
			inc.OriginalCurrency = &v
		}
		if origAmt.Valid {
			v := origAmt.Int64
			inc.OriginalAmountCents = &v
		}
		if exRate.Valid {
			v := exRate.Float64
			inc.ExchangeRate = &v
		}
		list = append(list, inc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate variable incomes: %w", err)
	}
	return list, nil
}
