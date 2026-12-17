package httpapi

import (
	"net/http"
	"strings"
)

func (s *Server) handleUpsertBudgetEntry(w http.ResponseWriter, r *http.Request) {
	month := r.PathValue("month")
	itemID, err := parsePathInt64(r, "itemId")
	if err != nil {
		s.writeDomainError(w, err)
		return
	}

	var req struct {
		BudgetedCents int64 `json:"budgeted_cents"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	entry, err := s.budget.UpsertBudgetEntry(r.Context(), month, itemID, req.BudgetedCents)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

func (s *Server) handleSetItemPaid(w http.ResponseWriter, r *http.Request) {
	month := r.PathValue("month")
	itemID, err := parsePathInt64(r, "itemId")
	if err != nil {
		s.writeDomainError(w, err)
		return
	}

	var req struct {
		IsPaid bool `json:"is_paid"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	entry, err := s.budget.SetItemPaid(r.Context(), month, itemID, req.IsPaid)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

func (s *Server) handleDeleteBudgetEntry(w http.ResponseWriter, r *http.Request) {
	month := r.PathValue("month")
	itemID, err := parsePathInt64(r, "itemId")
	if err != nil {
		s.writeDomainError(w, err)
		return
	}

	if err := s.budget.DeleteBudgetEntry(r.Context(), month, itemID); err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "month": month, "item_id": itemID})
}

func (s *Server) handleCloneBudget(w http.ResponseWriter, r *http.Request) {
	targetMonth := r.PathValue("month")

	var req struct {
		SourceMonth string `json:"source_month"`
		Overwrite   bool   `json:"overwrite"`
	}
	if r.ContentLength != 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	var (
		cloned int
		err    error
	)
	if strings.TrimSpace(req.SourceMonth) == "" {
		cloned, err = s.budget.ClonePreviousMonth(r.Context(), targetMonth, req.Overwrite)
	} else {
		cloned, err = s.budget.CloneFromMonth(r.Context(), req.SourceMonth, targetMonth, req.Overwrite)
	}
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"month":          targetMonth,
		"cloned_entries": cloned,
	})
}
