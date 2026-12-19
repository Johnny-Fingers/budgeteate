package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
)

func (s *Server) handleMonthlyMetrics(w http.ResponseWriter, r *http.Request) {
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	if month == "" {
		month = string(domain.CurrentMonth(s.nowFn(), s.cfg.Finance.Location))
	}

	dash, err := s.metrics.GetMonthlyDashboard(r.Context(), month)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dash)
}

func (s *Server) handleEvolutionMetrics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	endMonth := strings.TrimSpace(q.Get("end_month"))
	if endMonth == "" {
		endMonth = string(domain.CurrentMonth(s.nowFn(), s.cfg.Finance.Location))
	}

	months := 12
	if rawMonths := strings.TrimSpace(q.Get("months")); rawMonths != "" {
		parsed, err := strconv.Atoi(rawMonths)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid months query parameter")
			return
		}
		months = parsed
	}

	series, err := s.metrics.GetEvolutionSeries(r.Context(), endMonth, months)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"base_currency": s.cfg.Finance.BaseCurrency,
		"end_month":     endMonth,
		"months":        months,
		"series":        series,
	})
}

func (s *Server) handleSavingsMetrics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	endMonth := strings.TrimSpace(q.Get("end_month"))
	if endMonth == "" {
		endMonth = string(domain.CurrentMonth(s.nowFn(), s.cfg.Finance.Location))
	}

	months := 6
	if rawMonths := strings.TrimSpace(q.Get("months")); rawMonths != "" {
		parsed, err := strconv.Atoi(rawMonths)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid months query parameter")
			return
		}
		months = parsed
	}

	overview, err := s.metrics.GetSavingsOverview(r.Context(), endMonth, months)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}

func (s *Server) handleBurnRateMetrics(w http.ResponseWriter, r *http.Request) {
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	if month == "" {
		month = string(domain.CurrentMonth(s.nowFn(), s.cfg.Finance.Location))
	}

	burn, err := s.metrics.GetMonthlyBurnRate(r.Context(), month, s.nowFn(), s.cfg.Finance.Location)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, burn)
}
