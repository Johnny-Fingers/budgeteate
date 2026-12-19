package service

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/db"
	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
)

type testEnv struct {
	conn     *sql.DB
	catalog  *CatalogService
	income   *IncomeService
	budget   *BudgetService
	expenses *ExpenseService
	metrics  *MetricsService
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	loc, _ := time.LoadLocation("America/Argentina/Buenos_Aires")
	catRepo := repository.NewCatalogRepository(conn)
	incRepo := repository.NewIncomeRepository(conn)
	budRepo := repository.NewBudgetRepository(conn)
	expRepo := repository.NewExpenseRepository(conn)
	metRepo := repository.NewMetricsRepository(conn)

	return &testEnv{
		conn:     conn,
		catalog:  NewCatalogService(catRepo),
		income:   NewIncomeService(incRepo, "ARS", loc),
		budget:   NewBudgetService(budRepo),
		expenses: NewExpenseService(expRepo, budRepo, "ARS", loc),
		metrics:  NewMetricsService(metRepo, "ARS"),
	}
}

func TestCatalogService(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	vivienda, err := env.catalog.CreateArea(ctx, "Vivienda", 1)
	if err != nil {
		t.Fatalf("CreateArea: %v", err)
	}
	if _, err := env.catalog.CreateArea(ctx, "  vivienda ", 2); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("expected ErrDuplicate for case-insensitive area, got %v", err)
	}

	alquiler, err := env.catalog.CreateItem(ctx, vivienda.ID, "Alquiler", 1)
	if err != nil {
		t.Fatalf("CreateItem alquiler: %v", err)
	}
	luz, err := env.catalog.CreateItem(ctx, vivienda.ID, "Servicio Eléctrico", 2)
	if err != nil {
		t.Fatalf("CreateItem luz: %v", err)
	}
	if _, err := env.catalog.CreateItem(ctx, vivienda.ID, "ALQUILER", 3); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("expected ErrDuplicate for item, got %v", err)
	}

	// Accent-folded search.
	found, err := env.catalog.FindItemsByName(ctx, "electrico")
	if err != nil || len(found) != 1 || found[0].ID != luz.ID {
		t.Fatalf("expected FindItemsByName('electrico') to return luz, got %+v (err=%v)", found, err)
	}

	// Archive alquiler and ensure active list hides it while includeInactive shows it.
	if err := env.catalog.ArchiveItem(ctx, alquiler.ID); err != nil {
		t.Fatalf("ArchiveItem: %v", err)
	}
	activeTree, err := env.catalog.ListAreasWithItems(ctx, false)
	if err != nil || len(activeTree) != 1 || len(activeTree[0].Items) != 1 {
		t.Fatalf("expected 1 active item, got %+v (err=%v)", activeTree, err)
	}
	allTree, err := env.catalog.ListAreasWithItems(ctx, true)
	if err != nil || len(allTree) != 1 || len(allTree[0].Items) != 2 {
		t.Fatalf("expected 2 total items with inactive, got %+v (err=%v)", allTree, err)
	}
}

func TestCatalogServiceUpdateAreaAndItem(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	strPtr := func(v string) *string { return &v }
	intPtr := func(v int) *int { return &v }
	int64Ptr := func(v int64) *int64 { return &v }
	boolPtr := func(v bool) *bool { return &v }

	vivienda, err := env.catalog.CreateArea(ctx, "Vivienda", 5)
	if err != nil {
		t.Fatalf("CreateArea vivienda: %v", err)
	}
	servicios, err := env.catalog.CreateArea(ctx, "Servicios", 10)
	if err != nil {
		t.Fatalf("CreateArea servicios: %v", err)
	}

	// Partial rename of area preserves sort_order and is_active.
	renamedArea, err := env.catalog.UpdateArea(ctx, vivienda.ID, UpdateAreaInput{
		Name: strPtr("  Hogar "),
	})
	if err != nil {
		t.Fatalf("UpdateArea rename: %v", err)
	}
	if renamedArea.Name != "Hogar" || renamedArea.SortOrder != 5 || !renamedArea.IsActive {
		t.Fatalf("unexpected updated area: %+v", renamedArea)
	}

	// Duplicate area name fails with ErrDuplicate.
	if _, err := env.catalog.UpdateArea(ctx, vivienda.ID, UpdateAreaInput{
		Name: strPtr("servicios"),
	}); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("expected ErrDuplicate renaming area to existing name, got %v", err)
	}

	// Empty payload / blank name / invalid id / unknown id fail appropriately.
	if _, err := env.catalog.UpdateArea(ctx, vivienda.ID, UpdateAreaInput{}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty area update, got %v", err)
	}
	if _, err := env.catalog.UpdateArea(ctx, vivienda.ID, UpdateAreaInput{Name: strPtr("   ")}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for blank area name, got %v", err)
	}
	if _, err := env.catalog.UpdateArea(ctx, 9999, UpdateAreaInput{Name: strPtr("Otra")}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unknown area, got %v", err)
	}

	// Renaming an archived area preserves is_active=false.
	if err := env.catalog.ArchiveArea(ctx, servicios.ID); err != nil {
		t.Fatalf("ArchiveArea: %v", err)
	}
	renamedArchived, err := env.catalog.UpdateArea(ctx, servicios.ID, UpdateAreaInput{Name: strPtr("Servicios Públicos")})
	if err != nil {
		t.Fatalf("UpdateArea archived: %v", err)
	}
	if renamedArchived.IsActive || renamedArchived.SortOrder != 10 {
		t.Fatalf("expected archived area to keep is_active=false and sort_order=10, got %+v", renamedArchived)
	}
	// Explicit reactivation works.
	reactivated, err := env.catalog.UpdateArea(ctx, servicios.ID, UpdateAreaInput{IsActive: boolPtr(true)})
	if err != nil || !reactivated.IsActive {
		t.Fatalf("expected reactivated area, got %+v (err=%v)", reactivated, err)
	}

	// Create items and test partial rename + move area + validation + duplicate.
	luz, err := env.catalog.CreateItem(ctx, vivienda.ID, "Luz", 3)
	if err != nil {
		t.Fatalf("CreateItem luz: %v", err)
	}
	gas, err := env.catalog.CreateItem(ctx, vivienda.ID, "Gas", 4)
	if err != nil {
		t.Fatalf("CreateItem gas: %v", err)
	}

	renamedItem, err := env.catalog.UpdateItem(ctx, luz.ID, UpdateItemInput{
		Name: strPtr("  Electricidad "),
	})
	if err != nil {
		t.Fatalf("UpdateItem rename: %v", err)
	}
	if renamedItem.Name != "Electricidad" || renamedItem.AreaID != vivienda.ID || renamedItem.SortOrder != 3 || !renamedItem.IsActive {
		t.Fatalf("unexpected updated item: %+v", renamedItem)
	}

	// Duplicate item within same area fails with ErrDuplicate.
	if _, err := env.catalog.UpdateItem(ctx, luz.ID, UpdateItemInput{
		Name: strPtr("gas"),
	}); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("expected ErrDuplicate renaming item to sibling name, got %v", err)
	}

	// Move item to another area and change sort order while keeping name.
	movedItem, err := env.catalog.UpdateItem(ctx, gas.ID, UpdateItemInput{
		AreaID:    int64Ptr(servicios.ID),
		SortOrder: intPtr(1),
	})
	if err != nil {
		t.Fatalf("UpdateItem move area: %v", err)
	}
	if movedItem.AreaID != servicios.ID || movedItem.AreaName != "Servicios Públicos" || movedItem.Name != "Gas" || movedItem.SortOrder != 1 {
		t.Fatalf("unexpected moved item: %+v", movedItem)
	}

	// Empty update / blank name / invalid area_id / unknown id fail appropriately.
	if _, err := env.catalog.UpdateItem(ctx, luz.ID, UpdateItemInput{}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty item update, got %v", err)
	}
	if _, err := env.catalog.UpdateItem(ctx, luz.ID, UpdateItemInput{Name: strPtr(" ")}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for blank item name, got %v", err)
	}
	if _, err := env.catalog.UpdateItem(ctx, luz.ID, UpdateItemInput{AreaID: int64Ptr(0)}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid area_id, got %v", err)
	}
	if _, err := env.catalog.UpdateItem(ctx, luz.ID, UpdateItemInput{AreaID: int64Ptr(9999)}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for non-existent area_id, got %v", err)
	}
	if _, err := env.catalog.UpdateItem(ctx, 9999, UpdateItemInput{Name: strPtr("Agua")}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unknown item, got %v", err)
	}
}

func TestIncomeService(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	// Empty month returns zeros.
	empty, err := env.income.GetMonthlyIncomeSummary(ctx, "2026-12")
	if err != nil {
		t.Fatalf("GetMonthlyIncomeSummary empty: %v", err)
	}
	if empty.TotalIncomeCents != 0 || len(empty.VariableIncomes) != 0 {
		t.Fatalf("expected zero summary, got %+v", empty)
	}

	// Set salary: ARS 1.500.000,00
	if _, err := env.income.SetBaseSalary(ctx, "2026-12", 1500000_00); err != nil {
		t.Fatalf("SetBaseSalary: %v", err)
	}
	// Add base variable income: ARS 200.000,00
	v1, err := env.income.AddVariableIncome(ctx, VariableIncomeInput{
		Description:     "Bono",
		AmountBaseCents: 200000_00,
		IncomeDate:      "2026-12-05",
		Source:          domain.SourceWeb,
	})
	if err != nil {
		t.Fatalf("AddVariableIncome base: %v", err)
	}
	// Add USD variable income: USD 100 @ 1200 = ARS 120.000,00
	v2, err := env.income.AddVariableIncome(ctx, VariableIncomeInput{
		Description: "Freelance USD",
		Foreign: &domain.ForeignAmount{
			Currency:     "USD",
			AmountCents:  100_00,
			ExchangeRate: 1200.0,
		},
		IncomeDate: "2026-12-10",
		Source:     domain.SourceTelegram,
	})
	if err != nil {
		t.Fatalf("AddVariableIncome USD: %v", err)
	}
	if v2.AmountBaseCents != 120000_00 || v2.OriginalCurrency == nil || *v2.OriginalCurrency != "USD" {
		t.Fatalf("unexpected USD variable income: %+v", v2)
	}

	sum, err := env.income.GetMonthlyIncomeSummary(ctx, "2026-12")
	if err != nil {
		t.Fatalf("GetMonthlyIncomeSummary: %v", err)
	}
	wantTotal := int64(1500000_00 + 200000_00 + 120000_00)
	if sum.TotalIncomeCents != wantTotal || sum.VariableTotalCents != 320000_00 {
		t.Fatalf("expected total=%d var=32000000, got %+v", wantTotal, sum)
	}

	// Delete v1 and verify recalculated summary.
	if err := env.income.DeleteVariableIncome(ctx, v1.ID); err != nil {
		t.Fatalf("DeleteVariableIncome: %v", err)
	}
	sum2, _ := env.income.GetMonthlyIncomeSummary(ctx, "2026-12")
	if sum2.TotalIncomeCents != 1620000_00 {
		t.Fatalf("expected total=162000000 after delete, got %d", sum2.TotalIncomeCents)
	}
}

func TestBudgetServiceAndClone(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	area, _ := env.catalog.CreateArea(ctx, "Vivienda", 1)
	alquiler, _ := env.catalog.CreateItem(ctx, area.ID, "Alquiler", 1)
	luz, _ := env.catalog.CreateItem(ctx, area.ID, "Luz", 2)
	viejo, _ := env.catalog.CreateItem(ctx, area.ID, "Cable Viejo", 3)

	_, err := env.budget.UpsertBudgetEntry(ctx, "2026-11", alquiler.ID, 500000_00)
	if err != nil {
		t.Fatalf("UpsertBudgetEntry alquiler: %v", err)
	}
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-11", luz.ID, 40000_00)
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-11", viejo.ID, 15000_00)

	// Mark alquiler paid in Nov and archive viejo.
	paidEntry, err := env.budget.SetItemPaid(ctx, "2026-11", alquiler.ID, true)
	if err != nil || !paidEntry.IsPaid || paidEntry.PaidAt == nil {
		t.Fatalf("expected paid entry with paid_at, got %+v (err=%v)", paidEntry, err)
	}
	_ = env.catalog.ArchiveItem(ctx, viejo.ID)

	// Pre-populate luz in Dec with a new amount before cloning with overwrite=false.
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", luz.ID, 45000_00)

	cloned, err := env.budget.ClonePreviousMonth(ctx, "2026-12", false)
	if err != nil {
		t.Fatalf("ClonePreviousMonth: %v", err)
	}
	if cloned != 1 { // only alquiler copied; luz skipped, viejo archived
		t.Fatalf("expected 1 cloned entry, got %d", cloned)
	}

	decEntries, _ := env.budget.ListByMonth(ctx, "2026-12")
	if len(decEntries) != 2 {
		t.Fatalf("expected 2 entries in Dec, got %d", len(decEntries))
	}
	for _, e := range decEntries {
		if e.IsPaid || e.PaidAt != nil {
			t.Errorf("cloned entry must start unpaid: %+v", e)
		}
		if e.ItemID == luz.ID && e.BudgetedCents != 45000_00 {
			t.Errorf("overwrite=false should keep luz=4500000, got %d", e.BudgetedCents)
		}
		if e.ItemID == alquiler.ID && e.BudgetedCents != 500000_00 {
			t.Errorf("expected cloned alquiler=50000000, got %d", e.BudgetedCents)
		}
	}

	// Unmark Nov alquiler as unpaid -> paid_at becomes nil.
	unpaid, err := env.budget.SetItemPaid(ctx, "2026-11", alquiler.ID, false)
	if err != nil || unpaid.IsPaid || unpaid.PaidAt != nil {
		t.Fatalf("expected unpaid entry with nil paid_at, got %+v (err=%v)", unpaid, err)
	}
}

func TestExpenseServiceAndAlerts(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	area, _ := env.catalog.CreateArea(ctx, "Alimentación", 1)
	super, _ := env.catalog.CreateItem(ctx, area.ID, "Supermercado", 1)
	kiosco, _ := env.catalog.CreateItem(ctx, area.ID, "Kiosco", 2)

	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", super.ID, 100000_00)

	// 1. 50% -> ok
	r1, err := env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          super.ID,
		Description:     "Compra semanal",
		AmountBaseCents: 50000_00,
		ExpenseDate:     "2026-12-03",
		Source:          domain.SourceTelegram,
	})
	if err != nil {
		t.Fatalf("CreateExpense 1: %v", err)
	}
	if r1.Alert.Status != domain.AlertOK || r1.Alert.PercentUsed != 50.0 {
		t.Fatalf("expected ok 50%%, got %+v", r1.Alert)
	}

	// 2. +35% = 85% -> warning_80
	r2, err := env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          super.ID,
		Description:     "Verdulería",
		AmountBaseCents: 35000_00,
		ExpenseDate:     "2026-12-10",
		Source:          domain.SourceTelegram,
	})
	if err != nil {
		t.Fatalf("CreateExpense 2: %v", err)
	}
	if r2.Alert.Status != domain.AlertWarning80 || r2.Alert.PercentUsed != 85.0 {
		t.Fatalf("expected warning_80 85%%, got %+v", r2.Alert)
	}

	// 3. +USD 25 @ 1000 = +25.000 -> total 110.000 -> exceeded by 10.000
	r3, err := env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:      super.ID,
		Description: "Importados USD",
		Foreign: &domain.ForeignAmount{
			Currency:     "USD",
			AmountCents:  25_00,
			ExchangeRate: 1000.0,
		},
		ExpenseDate: "2026-12-12",
		Source:      domain.SourceWeb,
	})
	if err != nil {
		t.Fatalf("CreateExpense 3 USD: %v", err)
	}
	if r3.Alert.Status != domain.AlertExceeded || r3.Alert.ExceededCents != 10000_00 {
		t.Fatalf("expected exceeded by 1000000, got %+v", r3.Alert)
	}

	// 4. Unbudgeted item -> no_budget
	r4, err := env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          kiosco.ID,
		Description:     "Alfajor",
		AmountBaseCents: 1000_00,
		ExpenseDate:     "2026-12-16",
		Source:          domain.SourceTelegram,
	})
	if err != nil {
		t.Fatalf("CreateExpense 4: %v", err)
	}
	if r4.Alert.Status != domain.AlertNoBudget {
		t.Fatalf("expected no_budget, got %+v", r4.Alert)
	}

	// 5. Filter by query & month.
	list, err := env.expenses.ListExpenses(ctx, ExpenseListFilter{Month: "2026-12", Query: "alfajor"})
	if err != nil || len(list) != 1 || list[0].ID != r4.Expense.ID {
		t.Fatalf("expected filter to match alfajor, got %+v (err=%v)", list, err)
	}

	// 6. Update expense date across months and verify month changes.
	moved, err := env.expenses.UpdateExpense(ctx, r4.Expense.ID, ExpenseInput{
		ItemID:          kiosco.ID,
		Description:     "Alfajor noviembre",
		AmountBaseCents: 1000_00,
		ExpenseDate:     "2026-11-30",
	})
	if err != nil || moved.Month != "2026-11" {
		t.Fatalf("expected expense moved to 2026-11, got %+v (err=%v)", moved, err)
	}
}

func TestListExpensesExcludesArchivedAreasByDefault(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	activa, _ := env.catalog.CreateArea(ctx, "Vivienda", 1)
	alquiler, _ := env.catalog.CreateItem(ctx, activa.ID, "Alquiler", 1)

	archivada, _ := env.catalog.CreateArea(ctx, "Vieja", 2)
	viejoItem, _ := env.catalog.CreateItem(ctx, archivada.ID, "Suscripción", 1)

	eAct, err := env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          alquiler.ID,
		Description:     "Pago alquiler",
		AmountBaseCents: 450000_00,
		ExpenseDate:     "2026-12-16",
	})
	if err != nil {
		t.Fatalf("CreateExpense active: %v", err)
	}
	if _, err := env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          viejoItem.ID,
		Description:     "Cargo viejo",
		AmountBaseCents: 15000_00,
		ExpenseDate:     "2026-12-17",
	}); err != nil {
		t.Fatalf("CreateExpense archived: %v", err)
	}

	if err := env.catalog.ArchiveArea(ctx, archivada.ID); err != nil {
		t.Fatalf("ArchiveArea: %v", err)
	}

	// Default listing returns only active areas.
	activeOnly, err := env.expenses.ListExpenses(ctx, ExpenseListFilter{Month: "2026-12"})
	if err != nil {
		t.Fatalf("ListExpenses default: %v", err)
	}
	if len(activeOnly) != 1 || activeOnly[0].ID != eAct.Expense.ID {
		t.Fatalf("expected only active area expense, got %+v", activeOnly)
	}

	// Explicit IncludeInactive returns both.
	all, err := env.expenses.ListExpenses(ctx, ExpenseListFilter{Month: "2026-12", IncludeInactive: true})
	if err != nil {
		t.Fatalf("ListExpenses include inactive: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 expenses with IncludeInactive=true, got %d", len(all))
	}
}

func TestMetricsDashboardAndEvolution(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	vivienda, _ := env.catalog.CreateArea(ctx, "Vivienda", 1)
	alquiler, _ := env.catalog.CreateItem(ctx, vivienda.ID, "Alquiler", 1)
	luz, _ := env.catalog.CreateItem(ctx, vivienda.ID, "Luz", 2)

	consumo, _ := env.catalog.CreateArea(ctx, "Consumo", 2)
	super, _ := env.catalog.CreateItem(ctx, consumo.ID, "Supermercado", 1)
	ropa, _ := env.catalog.CreateItem(ctx, consumo.ID, "Ropa", 2)
	kiosco, _ := env.catalog.CreateItem(ctx, consumo.ID, "Kiosco", 3)

	// Month 2026-12 setup:
	// Income: salary 1.000.000 + variable 200.000 = 1.200.000
	_, _ = env.income.SetBaseSalary(ctx, "2026-12", 1000000_00)
	_, _ = env.income.AddVariableIncome(ctx, VariableIncomeInput{
		Description:     "Extra",
		AmountBaseCents: 200000_00,
		IncomeDate:      "2026-12-05",
	})

	// Budgets:
	// Alquiler: 500.000 (spent 0, unpaid -> pending 500.000)
	// Luz: 40.000 (spent 35.000, PAID -> pending 0)
	// Super: 100.000 (spent 120.000, unpaid -> pending 0, variance +20.000)
	// Ropa: 20.000 (spent 10.000, unpaid -> pending 10.000)
	// Kiosco: no budget (spent 1.000 -> pending 0, still counted in total spent)
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", alquiler.ID, 500000_00)
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", luz.ID, 40000_00)
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", super.ID, 100000_00)
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", ropa.ID, 20000_00)

	_, _ = env.expenses.CreateExpense(ctx, ExpenseInput{ItemID: luz.ID, Description: "Boleta luz", AmountBaseCents: 35000_00, ExpenseDate: "2026-12-04"})
	_, _ = env.budget.SetItemPaid(ctx, "2026-12", luz.ID, true)
	_, _ = env.expenses.CreateExpense(ctx, ExpenseInput{ItemID: super.ID, Description: "Súper", AmountBaseCents: 120000_00, ExpenseDate: "2026-12-06"})
	_, _ = env.expenses.CreateExpense(ctx, ExpenseInput{ItemID: ropa.ID, Description: "Remera", AmountBaseCents: 10000_00, ExpenseDate: "2026-12-07"})
	_, _ = env.expenses.CreateExpense(ctx, ExpenseInput{ItemID: kiosco.ID, Description: "Alfajor", AmountBaseCents: 1000_00, ExpenseDate: "2026-12-08"})

	dash, err := env.metrics.GetMonthlyDashboard(ctx, "2026-12")
	if err != nil {
		t.Fatalf("GetMonthlyDashboard: %v", err)
	}

	if dash.TotalIncomeCents != 1200000_00 {
		t.Errorf("TotalIncomeCents: want 120000000, got %d", dash.TotalIncomeCents)
	}
	if dash.TotalSpentCents != 166000_00 {
		t.Errorf("TotalSpentCents: want 16600000, got %d", dash.TotalSpentCents)
	}
	if dash.CurrentBalanceCents != 1034000_00 {
		t.Errorf("CurrentBalanceCents: want 103400000, got %d", dash.CurrentBalanceCents)
	}
	if dash.PendingExpensesCents != 510000_00 {
		t.Errorf("PendingExpensesCents: want 51000000 (500k alquiler + 10k ropa), got %d", dash.PendingExpensesCents)
	}
	if dash.ProjectedClosingBalanceCents != 524000_00 {
		t.Errorf("ProjectedClosingBalanceCents: want 52400000, got %d", dash.ProjectedClosingBalanceCents)
	}

	// Verify item-level specifics.
	itemMap := make(map[int64]domain.ItemMetric)
	for _, a := range dash.Areas {
		for _, it := range a.Items {
			itemMap[it.ItemID] = it
		}
	}
	if itemMap[luz.ID].PendingCents != 0 || !itemMap[luz.ID].IsPaid {
		t.Errorf("luz should have pending=0 and is_paid=true: %+v", itemMap[luz.ID])
	}
	if itemMap[ropa.ID].PendingCents != 10000_00 {
		t.Errorf("ropa should have pending=1000000: %+v", itemMap[ropa.ID])
	}
	if itemMap[super.ID].PendingCents != 0 || itemMap[super.ID].VarianceCents != 20000_00 {
		t.Errorf("super should have pending=0 and variance=+2000000: %+v", itemMap[super.ID])
	}
	if itemMap[kiosco.ID].SpentCents != 1000_00 || itemMap[kiosco.ID].HasBudget {
		t.Errorf("kiosco should appear as unbudgeted with spent=100000: %+v", itemMap[kiosco.ID])
	}

	// Evolution series test: populate 2026-10 (leave 2026-11 empty) and fetch 4 months ending 2026-12.
	_, _ = env.income.SetBaseSalary(ctx, "2026-10", 800000_00)
	_, _ = env.expenses.CreateExpense(ctx, ExpenseInput{ItemID: alquiler.ID, Description: "Alquiler oct", AmountBaseCents: 400000_00, ExpenseDate: "2026-10-05"})

	series, err := env.metrics.GetEvolutionSeries(ctx, "2026-12", 4)
	if err != nil {
		t.Fatalf("GetEvolutionSeries: %v", err)
	}
	if len(series) != 4 {
		t.Fatalf("expected 4 points, got %d", len(series))
	}
	// 2026-09 (0), 2026-10 (800k/400k), 2026-11 (0/0, delta -100%), 2026-12 (1200k/166k, delta nil because prev=0)
	if series[0].Month != "2026-09" || series[0].TotalIncomeCents != 0 {
		t.Errorf("unexpected point 0: %+v", series[0])
	}
	if series[1].Month != "2026-10" || series[1].TotalIncomeCents != 800000_00 || series[1].NetBalanceCents != 400000_00 {
		t.Errorf("unexpected point 1: %+v", series[1])
	}
	if series[2].Month != "2026-11" || series[2].TotalIncomeCents != 0 || series[2].IncomeDeltaPct == nil || *series[2].IncomeDeltaPct != -100.0 {
		t.Errorf("unexpected point 2: %+v", series[2])
	}
	if series[3].Month != "2026-12" || series[3].TotalIncomeCents != 1200000_00 || series[3].TotalSpentCents != 166000_00 {
		t.Errorf("unexpected point 3: %+v", series[3])
	}
}

func TestMonthlyDashboardIncludesEmptyActiveAreas(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)

	a1, err := env.catalog.CreateArea(ctx, "Vivienda", 1)
	if err != nil {
		t.Fatalf("CreateArea Vivienda: %v", err)
	}
	a2, err := env.catalog.CreateArea(ctx, "Alimentación", 2)
	if err != nil {
		t.Fatalf("CreateArea Alimentación: %v", err)
	}

	dash, err := env.metrics.GetMonthlyDashboard(ctx, "2026-12")
	if err != nil {
		t.Fatalf("GetMonthlyDashboard: %v", err)
	}
	if len(dash.Areas) != 2 {
		t.Fatalf("expected 2 empty active areas in dashboard, got %d: %+v", len(dash.Areas), dash.Areas)
	}
	if dash.Areas[0].AreaID != a1.ID || len(dash.Areas[0].Items) != 0 || dash.Areas[1].AreaID != a2.ID || len(dash.Areas[1].Items) != 0 {
		t.Fatalf("unexpected empty areas payload: %+v", dash.Areas)
	}
}

func TestSavingsOverviewAndBurnRateMetrics(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)
	loc, _ := time.LoadLocation("America/Argentina/Buenos_Aires")

	boolPtr := func(v bool) *bool { return &v }

	// Create one savings area and one regular consumption area.
	ahorro, err := env.catalog.CreateAreaWithOptions(ctx, CreateAreaInput{
		Name:      "Ahorro e Inversiones",
		SortOrder: 1,
		IsSavings: true,
	})
	if err != nil {
		t.Fatalf("CreateAreaWithOptions ahorro: %v", err)
	}
	if !ahorro.IsSavings {
		t.Fatalf("unexpected savings area: %+v", ahorro)
	}
	cedears, _ := env.catalog.CreateItem(ctx, ahorro.ID, "CEDEARs", 1)

	consumo, _ := env.catalog.CreateArea(ctx, "Consumo", 2)
	super, _ := env.catalog.CreateItem(ctx, consumo.ID, "Supermercado", 1)

	// Budgets in 2026-12: savings 300k, consumption 310k (so burn rate ideal daily = 10k/day in 31-day month).
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", cedears.ID, 300000_00)
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", super.ID, 310000_00)

	// Savings expenses with per-day exchange rates:
	// - Nov 2026: ARS 240.000 @ 1200 (base -> USD computed = USD 200.00)
	// - Dec 2026: ARS 120.000 @ 1200 (USD 100.00) + direct USD 50 @ 1300 (ARS 65.000, USD 50.00)
	//   => Dec total base = 185.000, Dec total USD = 150.00; Overall total base = 425.000, USD = 350.00
	_, err = env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          cedears.ID,
		Description:     "Ahorro nov",
		AmountBaseCents: 240000_00,
		Foreign: &domain.ForeignAmount{
			Currency:     "USD",
			ExchangeRate: 1200.0,
		},
		ExpenseDate: "2026-11-10",
	})
	if err != nil {
		t.Fatalf("CreateExpense ahorro nov: %v", err)
	}
	_, err = env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          cedears.ID,
		Description:     "Ahorro dic ARS con tasa del día",
		AmountBaseCents: 120000_00,
		Foreign: &domain.ForeignAmount{
			Currency:     "USD",
			ExchangeRate: 1200.0,
		},
		ExpenseDate: "2026-12-02",
	})
	if err != nil {
		t.Fatalf("CreateExpense ahorro dic ARS: %v", err)
	}
	_, err = env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:      cedears.ID,
		Description: "Compra USD directa",
		Foreign: &domain.ForeignAmount{
			Currency:     "USD",
			AmountCents:  50_00,
			ExchangeRate: 1300.0,
		},
		ExpenseDate: "2026-12-05",
	})
	if err != nil {
		t.Fatalf("CreateExpense ahorro dic USD: %v", err)
	}

	// Consumption expenses in Dec 2026: day 2 = 60k, day 5 = 40k => total 100k.
	_, _ = env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          super.ID,
		Description:     "Súper 1",
		AmountBaseCents: 60000_00,
		ExpenseDate:     "2026-12-02",
	})
	_, _ = env.expenses.CreateExpense(ctx, ExpenseInput{
		ItemID:          super.ID,
		Description:     "Súper 2",
		AmountBaseCents: 40000_00,
		ExpenseDate:     "2026-12-05",
	})

	// 1. Savings overview over 3 months ending 2026-12.
	sav, err := env.metrics.GetSavingsOverview(ctx, "2026-12", 3)
	if err != nil {
		t.Fatalf("GetSavingsOverview: %v", err)
	}
	if !sav.HasSavingsAreas || !sav.HasUSDConversion {
		t.Fatalf("expected HasSavingsAreas=true and HasUSDConversion=true, got %+v", sav)
	}
	if sav.TotalSavedBaseCents != 425000_00 || sav.TotalSavedUSDCents == nil || *sav.TotalSavedUSDCents != 350_00 {
		t.Fatalf("unexpected total savings: base=%d usd=%v", sav.TotalSavedBaseCents, sav.TotalSavedUSDCents)
	}
	if sav.CurrentMonthBaseCents != 185000_00 || sav.CurrentMonthUSDCents == nil || *sav.CurrentMonthUSDCents != 150_00 {
		t.Fatalf("unexpected current month savings: base=%d usd=%v", sav.CurrentMonthBaseCents, sav.CurrentMonthUSDCents)
	}
	if len(sav.Series) != 3 || sav.Series[1].SavedBaseCents != 240000_00 || *sav.Series[1].SavedUSDCents != 200_00 {
		t.Fatalf("unexpected savings series: %+v", sav.Series)
	}

	// 2. Burn rate on 2026-12-10 (10 days elapsed, 21 remaining):
	// Excludes savings (185k), counts only consumption (100k) and consumption budget (310k).
	nowDec10 := time.Date(2026, 12, 10, 15, 0, 0, 0, loc)
	burn, err := env.metrics.GetMonthlyBurnRate(ctx, "2026-12", nowDec10, loc)
	if err != nil {
		t.Fatalf("GetMonthlyBurnRate: %v", err)
	}
	if burn.DaysInMonth != 31 || burn.DaysElapsed != 10 || burn.DaysRemaining != 21 {
		t.Fatalf("unexpected burn days: %+v", burn)
	}
	if burn.TotalSpentCents != 100000_00 || burn.BudgetedCents != 310000_00 {
		t.Fatalf("expected non-savings spent=100k budget=310k, got spent=%d budget=%d", burn.TotalSpentCents, burn.BudgetedCents)
	}
	if burn.DailyAverageCents != 10000_00 || burn.IdealDailyCents != 10000_00 || burn.RemainingDailyCents != 10000_00 || burn.ProjectedMonthCents != 310000_00 {
		t.Fatalf("unexpected burn rate metrics: %+v", burn)
	}
	if len(burn.Points) != 10 || burn.Points[1].CumSpentCents != 60000_00 || burn.Points[4].CumSpentCents != 100000_00 || burn.Points[9].CumSpentCents != 100000_00 {
		t.Fatalf("unexpected burn cumulative points: %+v", burn.Points)
	}

	// 3. Toggling is_savings off works cleanly.
	turnedOff, err := env.catalog.UpdateArea(ctx, ahorro.ID, UpdateAreaInput{IsSavings: boolPtr(false)})
	if err != nil || turnedOff.IsSavings {
		t.Fatalf("expected is_savings=false, got %+v (err=%v)", turnedOff, err)
	}
}
