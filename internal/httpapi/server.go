package httpapi

import (
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/config"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

type ServerDeps struct {
	Config        config.Config
	DB            *sql.DB
	Catalog       *service.CatalogService
	Income        *service.IncomeService
	Budget        *service.BudgetService
	Expenses      *service.ExpenseService
	Metrics       *service.MetricsService
	Backup        *service.BackupService
	StaticHandler http.Handler
	Logger        *slog.Logger
}

type Server struct {
	cfg           config.Config
	db            *sql.DB
	catalog       *service.CatalogService
	income        *service.IncomeService
	budget        *service.BudgetService
	expenses      *service.ExpenseService
	metrics       *service.MetricsService
	backup        *service.BackupService
	staticHandler http.Handler
	logger        *slog.Logger
	limiter       *loginRateLimiter
	nowFn         func() time.Time
	mux           *http.ServeMux
}

func NewServer(deps ServerDeps) *Server {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	s := &Server{
		cfg:           deps.Config,
		db:            deps.DB,
		catalog:       deps.Catalog,
		income:        deps.Income,
		budget:        deps.Budget,
		expenses:      deps.Expenses,
		metrics:       deps.Metrics,
		backup:        deps.Backup,
		staticHandler: deps.StaticHandler,
		logger:        logger,
		limiter:       newLoginRateLimiter(),
		nowFn:         time.Now,
		mux:           http.NewServeMux(),
	}

	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	// Public routes
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	s.mux.HandleFunc("GET /api/auth/me", s.handleAuthMe)

	// Catalog (areas & items)
	s.mux.HandleFunc("GET /api/catalog", s.requireAuth(s.handleGetCatalog))
	s.mux.HandleFunc("POST /api/areas", s.requireAuth(s.handleCreateArea))
	s.mux.HandleFunc("PATCH /api/areas/{id}", s.requireAuth(s.handleUpdateArea))
	s.mux.HandleFunc("DELETE /api/areas/{id}", s.requireAuth(s.handleArchiveArea))
	s.mux.HandleFunc("POST /api/items", s.requireAuth(s.handleCreateItem))
	s.mux.HandleFunc("PATCH /api/items/{id}", s.requireAuth(s.handleUpdateItem))
	s.mux.HandleFunc("DELETE /api/items/{id}", s.requireAuth(s.handleArchiveItem))

	// Monthly incomes
	s.mux.HandleFunc("GET /api/months/{month}/incomes", s.requireAuth(s.handleGetMonthlyIncomes))
	s.mux.HandleFunc("PUT /api/months/{month}/salary", s.requireAuth(s.handleSetMonthlySalary))
	s.mux.HandleFunc("POST /api/months/{month}/variable-incomes", s.requireAuth(s.handleAddVariableIncome))
	s.mux.HandleFunc("PATCH /api/variable-incomes/{id}", s.requireAuth(s.handleUpdateVariableIncome))
	s.mux.HandleFunc("DELETE /api/variable-incomes/{id}", s.requireAuth(s.handleDeleteVariableIncome))

	// Monthly budget
	s.mux.HandleFunc("PUT /api/months/{month}/budget/{itemId}", s.requireAuth(s.handleUpsertBudgetEntry))
	s.mux.HandleFunc("PATCH /api/months/{month}/budget/{itemId}/paid", s.requireAuth(s.handleSetItemPaid))
	s.mux.HandleFunc("DELETE /api/months/{month}/budget/{itemId}", s.requireAuth(s.handleDeleteBudgetEntry))
	s.mux.HandleFunc("POST /api/months/{month}/budget/clone", s.requireAuth(s.handleCloneBudget))

	// Expenses
	s.mux.HandleFunc("GET /api/expenses", s.requireAuth(s.handleListExpenses))
	s.mux.HandleFunc("POST /api/expenses", s.requireAuth(s.handleCreateExpense))
	s.mux.HandleFunc("PATCH /api/expenses/{id}", s.requireAuth(s.handleUpdateExpense))
	s.mux.HandleFunc("DELETE /api/expenses/{id}", s.requireAuth(s.handleDeleteExpense))

	// Metrics
	s.mux.HandleFunc("GET /api/metrics/monthly", s.requireAuth(s.handleMonthlyMetrics))
	s.mux.HandleFunc("GET /api/metrics/evolution", s.requireAuth(s.handleEvolutionMetrics))
	s.mux.HandleFunc("GET /api/metrics/savings", s.requireAuth(s.handleSavingsMetrics))
	s.mux.HandleFunc("GET /api/metrics/burn-rate", s.requireAuth(s.handleBurnRateMetrics))

	// Backup
	s.mux.HandleFunc("GET /api/backup/download", s.requireAuth(s.handleDownloadBackup))

	// Embedded SPA (Feature 06) or clean 404 fallback
	if s.staticHandler != nil {
		s.mux.Handle("/", s.staticHandler)
	}
}

// Handler returns the root http.Handler wrapped with panic recovery and request logging.
func (s *Server) Handler() http.Handler {
	return s.recoverMiddleware(s.logMiddleware(s.mux))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if s.db != nil {
		if err := s.db.PingContext(r.Context()); err != nil {
			s.logger.Error("healthcheck db ping failed", slog.Any("error", err))
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.logger.Debug("http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Duration("duration", time.Since(start)),
		)
	})
}

func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("http handler panic recovered", slog.Any("panic", rec), slog.String("path", r.URL.Path))
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
