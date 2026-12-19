package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenPragmasAndIdempotentMigrations(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "nested", "budgeteate.db")

	conn, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer conn.Close()

	var journalMode string
	if err := conn.QueryRowContext(ctx, `PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if strings.ToLower(journalMode) != "wal" {
		t.Errorf("expected journal_mode=wal, got %q", journalMode)
	}

	var foreignKeys int
	if err := conn.QueryRowContext(ctx, `PRAGMA foreign_keys;`).Scan(&foreignKeys); err != nil {
		t.Fatalf("query foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Errorf("expected foreign_keys=1, got %d", foreignKeys)
	}

	if err := Migrate(ctx, conn); err != nil {
		t.Fatalf("first Migrate failed: %v", err)
	}
	if err := Migrate(ctx, conn); err != nil {
		t.Fatalf("second Migrate (idempotency) failed: %v", err)
	}

	var migCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&migCount); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if migCount != 2 {
		t.Errorf("expected 2 applied migrations, got %d", migCount)
	}
}

func TestInitialSchemaTablesAndConstraints(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "schema.db")

	conn, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer conn.Close()

	if err := Migrate(ctx, conn); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	expectedTables := []string{
		"schema_migrations",
		"areas",
		"items",
		"monthly_periods",
		"variable_incomes",
		"budget_entries",
		"expenses",
		"bot_state",
		"pending_actions",
	}
	for _, tbl := range expectedTables {
		var name string
		err := conn.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name=?`, tbl).Scan(&name)
		if err != nil {
			t.Fatalf("expected table %q to exist: %v", tbl, err)
		}
	}

	// Happy path inserts across the relational graph.
	res, err := conn.ExecContext(ctx, `INSERT INTO areas (name, sort_order) VALUES ('Vivienda', 1)`)
	if err != nil {
		t.Fatalf("insert area: %v", err)
	}
	areaID, _ := res.LastInsertId()

	res, err = conn.ExecContext(ctx, `INSERT INTO items (area_id, name, sort_order) VALUES (?, 'Alquiler', 1)`, areaID)
	if err != nil {
		t.Fatalf("insert item: %v", err)
	}
	itemID, _ := res.LastInsertId()

	if _, err := conn.ExecContext(ctx, `INSERT INTO monthly_periods (month, base_salary_cents) VALUES ('2026-12', 150000000)`); err != nil {
		t.Fatalf("insert monthly_period: %v", err)
	}

	if _, err := conn.ExecContext(ctx, `INSERT INTO budget_entries (month, item_id, budgeted_cents) VALUES ('2026-12', ?, 50000000)`, itemID); err != nil {
		t.Fatalf("insert budget_entry: %v", err)
	}

	if _, err := conn.ExecContext(ctx, `
		INSERT INTO expenses (month, item_id, description, amount_base_cents, expense_date, source)
		VALUES ('2026-12', ?, 'Alquiler diciembre', 50000000, '2026-12-05', 'telegram')
	`, itemID); err != nil {
		t.Fatalf("insert expense: %v", err)
	}

	if _, err := conn.ExecContext(ctx, `
		INSERT INTO variable_incomes (month, description, amount_base_cents, original_currency, original_amount_cents, exchange_rate, income_date, source)
		VALUES ('2026-12', 'Freelance USD', 12000000, 'USD', 10000, 1200.0, '2026-12-10', 'web')
	`); err != nil {
		t.Fatalf("insert multi-currency variable_income: %v", err)
	}

	// Constraint checks: each of these MUST fail.
	failingQueries := []struct {
		name string
		sql  string
		args []any
	}{
		{
			name: "duplicate area name case-insensitive",
			sql:  `INSERT INTO areas (name) VALUES ('vivienda')`,
		},
		{
			name: "duplicate budget_entry (month, item_id)",
			sql:  `INSERT INTO budget_entries (month, item_id, budgeted_cents) VALUES ('2026-12', ?, 1000)`,
			args: []any{itemID},
		},
		{
			name: "foreign key violation on expense item_id",
			sql:  `INSERT INTO expenses (month, item_id, description, amount_base_cents, expense_date) VALUES ('2026-12', 99999, 'Invalid', 1000, '2026-12-01')`,
		},
		{
			name: "invalid month format",
			sql:  `INSERT INTO monthly_periods (month) VALUES ('2026-13')`,
		},
		{
			name: "non-positive expense amount",
			sql:  `INSERT INTO expenses (month, item_id, description, amount_base_cents, expense_date) VALUES ('2026-12', ?, 'Cero', 0, '2026-12-01')`,
			args: []any{itemID},
		},
		{
			name: "incomplete multi-currency fields",
			sql:  `INSERT INTO expenses (month, item_id, description, amount_base_cents, original_currency, expense_date) VALUES ('2026-12', ?, 'Parcial', 1000, 'USD', '2026-12-01')`,
			args: []any{itemID},
		},
		{
			name: "invalid pending_action status",
			sql:  `INSERT INTO pending_actions (id, chat_id, action_type, payload_json, summary, status, expires_at) VALUES ('a1', 1, 'delete_expense', '{}', 'Borrar', 'unknown', '2026-12-31T00:00:00Z')`,
		},
		{
			name: "non-positive savings_usd_rate",
			sql:  `INSERT INTO areas (name, is_savings, savings_usd_rate) VALUES ('Ahorro inválido', 1, 0)`,
		},
	}

	for _, tc := range failingQueries {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := conn.ExecContext(ctx, tc.sql, tc.args...); err == nil {
				t.Fatalf("expected constraint error for %q, got nil", tc.name)
			}
		})
	}
}
