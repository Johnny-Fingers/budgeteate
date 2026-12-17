package httpapi

import (
	"net/http"
	"strings"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

func (s *Server) handleGetMonthlyIncomes(w http.ResponseWriter, r *http.Request) {
	month := r.PathValue("month")
	summary, err := s.income.GetMonthlyIncomeSummary(r.Context(), month)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleSetMonthlySalary(w http.ResponseWriter, r *http.Request) {
	month := r.PathValue("month")
	var req struct {
		BaseSalaryCents int64 `json:"base_salary_cents"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	period, err := s.income.SetBaseSalary(r.Context(), month, req.BaseSalaryCents)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, period)
}

type variableIncomePayload struct {
	Description         string   `json:"description"`
	AmountBaseCents     int64    `json:"amount_base_cents"`
	OriginalCurrency    *string  `json:"original_currency"`
	OriginalAmountCents *int64   `json:"original_amount_cents"`
	ExchangeRate        *float64 `json:"exchange_rate"`
	IncomeDate          string   `json:"income_date"`
}

func (p variableIncomePayload) toForeign() *domain.ForeignAmount {
	if p.OriginalCurrency == nil && p.OriginalAmountCents == nil && p.ExchangeRate == nil {
		return nil
	}
	f := &domain.ForeignAmount{}
	if p.OriginalCurrency != nil {
		f.Currency = *p.OriginalCurrency
	}
	if p.OriginalAmountCents != nil {
		f.AmountCents = *p.OriginalAmountCents
	}
	if p.ExchangeRate != nil {
		f.ExchangeRate = *p.ExchangeRate
	}
	return f
}

func (s *Server) handleAddVariableIncome(w http.ResponseWriter, r *http.Request) {
	month, err := domain.ParseMonth(r.PathValue("month"))
	if err != nil {
		s.writeDomainError(w, err)
		return
	}

	var req variableIncomePayload
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	incDate := strings.TrimSpace(req.IncomeDate)
	if incDate == "" {
		today := domain.FormatDateToday(s.nowFn(), s.cfg.Finance.Location)
		if domain.Month(today[:7]) == month {
			incDate = today
		} else {
			incDate = string(month) + "-01"
		}
	}

	created, err := s.income.AddVariableIncome(r.Context(), service.VariableIncomeInput{
		Description:     req.Description,
		AmountBaseCents: req.AmountBaseCents,
		Foreign:         req.toForeign(),
		IncomeDate:      incDate,
		Source:          domain.SourceWeb,
	})
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateVariableIncome(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		s.writeDomainError(w, err)
		return
	}

	var req variableIncomePayload
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := s.income.UpdateVariableIncome(r.Context(), id, service.VariableIncomeInput{
		Description:     req.Description,
		AmountBaseCents: req.AmountBaseCents,
		Foreign:         req.toForeign(),
		IncomeDate:      req.IncomeDate,
	})
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteVariableIncome(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	if err := s.income.DeleteVariableIncome(r.Context(), id); err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}
