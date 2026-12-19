package domain

// Source indicates where a transaction was created.
type Source string

const (
	SourceWeb      Source = "web"
	SourceTelegram Source = "telegram"
)

// ValidateSource ensures source is empty (defaults to web), web, or telegram.
func NormalizeSource(s Source) (Source, error) {
	if s == "" {
		return SourceWeb, nil
	}
	if s != SourceWeb && s != SourceTelegram {
		return "", ValidationErrorf("invalid source %q (expected web or telegram)", s)
	}
	return s, nil
}

type Area struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
	IsSavings bool   `json:"is_savings"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type Item struct {
	ID        int64  `json:"id"`
	AreaID    int64  `json:"area_id"`
	AreaName  string `json:"area_name,omitempty"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AreaWithItems struct {
	Area
	Items []Item `json:"items"`
}

type MonthlyPeriod struct {
	Month           Month  `json:"month"`
	BaseSalaryCents int64  `json:"base_salary_cents"`
	Notes           string `json:"notes"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type VariableIncome struct {
	ID                  int64    `json:"id"`
	Month               Month    `json:"month"`
	Description         string   `json:"description"`
	AmountBaseCents     int64    `json:"amount_base_cents"`
	OriginalCurrency    *string  `json:"original_currency,omitempty"`
	OriginalAmountCents *int64   `json:"original_amount_cents,omitempty"`
	ExchangeRate        *float64 `json:"exchange_rate,omitempty"`
	IncomeDate          string   `json:"income_date"`
	Source              Source   `json:"source"`
	CreatedAt           string   `json:"created_at"`
}

type MonthlyIncomeSummary struct {
	Month               Month            `json:"month"`
	BaseSalaryCents     int64            `json:"base_salary_cents"`
	VariableTotalCents  int64            `json:"variable_total_cents"`
	TotalIncomeCents    int64            `json:"total_income_cents"`
	VariableIncomes     []VariableIncome `json:"variable_incomes"`
}

type BudgetEntry struct {
	ID            int64   `json:"id"`
	Month         Month   `json:"month"`
	ItemID        int64   `json:"item_id"`
	BudgetedCents int64   `json:"budgeted_cents"`
	IsPaid        bool    `json:"is_paid"`
	PaidAt        *string `json:"paid_at,omitempty"`
	UpdatedAt     string  `json:"updated_at"`
}

type Expense struct {
	ID                  int64    `json:"id"`
	Month               Month    `json:"month"`
	ItemID              int64    `json:"item_id"`
	ItemName            string   `json:"item_name,omitempty"`
	AreaID              int64    `json:"area_id,omitempty"`
	AreaName            string   `json:"area_name,omitempty"`
	Description         string   `json:"description"`
	AmountBaseCents     int64    `json:"amount_base_cents"`
	OriginalCurrency    *string  `json:"original_currency,omitempty"`
	OriginalAmountCents *int64   `json:"original_amount_cents,omitempty"`
	ExchangeRate        *float64 `json:"exchange_rate,omitempty"`
	ExpenseDate         string   `json:"expense_date"`
	Source              Source   `json:"source"`
	CreatedAt           string   `json:"created_at"`
}

type AlertLevel string

const (
	AlertNoBudget  AlertLevel = "no_budget"
	AlertOK        AlertLevel = "ok"
	AlertWarning80 AlertLevel = "warning_80"
	AlertExceeded  AlertLevel = "exceeded"
)

type ItemBudgetAlert struct {
	ItemID        int64      `json:"item_id"`
	ItemName      string     `json:"item_name"`
	AreaName      string     `json:"area_name"`
	Month         Month      `json:"month"`
	BudgetedCents int64      `json:"budgeted_cents"`
	SpentCents    int64      `json:"spent_cents"`
	ExceededCents int64      `json:"exceeded_cents"`
	PercentUsed   float64    `json:"percent_used"`
	Status        AlertLevel `json:"status"`
}

type CreateExpenseResult struct {
	Expense Expense         `json:"expense"`
	Alert   ItemBudgetAlert `json:"alert"`
}

type ItemMetric struct {
	ItemID        int64   `json:"item_id"`
	ItemName      string  `json:"item_name"`
	IsActive      bool    `json:"is_active"`
	HasBudget     bool    `json:"has_budget"`
	BudgetedCents int64   `json:"budgeted_cents"`
	SpentCents    int64   `json:"spent_cents"`
	PendingCents  int64   `json:"pending_cents"`
	VarianceCents int64   `json:"variance_cents"` // spent - budgeted (>0 means over budget)
	PercentUsed   float64 `json:"percent_used"`
	IsPaid        bool    `json:"is_paid"`
	PaidAt        *string `json:"paid_at,omitempty"`
}

type AreaMetric struct {
	AreaID        int64        `json:"area_id"`
	AreaName      string       `json:"area_name"`
	IsSavings     bool         `json:"is_savings"`
	BudgetedCents int64        `json:"budgeted_cents"`
	SpentCents    int64        `json:"spent_cents"`
	PendingCents  int64        `json:"pending_cents"`
	VarianceCents int64        `json:"variance_cents"`
	PercentUsed   float64      `json:"percent_used"`
	Items         []ItemMetric `json:"items"`
}

type MonthlyDashboard struct {
	Month                        Month        `json:"month"`
	BaseCurrency                 string       `json:"base_currency"`
	BaseSalaryCents              int64        `json:"base_salary_cents"`
	VariableIncomeCents          int64        `json:"variable_income_cents"`
	TotalIncomeCents             int64        `json:"total_income_cents"`
	TotalSpentCents              int64        `json:"total_spent_cents"`
	CurrentBalanceCents          int64        `json:"current_balance_cents"`
	TotalBudgetedCents           int64        `json:"total_budgeted_cents"`
	PendingExpensesCents         int64        `json:"pending_expenses_cents"`
	ProjectedClosingBalanceCents int64        `json:"projected_closing_balance_cents"`
	Areas                        []AreaMetric `json:"areas"`
}

type EvolutionPoint struct {
	Month               Month    `json:"month"`
	BaseSalaryCents     int64    `json:"base_salary_cents"`
	VariableIncomeCents int64    `json:"variable_income_cents"`
	TotalIncomeCents    int64    `json:"total_income_cents"`
	TotalSpentCents     int64    `json:"total_spent_cents"`
	NetBalanceCents     int64    `json:"net_balance_cents"`
	IncomeDeltaPct      *float64 `json:"income_delta_pct,omitempty"`
	SpentDeltaPct       *float64 `json:"spent_delta_pct,omitempty"`
}

type SavingsPoint struct {
	Month          Month  `json:"month"`
	SavedBaseCents int64  `json:"saved_base_cents"`
	SavedUSDCents  *int64 `json:"saved_usd_cents,omitempty"`
}

type SavingsOverview struct {
	BaseCurrency          string         `json:"base_currency"`
	HasSavingsAreas       bool           `json:"has_savings_areas"`
	HasUSDConversion      bool           `json:"has_usd_conversion"`
	TotalSavedBaseCents   int64          `json:"total_saved_base_cents"`
	TotalSavedUSDCents    *int64         `json:"total_saved_usd_cents,omitempty"`
	CurrentMonthBaseCents int64          `json:"current_month_base_cents"`
	CurrentMonthUSDCents  *int64         `json:"current_month_usd_cents,omitempty"`
	Series                []SavingsPoint `json:"series"`
}

type BurnRateDay struct {
	Day             int    `json:"day"`
	Date            string `json:"date"`
	DailySpentCents int64  `json:"daily_spent_cents"`
	CumSpentCents   int64  `json:"cum_spent_cents"`
}

type MonthlyBurnRate struct {
	Month               Month         `json:"month"`
	BaseCurrency        string        `json:"base_currency"`
	DaysInMonth         int           `json:"days_in_month"`
	DaysElapsed         int           `json:"days_elapsed"`
	DaysRemaining       int           `json:"days_remaining"`
	TotalSpentCents     int64         `json:"total_spent_cents"`
	BudgetedCents       int64         `json:"budgeted_cents"`
	DailyAverageCents   int64         `json:"daily_average_cents"`
	IdealDailyCents     int64         `json:"ideal_daily_cents"`
	RemainingDailyCents int64         `json:"remaining_daily_cents"`
	ProjectedMonthCents int64         `json:"projected_month_cents"`
	Points              []BurnRateDay `json:"points"`
}
