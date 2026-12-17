package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

const pendingActionTTL = 15 * time.Minute

// Action type constants persisted in pending_actions.
const (
	ActionDeleteExpense     = "delete_expense"
	ActionUpdateExpense     = "update_expense"
	ActionUpsertBudgetEntry = "upsert_budget_entry"
	ActionCreateItem        = "create_item"
)

type DeleteExpensePayload struct {
	ExpenseID int64  `json:"expense_id"`
	Reason    string `json:"reason,omitempty"`
}

type UpdateExpensePayload struct {
	ExpenseID       int64    `json:"expense_id"`
	ItemID          *int64   `json:"item_id,omitempty"`
	Description     *string  `json:"description,omitempty"`
	AmountBaseCents *int64   `json:"amount_base_cents,omitempty"`
	ExpenseDate     *string  `json:"expense_date,omitempty"`
}

type UpsertBudgetEntryPayload struct {
	Month         string `json:"month"`
	ItemID        int64  `json:"item_id"`
	BudgetedCents int64  `json:"budgeted_cents"`
}

type CreateItemPayload struct {
	AreaID int64  `json:"area_id"`
	Name   string `json:"name"`
}

type FinancialDeps struct {
	Catalog  *service.CatalogService
	Income   *service.IncomeService
	Budget   *service.BudgetService
	Expenses *service.ExpenseService
	Metrics  *service.MetricsService
	Pending  *repository.PendingActionRepository
}

// RegisterFinancialTools registers all read, direct-write, and confirmable proposal tools.
func RegisterFinancialTools(reg *Registry, deps FinancialDeps) {
	registerReadTools(reg, deps)
	registerDirectWriteTools(reg, deps)
	registerProposalTools(reg, deps)
}

func registerReadTools(reg *Registry, deps FinancialDeps) {
	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "list_areas_and_items",
			Description: "Lista todas las áreas activas y sus ítems con IDs para clasificar gastos o consultar el catálogo.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		func(ctx context.Context, _ ToolContext, _ json.RawMessage) (ToolOutput, error) {
			areas, err := deps.Catalog.ListAreasWithItems(ctx, false)
			if err != nil {
				return ToolOutput{}, err
			}
			return ToolOutput{Data: map[string]any{"areas": areas}}, nil
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "get_monthly_summary",
			Description: "Obtiene el resumen completo del mes: sueldo, ingresos variables, total ingresos, gastos reales, saldo actual, gastos pendientes, proyección de cierre y desglose por área/ítem.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"month": map[string]any{
						"type":        "string",
						"description": "Mes en formato YYYY-MM. Si se omite, usa el mes actual.",
					},
				},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				Month string `json:"month"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			month := strings.TrimSpace(args.Month)
			if month == "" {
				month = string(domain.CurrentMonth(tctx.Now, tctx.Location))
			}

			dash, err := deps.Metrics.GetMonthlyDashboard(ctx, month)
			if err != nil {
				return ToolOutput{}, err
			}
			return ToolOutput{Data: formatDashboardForAI(dash)}, nil
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "list_expenses",
			Description: "Lista gastos registrados filtrados por mes, área, ítem o texto en la descripción.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"month":     map[string]any{"type": "string", "description": "Mes YYYY-MM (opcional; por defecto mes actual)"},
					"item_name": map[string]any{"type": "string", "description": "Nombre parcial del ítem (opcional)"},
					"query":     map[string]any{"type": "string", "description": "Texto a buscar en descripción/ítem/área (opcional)"},
					"limit":     map[string]any{"type": "integer", "description": "Cantidad máxima de gastos a devolver (por defecto 20)"},
				},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				Month    string `json:"month"`
				ItemName string `json:"item_name"`
				Query    string `json:"query"`
				Limit    int    `json:"limit"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			month := strings.TrimSpace(args.Month)
			if month == "" {
				month = string(domain.CurrentMonth(tctx.Now, tctx.Location))
			}
			limit := args.Limit
			if limit <= 0 || limit > 50 {
				limit = 20
			}

			filter := service.ExpenseListFilter{
				Month: month,
				Query: strings.TrimSpace(args.Query),
				Limit: limit,
			}
			if strings.TrimSpace(args.ItemName) != "" {
				matches, err := deps.Catalog.FindItemsByName(ctx, args.ItemName)
				if err != nil {
					return ToolOutput{}, err
				}
				if len(matches) == 1 {
					filter.ItemID = matches[0].ID
				} else if filter.Query == "" {
					filter.Query = strings.TrimSpace(args.ItemName)
				}
			}

			expenses, err := deps.Expenses.ListExpenses(ctx, filter)
			if err != nil {
				return ToolOutput{}, err
			}
			out := make([]map[string]any, 0, len(expenses))
			for _, e := range expenses {
				row := map[string]any{
					"id":           e.ID,
					"date":         e.ExpenseDate,
					"area":         e.AreaName,
					"item":         e.ItemName,
					"item_id":      e.ItemID,
					"description":  e.Description,
					"amount":       domain.CentsToDecimal(e.AmountBaseCents),
					"currency":     tctx.BaseCurrency,
					"source":       e.Source,
				}
				if e.OriginalCurrency != nil && e.OriginalAmountCents != nil && e.ExchangeRate != nil {
					row["original_currency"] = *e.OriginalCurrency
					row["original_amount"] = domain.CentsToDecimal(*e.OriginalAmountCents)
					row["exchange_rate"] = *e.ExchangeRate
				}
				out = append(out, row)
			}
			return ToolOutput{Data: map[string]any{"month": month, "count": len(out), "expenses": out}}, nil
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "get_evolution_metrics",
			Description: "Obtiene la evolución mes a mes de ingresos, gastos y saldo neto para analizar tendencias.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"end_month": map[string]any{"type": "string", "description": "Mes final YYYY-MM (opcional; por defecto mes actual)"},
					"months":    map[string]any{"type": "integer", "description": "Cantidad de meses hacia atrás (por defecto 6, máximo 24)"},
				},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				EndMonth string `json:"end_month"`
				Months   int    `json:"months"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			endMonth := strings.TrimSpace(args.EndMonth)
			if endMonth == "" {
				endMonth = string(domain.CurrentMonth(tctx.Now, tctx.Location))
			}
			count := args.Months
			if count <= 0 || count > 24 {
				count = 6
			}
			series, err := deps.Metrics.GetEvolutionSeries(ctx, endMonth, count)
			if err != nil {
				return ToolOutput{}, err
			}
			points := make([]map[string]any, 0, len(series))
			for _, pt := range series {
				points = append(points, map[string]any{
					"month":            pt.Month,
					"total_income":     domain.CentsToDecimal(pt.TotalIncomeCents),
					"total_spent":      domain.CentsToDecimal(pt.TotalSpentCents),
					"net_balance":      domain.CentsToDecimal(pt.NetBalanceCents),
					"income_delta_pct": pt.IncomeDeltaPct,
					"spent_delta_pct":  pt.SpentDeltaPct,
				})
			}
			return ToolOutput{Data: map[string]any{"currency": tctx.BaseCurrency, "series": points}}, nil
		},
	))
}

func registerDirectWriteTools(reg *Registry, deps FinancialDeps) {
	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "add_expense",
			Description: "Registra un gasto directamente cuando el ítem y monto son claros. Acepta moneda base o moneda extranjera con cotización.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"item_id":           map[string]any{"type": "integer", "description": "ID exacto del ítem del catálogo"},
					"item_name":         map[string]any{"type": "string", "description": "Nombre del ítem si no se pasó item_id"},
					"description":       map[string]any{"type": "string", "description": "Concepto breve del gasto (ej. 'Alfajor', 'Compra semanal')"},
					"amount":            map[string]any{"type": "number", "description": "Monto en moneda base (ej. 1000 para $1000). Omitir si se pasa moneda extranjera + cotización."},
					"original_currency": map[string]any{"type": "string", "description": "Código ISO-3 opcional si el gasto fue en otra moneda (ej. USD)"},
					"original_amount":   map[string]any{"type": "number", "description": "Monto original en moneda extranjera (ej. 15.5)"},
					"exchange_rate":     map[string]any{"type": "number", "description": "Cotización aplicada a moneda base (ej. 1200)"},
					"expense_date":      map[string]any{"type": "string", "description": "Fecha YYYY-MM-DD (opcional; por defecto hoy)"},
				},
				"required": []string{"description"},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				ItemID           int64   `json:"item_id"`
				ItemName         string  `json:"item_name"`
				Description      string  `json:"description"`
				Amount           float64 `json:"amount"`
				OriginalCurrency string  `json:"original_currency"`
				OriginalAmount   float64 `json:"original_amount"`
				ExchangeRate     float64 `json:"exchange_rate"`
				ExpenseDate      string  `json:"expense_date"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}

			itemID, err := resolveItemID(ctx, deps.Catalog, args.ItemID, args.ItemName)
			if err != nil {
				return ToolOutput{}, err
			}

			amountBaseCents, err := domain.DecimalToCents(args.Amount)
			if err != nil {
				return ToolOutput{}, err
			}

			var foreign *domain.ForeignAmount
			if strings.TrimSpace(args.OriginalCurrency) != "" {
				origCents, convErr := domain.DecimalToCents(args.OriginalAmount)
				if convErr != nil {
					return ToolOutput{}, convErr
				}
				foreign = &domain.ForeignAmount{
					Currency:     args.OriginalCurrency,
					AmountCents:  origCents,
					ExchangeRate: args.ExchangeRate,
				}
			}

			res, err := deps.Expenses.CreateExpense(ctx, service.ExpenseInput{
				ItemID:          itemID,
				Description:     args.Description,
				AmountBaseCents: amountBaseCents,
				Foreign:         foreign,
				ExpenseDate:     args.ExpenseDate,
				Source:          domain.SourceTelegram,
			})
			if err != nil {
				return ToolOutput{}, err
			}

			alertMsg := formatBudgetAlertMessage(res.Alert, tctx.BaseCurrency)
			data := map[string]any{
				"expense_id":   res.Expense.ID,
				"description":  res.Expense.Description,
				"area":         res.Expense.AreaName,
				"item":         res.Expense.ItemName,
				"amount":       domain.CentsToDecimal(res.Expense.AmountBaseCents),
				"currency":     tctx.BaseCurrency,
				"date":         res.Expense.ExpenseDate,
				"alert_status": res.Alert.Status,
				"percent_used": res.Alert.PercentUsed,
				"item_spent":   domain.CentsToDecimal(res.Alert.SpentCents),
				"item_budget":  domain.CentsToDecimal(res.Alert.BudgetedCents),
			}
			if alertMsg != "" {
				data["alert_message"] = alertMsg
			}

			out := ToolOutput{
				Data: data,
				UndoActions: []UndoAction{
					{
						ResourceType: "expense",
						ResourceID:   res.Expense.ID,
						Label:        fmt.Sprintf("%s (%s %.2f)", res.Expense.Description, tctx.BaseCurrency, domain.CentsToDecimal(res.Expense.AmountBaseCents)),
					},
				},
			}
			if alertMsg != "" {
				out.BudgetAlerts = []BudgetAlertNote{{
					Level:   res.Alert.Status,
					Message: alertMsg,
				}}
			}
			return out, nil
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "add_variable_income",
			Description: "Registra un ingreso extra/variable en el mes (ej. freelance, bono, venta). Acepta moneda base o moneda extranjera con cotización.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"description":       map[string]any{"type": "string", "description": "Descripción del ingreso extra"},
					"amount":            map[string]any{"type": "number", "description": "Monto en moneda base"},
					"original_currency": map[string]any{"type": "string", "description": "Moneda extranjera ISO-3 opcional (ej. USD)"},
					"original_amount":   map[string]any{"type": "number", "description": "Monto en moneda extranjera"},
					"exchange_rate":     map[string]any{"type": "number", "description": "Cotización aplicada"},
					"income_date":       map[string]any{"type": "string", "description": "Fecha YYYY-MM-DD (opcional; por defecto hoy)"},
				},
				"required": []string{"description"},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				Description      string  `json:"description"`
				Amount           float64 `json:"amount"`
				OriginalCurrency string  `json:"original_currency"`
				OriginalAmount   float64 `json:"original_amount"`
				ExchangeRate     float64 `json:"exchange_rate"`
				IncomeDate       string  `json:"income_date"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}

			amountBaseCents, err := domain.DecimalToCents(args.Amount)
			if err != nil {
				return ToolOutput{}, err
			}

			var foreign *domain.ForeignAmount
			if strings.TrimSpace(args.OriginalCurrency) != "" {
				origCents, convErr := domain.DecimalToCents(args.OriginalAmount)
				if convErr != nil {
					return ToolOutput{}, convErr
				}
				foreign = &domain.ForeignAmount{
					Currency:     args.OriginalCurrency,
					AmountCents:  origCents,
					ExchangeRate: args.ExchangeRate,
				}
			}

			inc, err := deps.Income.AddVariableIncome(ctx, service.VariableIncomeInput{
				Description:     args.Description,
				AmountBaseCents: amountBaseCents,
				Foreign:         foreign,
				IncomeDate:      args.IncomeDate,
				Source:          domain.SourceTelegram,
			})
			if err != nil {
				return ToolOutput{}, err
			}

			return ToolOutput{
				Data: map[string]any{
					"variable_income_id": inc.ID,
					"description":        inc.Description,
					"amount":             domain.CentsToDecimal(inc.AmountBaseCents),
					"currency":           tctx.BaseCurrency,
					"date":               inc.IncomeDate,
				},
				UndoActions: []UndoAction{
					{
						ResourceType: "variable_income",
						ResourceID:   inc.ID,
						Label:        fmt.Sprintf("%s (%s %.2f)", inc.Description, tctx.BaseCurrency, domain.CentsToDecimal(inc.AmountBaseCents)),
					},
				},
			}, nil
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "set_monthly_salary",
			Description: "Define o actualiza el sueldo base del mes (ingreso mensual fijo).",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"month":  map[string]any{"type": "string", "description": "Mes YYYY-MM (opcional; por defecto mes actual)"},
					"amount": map[string]any{"type": "number", "description": "Sueldo mensual en moneda base"},
				},
				"required": []string{"amount"},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				Month  string  `json:"month"`
				Amount float64 `json:"amount"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			month := strings.TrimSpace(args.Month)
			if month == "" {
				month = string(domain.CurrentMonth(tctx.Now, tctx.Location))
			}
			cents, err := domain.DecimalToCents(args.Amount)
			if err != nil {
				return ToolOutput{}, err
			}
			period, err := deps.Income.SetBaseSalary(ctx, month, cents)
			if err != nil {
				return ToolOutput{}, err
			}
			return ToolOutput{
				Data: map[string]any{
					"month":       period.Month,
					"base_salary": domain.CentsToDecimal(period.BaseSalaryCents),
					"currency":    tctx.BaseCurrency,
				},
			}, nil
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "mark_item_paid",
			Description: "Marca o desmarca un ítem presupuestado del mes como pagado (si está pagado, deja de contar en gastos pendientes).",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"month":     map[string]any{"type": "string", "description": "Mes YYYY-MM (opcional; por defecto mes actual)"},
					"item_id":   map[string]any{"type": "integer", "description": "ID del ítem"},
					"item_name": map[string]any{"type": "string", "description": "Nombre del ítem si no se pasó item_id"},
					"is_paid":   map[string]any{"type": "boolean", "description": "true para marcar pagado, false para reabrir"},
				},
				"required": []string{"is_paid"},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				Month    string `json:"month"`
				ItemID   int64  `json:"item_id"`
				ItemName string `json:"item_name"`
				IsPaid   bool   `json:"is_paid"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			month := strings.TrimSpace(args.Month)
			if month == "" {
				month = string(domain.CurrentMonth(tctx.Now, tctx.Location))
			}
			itemID, err := resolveItemID(ctx, deps.Catalog, args.ItemID, args.ItemName)
			if err != nil {
				return ToolOutput{}, err
			}
			entry, err := deps.Budget.SetItemPaid(ctx, month, itemID, args.IsPaid)
			if err != nil {
				return ToolOutput{}, err
			}
			dash, err := deps.Metrics.GetMonthlyDashboard(ctx, month)
			if err != nil {
				return ToolOutput{}, err
			}
			return ToolOutput{
				Data: map[string]any{
					"month":                     entry.Month,
					"item_id":                   entry.ItemID,
					"is_paid":                   entry.IsPaid,
					"new_pending_expenses":      domain.CentsToDecimal(dash.PendingExpensesCents),
					"new_projected_closing":     domain.CentsToDecimal(dash.ProjectedClosingBalanceCents),
					"currency":                  tctx.BaseCurrency,
				},
			}, nil
		},
	))
}

func registerProposalTools(reg *Registry, deps FinancialDeps) {
	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "propose_delete_expense",
			Description: "Propone eliminar un gasto existente y solicita confirmación explícita al usuario antes de borrarlo.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"expense_id": map[string]any{"type": "integer", "description": "ID del gasto a eliminar"},
					"reason":     map[string]any{"type": "string", "description": "Motivo breve (opcional)"},
				},
				"required": []string{"expense_id"},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args DeleteExpensePayload
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			exp, err := deps.Expenses.GetExpenseByID(ctx, args.ExpenseID)
			if err != nil {
				return ToolOutput{}, err
			}
			summary := fmt.Sprintf("Eliminar gasto #%d: %s — %s %.2f (%s / %s, %s)",
				exp.ID, exp.Description, tctx.BaseCurrency, domain.CentsToDecimal(exp.AmountBaseCents),
				exp.AreaName, exp.ItemName, exp.ExpenseDate)
			return createPendingProposal(ctx, deps.Pending, tctx, ActionDeleteExpense, args, summary)
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "propose_update_expense",
			Description: "Propone editar un gasto existente (monto, descripción, ítem o fecha) y solicita confirmación explícita al usuario.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"expense_id":   map[string]any{"type": "integer", "description": "ID del gasto a modificar"},
					"item_id":      map[string]any{"type": "integer", "description": "Nuevo ID de ítem (opcional)"},
					"description":  map[string]any{"type": "string", "description": "Nueva descripción (opcional)"},
					"amount":       map[string]any{"type": "number", "description": "Nuevo monto en moneda base (opcional)"},
					"expense_date": map[string]any{"type": "string", "description": "Nueva fecha YYYY-MM-DD (opcional)"},
					"summary":      map[string]any{"type": "string", "description": "Resumen claro del cambio para confirmar con el usuario"},
				},
				"required": []string{"expense_id", "summary"},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				ExpenseID   int64    `json:"expense_id"`
				ItemID      *int64   `json:"item_id"`
				Description *string  `json:"description"`
				Amount      *float64 `json:"amount"`
				ExpenseDate *string  `json:"expense_date"`
				Summary     string   `json:"summary"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			if _, err := deps.Expenses.GetExpenseByID(ctx, args.ExpenseID); err != nil {
				return ToolOutput{}, err
			}
			payload := UpdateExpensePayload{
				ExpenseID:   args.ExpenseID,
				ItemID:      args.ItemID,
				Description: args.Description,
				ExpenseDate: args.ExpenseDate,
			}
			if args.Amount != nil {
				cents, err := domain.DecimalToCents(*args.Amount)
				if err != nil {
					return ToolOutput{}, err
				}
				payload.AmountBaseCents = &cents
			}
			summary := strings.TrimSpace(args.Summary)
			if summary == "" {
				summary = fmt.Sprintf("Modificar gasto #%d", args.ExpenseID)
			}
			return createPendingProposal(ctx, deps.Pending, tctx, ActionUpdateExpense, payload, summary)
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "propose_upsert_budget_entry",
			Description: "Propone definir o modificar el monto presupuestado de un ítem para un mes y solicita confirmación explícita al usuario.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"month":           map[string]any{"type": "string", "description": "Mes YYYY-MM (opcional; por defecto mes actual)"},
					"item_id":         map[string]any{"type": "integer", "description": "ID del ítem"},
					"budgeted_amount": map[string]any{"type": "number", "description": "Monto presupuestado en moneda base"},
					"summary":         map[string]any{"type": "string", "description": "Resumen claro para confirmar con el usuario"},
				},
				"required": []string{"item_id", "budgeted_amount"},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				Month          string  `json:"month"`
				ItemID         int64   `json:"item_id"`
				BudgetedAmount float64 `json:"budgeted_amount"`
				Summary        string  `json:"summary"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			month := strings.TrimSpace(args.Month)
			if month == "" {
				month = string(domain.CurrentMonth(tctx.Now, tctx.Location))
			}
			if _, err := domain.ParseMonth(month); err != nil {
				return ToolOutput{}, err
			}
			item, err := deps.Catalog.GetItemByID(ctx, args.ItemID)
			if err != nil {
				return ToolOutput{}, err
			}
			cents, err := domain.DecimalToCents(args.BudgetedAmount)
			if err != nil {
				return ToolOutput{}, err
			}
			summary := strings.TrimSpace(args.Summary)
			if summary == "" {
				summary = fmt.Sprintf("Presupuestar %s / %s en %s %.2f para %s",
					item.AreaName, item.Name, tctx.BaseCurrency, domain.CentsToDecimal(cents), month)
			}
			payload := UpsertBudgetEntryPayload{
				Month:         month,
				ItemID:        item.ID,
				BudgetedCents: cents,
			}
			return createPendingProposal(ctx, deps.Pending, tctx, ActionUpsertBudgetEntry, payload, summary)
		},
	))

	reg.Register(newFuncTool(
		ai.ToolDefinition{
			Name:        "propose_create_item",
			Description: "Propone crear un nuevo ítem dentro de un área existente y solicita confirmación explícita al usuario.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"area_id": map[string]any{"type": "integer", "description": "ID del área existente"},
					"name":    map[string]any{"type": "string", "description": "Nombre del nuevo ítem"},
					"summary": map[string]any{"type": "string", "description": "Resumen para confirmar"},
				},
				"required": []string{"area_id", "name"},
			},
		},
		func(ctx context.Context, tctx ToolContext, raw json.RawMessage) (ToolOutput, error) {
			var args struct {
				AreaID  int64  `json:"area_id"`
				Name    string `json:"name"`
				Summary string `json:"summary"`
			}
			if err := json.Unmarshal(raw, &args); err != nil {
				return ToolOutput{}, fmt.Errorf("invalid arguments: %w", err)
			}
			name := strings.TrimSpace(args.Name)
			if name == "" || args.AreaID <= 0 {
				return ToolOutput{}, domain.ValidationErrorf("area_id and name are required")
			}
			summary := strings.TrimSpace(args.Summary)
			if summary == "" {
				summary = fmt.Sprintf("Crear nuevo ítem %q en área #%d", name, args.AreaID)
			}
			payload := CreateItemPayload{AreaID: args.AreaID, Name: name}
			return createPendingProposal(ctx, deps.Pending, tctx, ActionCreateItem, payload, summary)
		},
	))
}

func createPendingProposal(
	ctx context.Context,
	repo *repository.PendingActionRepository,
	tctx ToolContext,
	actionType string,
	payload any,
	summary string,
) (ToolOutput, error) {
	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return ToolOutput{}, fmt.Errorf("marshal pending payload: %w", err)
	}
	id := uuid.NewString()[:8]
	act := repository.PendingAction{
		ID:          id,
		ChatID:      tctx.ChatID,
		ActionType:  actionType,
		PayloadJSON: string(rawPayload),
		Summary:     summary,
		Status:      repository.PendingStatusPending,
		ExpiresAt:   tctx.Now.UTC().Add(pendingActionTTL),
	}
	if err := repo.Create(ctx, act); err != nil {
		return ToolOutput{}, err
	}

	return ToolOutput{
		Data: map[string]any{
			"requires_confirmation": true,
			"action_id":             id,
			"action_type":           actionType,
			"summary":               summary,
		},
		PendingConfirmations: []PendingConfirmation{
			{
				ActionID:   id,
				ActionType: actionType,
				Summary:    summary,
			},
		},
	}, nil
}

func resolveItemID(ctx context.Context, catalog *service.CatalogService, itemID int64, itemName string) (int64, error) {
	if itemID > 0 {
		return itemID, nil
	}
	name := strings.TrimSpace(itemName)
	if name == "" {
		return 0, domain.ValidationErrorf("debes indicar item_id o item_name")
	}
	matches, err := catalog.FindItemsByName(ctx, name)
	if err != nil {
		return 0, err
	}
	if len(matches) == 1 {
		return matches[0].ID, nil
	}
	if len(matches) == 0 {
		return 0, domain.NotFoundErrorf("no existe un ítem activo llamado %q; consultá el catálogo o preguntale al usuario", name)
	}
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, fmt.Sprintf("%s/%s (id=%d)", m.AreaName, m.Name, m.ID))
	}
	return 0, domain.ValidationErrorf("ítem ambiguo %q; coincidencias: %s", name, strings.Join(names, ", "))
}

func formatBudgetAlertMessage(alert domain.ItemBudgetAlert, currency string) string {
	switch alert.Status {
	case domain.AlertExceeded:
		return fmt.Sprintf("🚨 Superaste el presupuesto de %s (%s): llevás %s %.2f de %s %.2f (excedido por %s %.2f).",
			alert.ItemName, alert.AreaName,
			currency, domain.CentsToDecimal(alert.SpentCents),
			currency, domain.CentsToDecimal(alert.BudgetedCents),
			currency, domain.CentsToDecimal(alert.ExceededCents))
	case domain.AlertWarning80:
		return fmt.Sprintf("⚠️ Estás al %.1f%% del presupuesto de %s (%s): llevás %s %.2f de %s %.2f.",
			alert.PercentUsed, alert.ItemName, alert.AreaName,
			currency, domain.CentsToDecimal(alert.SpentCents),
			currency, domain.CentsToDecimal(alert.BudgetedCents))
	default:
		return ""
	}
}

func formatDashboardForAI(dash domain.MonthlyDashboard) map[string]any {
	areas := make([]map[string]any, 0, len(dash.Areas))
	for _, a := range dash.Areas {
		items := make([]map[string]any, 0, len(a.Items))
		for _, it := range a.Items {
			items = append(items, map[string]any{
				"item_id":      it.ItemID,
				"name":         it.ItemName,
				"has_budget":   it.HasBudget,
				"budgeted":     domain.CentsToDecimal(it.BudgetedCents),
				"spent":        domain.CentsToDecimal(it.SpentCents),
				"pending":      domain.CentsToDecimal(it.PendingCents),
				"variance":     domain.CentsToDecimal(it.VarianceCents),
				"percent_used": it.PercentUsed,
				"is_paid":      it.IsPaid,
			})
		}
		areas = append(areas, map[string]any{
			"area_id":      a.AreaID,
			"name":         a.AreaName,
			"budgeted":     domain.CentsToDecimal(a.BudgetedCents),
			"spent":        domain.CentsToDecimal(a.SpentCents),
			"pending":      domain.CentsToDecimal(a.PendingCents),
			"percent_used": a.PercentUsed,
			"items":        items,
		})
	}
	return map[string]any{
		"month":                     dash.Month,
		"currency":                  dash.BaseCurrency,
		"base_salary":               domain.CentsToDecimal(dash.BaseSalaryCents),
		"variable_income":           domain.CentsToDecimal(dash.VariableIncomeCents),
		"total_income":              domain.CentsToDecimal(dash.TotalIncomeCents),
		"total_spent":               domain.CentsToDecimal(dash.TotalSpentCents),
		"current_balance":           domain.CentsToDecimal(dash.CurrentBalanceCents),
		"total_budgeted":            domain.CentsToDecimal(dash.TotalBudgetedCents),
		"pending_expenses":          domain.CentsToDecimal(dash.PendingExpensesCents),
		"projected_closing_balance": domain.CentsToDecimal(dash.ProjectedClosingBalanceCents),
		"areas":                     areas,
	}
}
