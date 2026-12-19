package httpapi

import (
	"net/http"
	"strconv"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

type expensePayload struct {
	ItemID              int64    `json:"item_id"`
	Description         string   `json:"description"`
	AmountBaseCents     int64    `json:"amount_base_cents"`
	OriginalCurrency    *string  `json:"original_currency"`
	OriginalAmountCents *int64   `json:"original_amount_cents"`
	ExchangeRate        *float64 `json:"exchange_rate"`
	ExpenseDate         string   `json:"expense_date"`
}

func (p expensePayload) toForeign() *domain.ForeignAmount {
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

func (s *Server) handleListExpenses(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := service.ExpenseListFilter{
		Month:           q.Get("month"),
		Query:           q.Get("q"),
		IncludeInactive: q.Get("include_inactive") == "true",
	}

	if rawArea := q.Get("area_id"); rawArea != "" {
		id, err := strconv.ParseInt(rawArea, 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "invalid area_id query parameter")
			return
		}
		filter.AreaID = id
	}
	if rawItem := q.Get("item_id"); rawItem != "" {
		id, err := strconv.ParseInt(rawItem, 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "invalid item_id query parameter")
			return
		}
		filter.ItemID = id
	}
	if rawLimit := q.Get("limit"); rawLimit != "" {
		lim, err := strconv.Atoi(rawLimit)
		if err != nil || lim <= 0 {
			writeError(w, http.StatusBadRequest, "invalid limit query parameter")
			return
		}
		filter.Limit = lim
	}

	expenses, err := s.expenses.ListExpenses(r.Context(), filter)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"expenses": expenses})
}

func (s *Server) handleCreateExpense(w http.ResponseWriter, r *http.Request) {
	var req expensePayload
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := s.expenses.CreateExpense(r.Context(), service.ExpenseInput{
		ItemID:          req.ItemID,
		Description:     req.Description,
		AmountBaseCents: req.AmountBaseCents,
		Foreign:         req.toForeign(),
		ExpenseDate:     req.ExpenseDate,
		Source:          domain.SourceWeb,
	})
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) handleUpdateExpense(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		s.writeDomainError(w, err)
		return
	}

	var req expensePayload
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := s.expenses.UpdateExpense(r.Context(), id, service.ExpenseInput{
		ItemID:          req.ItemID,
		Description:     req.Description,
		AmountBaseCents: req.AmountBaseCents,
		Foreign:         req.toForeign(),
		ExpenseDate:     req.ExpenseDate,
	})
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteExpense(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	if err := s.expenses.DeleteExpense(r.Context(), id); err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}
