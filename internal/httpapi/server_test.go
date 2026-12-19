package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/config"
	"github.com/Johnny-Fingers/budgeteate/internal/db"
	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

type apiTestHarness struct {
	server *httptest.Server
	client *http.Client
}

func newTestHarness(t *testing.T) *apiTestHarness {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "api_test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	loc, _ := time.LoadLocation("America/Argentina/Buenos_Aires")
	cfg := config.Config{
		Server:  config.ServerConfig{Host: "127.0.0.1", Port: 0},
		Finance: config.FinanceConfig{BaseCurrency: "ARS", Timezone: "America/Argentina/Buenos_Aires", Location: loc},
		Auth:    config.AuthConfig{WebPIN: "2580", SessionSecret: "test-session-secret-0123456789abcdef"},
		AI:      config.AIConfig{Provider: "gemini", Model: "gemini-2.5-flash"},
	}

	catRepo := repository.NewCatalogRepository(conn)
	incRepo := repository.NewIncomeRepository(conn)
	budRepo := repository.NewBudgetRepository(conn)
	expRepo := repository.NewExpenseRepository(conn)
	metRepo := repository.NewMetricsRepository(conn)

	apiSrv := NewServer(ServerDeps{
		Config:   cfg,
		DB:       conn,
		Catalog:  service.NewCatalogService(catRepo),
		Income:   service.NewIncomeService(incRepo, "ARS", loc),
		Budget:   service.NewBudgetService(budRepo),
		Expenses: service.NewExpenseService(expRepo, budRepo, "ARS", loc),
		Metrics:  service.NewMetricsService(metRepo, "ARS"),
		Backup:   service.NewBackupService(conn, loc),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	})

	ts := httptest.NewServer(apiSrv.Handler())
	t.Cleanup(ts.Close)

	jar, _ := cookiejar.New(nil)
	return &apiTestHarness{
		server: ts,
		client: &http.Client{Jar: jar},
	}
}

func (h *apiTestHarness) doJSON(t *testing.T, method, path string, body any) *http.Response {
	t.Helper()
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, h.server.URL+path, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	return resp
}

func (h *apiTestHarness) login(t *testing.T, pin string) *http.Response {
	t.Helper()
	return h.doJSON(t, http.MethodPost, "/api/auth/login", map[string]string{"pin": pin})
}

func decodeBody(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
}

func TestAuthHealthAndRateLimit(t *testing.T) {
	h := newTestHarness(t)

	// 1. Public health endpoint works without auth.
	resp := h.doJSON(t, http.MethodGet, "/api/health", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/health: want 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 2. Protected route rejects unauthenticated access.
	resp = h.doJSON(t, http.MethodGet, "/api/catalog", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/catalog without cookie: want 401, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 3. Tampered cookie is rejected.
	req, _ := http.NewRequest(http.MethodGet, h.server.URL+"/api/auth/me", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "9999999999.deadbeef"})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("tampered cookie request: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("tampered cookie: want 401, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 4. Rate limit kicks in after 5 failed attempts.
	for i := 0; i < maxFailedLogins; i++ {
		r := h.login(t, "wrong")
		if r.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d: want 401, got %d", i+1, r.StatusCode)
		}
		r.Body.Close()
	}
	blocked := h.login(t, "2580")
	if blocked.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("6th attempt: want 429, got %d", blocked.StatusCode)
	}
	blocked.Body.Close()

	// 5. Fresh harness logs in cleanly, accesses /api/auth/me, and logs out.
	h2 := newTestHarness(t)
	okResp := h2.login(t, "2580")
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("valid login: want 200, got %d", okResp.StatusCode)
	}
	okResp.Body.Close()

	meResp := h2.doJSON(t, http.MethodGet, "/api/auth/me", nil)
	if meResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/auth/me: want 200, got %d", meResp.StatusCode)
	}
	meResp.Body.Close()

	logoutResp := h2.doJSON(t, http.MethodPost, "/api/auth/logout", nil)
	if logoutResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/auth/logout: want 200, got %d", logoutResp.StatusCode)
	}
	logoutResp.Body.Close()

	afterLogout := h2.doJSON(t, http.MethodGet, "/api/catalog", nil)
	if afterLogout.StatusCode != http.StatusUnauthorized {
		t.Fatalf("after logout: want 401, got %d", afterLogout.StatusCode)
	}
	afterLogout.Body.Close()
}

func TestEndToEndFinancialAPIAndBackupDownload(t *testing.T) {
	h := newTestHarness(t)
	loginResp := h.login(t, "2580")
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: %d", loginResp.StatusCode)
	}
	loginResp.Body.Close()

	// 1. Create area + items, test 409 duplicate.
	resp := h.doJSON(t, http.MethodPost, "/api/areas", map[string]any{"name": "Vivienda", "sort_order": 1})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/areas: want 201, got %d", resp.StatusCode)
	}
	var area domain.Area
	decodeBody(t, resp, &area)

	dupResp := h.doJSON(t, http.MethodPost, "/api/areas", map[string]any{"name": "vivienda"})
	if dupResp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate area: want 409, got %d", dupResp.StatusCode)
	}
	dupResp.Body.Close()

	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": area.ID, "name": "Luz", "sort_order": 1})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/items luz: want 201, got %d", resp.StatusCode)
	}
	var luz domain.Item
	decodeBody(t, resp, &luz)

	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": area.ID, "name": "Alquiler", "sort_order": 2})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/items alquiler: want 201, got %d", resp.StatusCode)
	}
	var alquiler domain.Item
	decodeBody(t, resp, &alquiler)

	// 2. Set salary + variable income for 2026-12.
	resp = h.doJSON(t, http.MethodPut, "/api/months/2026-12/salary", map[string]any{"base_salary_cents": 1000000_00})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT salary: want 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = h.doJSON(t, http.MethodPost, "/api/months/2026-12/variable-incomes", map[string]any{
		"description":           "Freelance USD",
		"original_currency":     "USD",
		"original_amount_cents": 100_00,
		"exchange_rate":         1200.0,
		"income_date":           "2026-12-05",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST variable income: want 201, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 3. Budget entries + mark Luz paid + clone to 2027-01.
	for _, b := range []struct {
		itemID int64
		cents  int64
	}{
		{luz.ID, 40000_00},
		{alquiler.ID, 500000_00},
	} {
		r := h.doJSON(t, http.MethodPut, "/api/months/2026-12/budget/"+itoa(b.itemID), map[string]any{"budgeted_cents": b.cents})
		if r.StatusCode != http.StatusOK {
			t.Fatalf("PUT budget: want 200, got %d", r.StatusCode)
		}
		r.Body.Close()
	}

	// Create expense for Luz (35k) and mark Luz paid.
	expResp := h.doJSON(t, http.MethodPost, "/api/expenses", map[string]any{
		"item_id":           luz.ID,
		"description":       "Factura luz dic",
		"amount_base_cents": 35000_00,
		"expense_date":      "2026-12-10",
	})
	if expResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST expense: want 201, got %d", expResp.StatusCode)
	}
	var createdExp domain.CreateExpenseResult
	decodeBody(t, expResp, &createdExp)
	if createdExp.Alert.Status != domain.AlertWarning80 {
		t.Fatalf("expected warning_80 (87.5%%), got %+v", createdExp.Alert)
	}

	paidResp := h.doJSON(t, http.MethodPatch, "/api/months/2026-12/budget/"+itoa(luz.ID)+"/paid", map[string]any{"is_paid": true})
	if paidResp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH paid: want 200, got %d", paidResp.StatusCode)
	}
	paidResp.Body.Close()

	// Clone 2026-12 -> 2027-01.
	cloneResp := h.doJSON(t, http.MethodPost, "/api/months/2027-01/budget/clone", map[string]any{})
	if cloneResp.StatusCode != http.StatusOK {
		t.Fatalf("POST clone: want 200, got %d", cloneResp.StatusCode)
	}
	var cloneOut struct {
		ClonedEntries int `json:"cloned_entries"`
	}
	decodeBody(t, cloneResp, &cloneOut)
	if cloneOut.ClonedEntries != 2 {
		t.Fatalf("expected 2 cloned entries, got %d", cloneOut.ClonedEntries)
	}

	// 4. Verify monthly dashboard metrics via HTTP.
	dashResp := h.doJSON(t, http.MethodGet, "/api/metrics/monthly?month=2026-12", nil)
	if dashResp.StatusCode != http.StatusOK {
		t.Fatalf("GET monthly metrics: want 200, got %d", dashResp.StatusCode)
	}
	var dash domain.MonthlyDashboard
	decodeBody(t, dashResp, &dash)

	// Income: 1.000k + 120k = 1.120k; Spent: 35k; Current: 1.085k; Pending: 500k (alquiler, luz is paid); Projected: 585k
	if dash.TotalIncomeCents != 1120000_00 || dash.CurrentBalanceCents != 1085000_00 ||
		dash.PendingExpensesCents != 500000_00 || dash.ProjectedClosingBalanceCents != 585000_00 {
		t.Fatalf("unexpected dashboard metrics: %+v", dash)
	}

	// 5. Verify evolution metrics endpoint.
	evoResp := h.doJSON(t, http.MethodGet, "/api/metrics/evolution?end_month=2026-12&months=6", nil)
	if evoResp.StatusCode != http.StatusOK {
		t.Fatalf("GET evolution metrics: want 200, got %d", evoResp.StatusCode)
	}
	var evoOut struct {
		Series []domain.EvolutionPoint `json:"series"`
	}
	decodeBody(t, evoResp, &evoOut)
	if len(evoOut.Series) != 6 || evoOut.Series[5].TotalIncomeCents != 1120000_00 {
		t.Fatalf("unexpected evolution series: %+v", evoOut.Series)
	}

	// 6. Download backup SQLite and verify PRAGMA integrity_check == ok + data present.
	bkpResp := h.doJSON(t, http.MethodGet, "/api/backup/download", nil)
	if bkpResp.StatusCode != http.StatusOK {
		t.Fatalf("GET backup download: want 200, got %d", bkpResp.StatusCode)
	}
	if cd := bkpResp.Header.Get("Content-Disposition"); !strings.Contains(cd, ".db") {
		t.Errorf("expected .db attachment Content-Disposition, got %q", cd)
	}
	bkpBytes, err := io.ReadAll(bkpResp.Body)
	bkpResp.Body.Close()
	if err != nil || len(bkpBytes) == 0 {
		t.Fatalf("read backup bytes failed: len=%d err=%v", len(bkpBytes), err)
	}

	bkpFile := filepath.Join(t.TempDir(), "downloaded.db")
	if err := os.WriteFile(bkpFile, bkpBytes, 0o600); err != nil {
		t.Fatalf("write downloaded backup: %v", err)
	}
	bkpDB, err := db.Open(context.Background(), bkpFile)
	if err != nil {
		t.Fatalf("open downloaded backup sqlite: %v", err)
	}
	defer bkpDB.Close()

	var integrity string
	if err := bkpDB.QueryRow(`PRAGMA integrity_check;`).Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("downloaded backup integrity check failed: %q (err=%v)", integrity, err)
	}
	var count int
	if err := bkpDB.QueryRow(`SELECT COUNT(*) FROM expenses`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("expected 1 expense in downloaded backup, got %d (err=%v)", count, err)
	}
}

func TestCatalogPatchAreasAndItems(t *testing.T) {
	h := newTestHarness(t)
	loginResp := h.login(t, "2580")
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: %d", loginResp.StatusCode)
	}
	loginResp.Body.Close()

	// Create two areas and two items.
	resp := h.doJSON(t, http.MethodPost, "/api/areas", map[string]any{"name": "Vivienda", "sort_order": 5})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/areas 1: want 201, got %d", resp.StatusCode)
	}
	var a1 domain.Area
	decodeBody(t, resp, &a1)

	resp = h.doJSON(t, http.MethodPost, "/api/areas", map[string]any{"name": "Servicios", "sort_order": 10})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/areas 2: want 201, got %d", resp.StatusCode)
	}
	var a2 domain.Area
	decodeBody(t, resp, &a2)

	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": a1.ID, "name": "Luz", "sort_order": 3})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/items 1: want 201, got %d", resp.StatusCode)
	}
	var it1 domain.Item
	decodeBody(t, resp, &it1)

	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": a1.ID, "name": "Gas", "sort_order": 4})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/items 2: want 201, got %d", resp.StatusCode)
	}
	var it2 domain.Item
	decodeBody(t, resp, &it2)

	// 1. Partial PATCH area name preserves sort_order and is_active.
	resp = h.doJSON(t, http.MethodPatch, "/api/areas/"+itoa(a1.ID), map[string]any{"name": "Hogar"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH /api/areas/{id}: want 200, got %d", resp.StatusCode)
	}
	var updatedArea domain.Area
	decodeBody(t, resp, &updatedArea)
	if updatedArea.Name != "Hogar" || updatedArea.SortOrder != 5 || !updatedArea.IsActive {
		t.Fatalf("unexpected patched area: %+v", updatedArea)
	}

	// 2. Duplicate area name -> 409 Conflict.
	dupAreaResp := h.doJSON(t, http.MethodPatch, "/api/areas/"+itoa(a1.ID), map[string]any{"name": "servicios"})
	if dupAreaResp.StatusCode != http.StatusConflict {
		t.Fatalf("PATCH area duplicate: want 409, got %d", dupAreaResp.StatusCode)
	}
	dupAreaResp.Body.Close()

	// 3. Empty/blank area PATCH -> 400 Bad Request.
	emptyAreaResp := h.doJSON(t, http.MethodPatch, "/api/areas/"+itoa(a1.ID), map[string]any{})
	if emptyAreaResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("PATCH area empty: want 400, got %d", emptyAreaResp.StatusCode)
	}
	emptyAreaResp.Body.Close()

	blankAreaResp := h.doJSON(t, http.MethodPatch, "/api/areas/"+itoa(a1.ID), map[string]any{"name": "   "})
	if blankAreaResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("PATCH area blank name: want 400, got %d", blankAreaResp.StatusCode)
	}
	blankAreaResp.Body.Close()

	// 4. Unknown area ID -> 404 Not Found.
	missingAreaResp := h.doJSON(t, http.MethodPatch, "/api/areas/99999", map[string]any{"name": "Otra"})
	if missingAreaResp.StatusCode != http.StatusNotFound {
		t.Fatalf("PATCH unknown area: want 404, got %d", missingAreaResp.StatusCode)
	}
	missingAreaResp.Body.Close()

	// 5. Partial PATCH item name preserves area_id, sort_order, and is_active.
	resp = h.doJSON(t, http.MethodPatch, "/api/items/"+itoa(it1.ID), map[string]any{"name": "Electricidad"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH /api/items/{id}: want 200, got %d", resp.StatusCode)
	}
	var updatedItem domain.Item
	decodeBody(t, resp, &updatedItem)
	if updatedItem.Name != "Electricidad" || updatedItem.AreaID != a1.ID || updatedItem.AreaName != "Hogar" || updatedItem.SortOrder != 3 || !updatedItem.IsActive {
		t.Fatalf("unexpected patched item: %+v", updatedItem)
	}

	// 6. Move item to another area while renaming.
	resp = h.doJSON(t, http.MethodPatch, "/api/items/"+itoa(it2.ID), map[string]any{"name": "Gas Natural", "area_id": a2.ID})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH /api/items/{id} move: want 200, got %d", resp.StatusCode)
	}
	var movedItem domain.Item
	decodeBody(t, resp, &movedItem)
	if movedItem.Name != "Gas Natural" || movedItem.AreaID != a2.ID || movedItem.AreaName != "Servicios" || movedItem.SortOrder != 4 {
		t.Fatalf("unexpected moved item: %+v", movedItem)
	}

	// 7. Duplicate item name in same area -> 409 Conflict.
	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": a1.ID, "name": "Agua"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/items agua: want 201, got %d", resp.StatusCode)
	}
	var agua domain.Item
	decodeBody(t, resp, &agua)

	dupItemResp := h.doJSON(t, http.MethodPatch, "/api/items/"+itoa(agua.ID), map[string]any{"name": "electricidad"})
	if dupItemResp.StatusCode != http.StatusConflict {
		t.Fatalf("PATCH item duplicate: want 409, got %d", dupItemResp.StatusCode)
	}
	dupItemResp.Body.Close()

	// 8. Empty/blank item PATCH -> 400 Bad Request, unknown item -> 404 Not Found.
	emptyItemResp := h.doJSON(t, http.MethodPatch, "/api/items/"+itoa(it1.ID), map[string]any{})
	if emptyItemResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("PATCH item empty: want 400, got %d", emptyItemResp.StatusCode)
	}
	emptyItemResp.Body.Close()

	missingItemResp := h.doJSON(t, http.MethodPatch, "/api/items/99999", map[string]any{"name": "Inexistente"})
	if missingItemResp.StatusCode != http.StatusNotFound {
		t.Fatalf("PATCH unknown item: want 404, got %d", missingItemResp.StatusCode)
	}
	missingItemResp.Body.Close()
}

func TestExpensesFilterExcludesArchivedAreas(t *testing.T) {
	h := newTestHarness(t)
	loginResp := h.login(t, "2580")
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: %d", loginResp.StatusCode)
	}
	loginResp.Body.Close()

	// Create two areas + items + one expense in each.
	resp := h.doJSON(t, http.MethodPost, "/api/areas", map[string]any{"name": "Vivienda"})
	var a1 domain.Area
	decodeBody(t, resp, &a1)

	resp = h.doJSON(t, http.MethodPost, "/api/areas", map[string]any{"name": "Archivada"})
	var a2 domain.Area
	decodeBody(t, resp, &a2)

	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": a1.ID, "name": "Alquiler"})
	var it1 domain.Item
	decodeBody(t, resp, &it1)

	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": a2.ID, "name": "Temporal"})
	var it2 domain.Item
	decodeBody(t, resp, &it2)

	resp = h.doJSON(t, http.MethodPost, "/api/expenses", map[string]any{
		"item_id":           it1.ID,
		"description":       "Alquiler dic",
		"amount_base_cents": 450000_00,
		"expense_date":      "2026-12-16",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST expense 1: want 201, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = h.doJSON(t, http.MethodPost, "/api/expenses", map[string]any{
		"item_id":           it2.ID,
		"description":       "Gasto archivado",
		"amount_base_cents": 10000_00,
		"expense_date":      "2026-12-17",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST expense 2: want 201, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Archive second area.
	archResp := h.doJSON(t, http.MethodDelete, "/api/areas/"+itoa(a2.ID), nil)
	if archResp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE area 2: want 200, got %d", archResp.StatusCode)
	}
	archResp.Body.Close()

	// Default GET /api/expenses hides expenses from archived areas.
	listResp := h.doJSON(t, http.MethodGet, "/api/expenses?month=2026-12", nil)
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/expenses: want 200, got %d", listResp.StatusCode)
	}
	var out struct {
		Expenses []domain.Expense `json:"expenses"`
	}
	decodeBody(t, listResp, &out)
	if len(out.Expenses) != 1 || out.Expenses[0].AreaID != a1.ID {
		t.Fatalf("expected only active area expense, got %+v", out.Expenses)
	}

	// GET /api/expenses?include_inactive=true includes archived area expenses.
	allResp := h.doJSON(t, http.MethodGet, "/api/expenses?month=2026-12&include_inactive=true", nil)
	if allResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/expenses include_inactive: want 200, got %d", allResp.StatusCode)
	}
	var allOut struct {
		Expenses []domain.Expense `json:"expenses"`
	}
	decodeBody(t, allResp, &allOut)
	if len(allOut.Expenses) != 2 {
		t.Fatalf("expected 2 expenses with include_inactive=true, got %d", len(allOut.Expenses))
	}
}

func TestSavingsAndBurnRateEndpoints(t *testing.T) {
	h := newTestHarness(t)
	loginResp := h.login(t, "2580")
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: %d", loginResp.StatusCode)
	}
	loginResp.Body.Close()

	// Create savings area + normal area.
	resp := h.doJSON(t, http.MethodPost, "/api/areas", map[string]any{
		"name":       "Ahorro",
		"is_savings": true,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST savings area: want 201, got %d", resp.StatusCode)
	}
	var savArea domain.Area
	decodeBody(t, resp, &savArea)
	if !savArea.IsSavings {
		t.Fatalf("unexpected savings area response: %+v", savArea)
	}

	resp = h.doJSON(t, http.MethodPost, "/api/areas", map[string]any{"name": "Comida"})
	var foodArea domain.Area
	decodeBody(t, resp, &foodArea)

	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": savArea.ID, "name": "Dólares"})
	var savItem domain.Item
	decodeBody(t, resp, &savItem)

	resp = h.doJSON(t, http.MethodPost, "/api/items", map[string]any{"area_id": foodArea.ID, "name": "Súper"})
	var foodItem domain.Item
	decodeBody(t, resp, &foodItem)

	// Record one savings expense in ARS with day's USD exchange rate (ARS 120.000 @ 1200 -> USD 100)
	// and one consumption expense (ARS 50.000).
	r1 := h.doJSON(t, http.MethodPost, "/api/expenses", map[string]any{
		"item_id":           savItem.ID,
		"description":       "Ahorro mensual",
		"amount_base_cents": 120000_00,
		"original_currency": "USD",
		"exchange_rate":     1200.0,
		"expense_date":      "2026-12-03",
	})
	if r1.StatusCode != http.StatusCreated {
		t.Fatalf("POST savings expense: want 201, got %d", r1.StatusCode)
	}
	r1.Body.Close()

	r2 := h.doJSON(t, http.MethodPost, "/api/expenses", map[string]any{
		"item_id":           foodItem.ID,
		"description":       "Compras",
		"amount_base_cents": 50000_00,
		"expense_date":      "2026-12-04",
	})
	r2.Body.Close()

	// GET /api/metrics/savings
	savResp := h.doJSON(t, http.MethodGet, "/api/metrics/savings?end_month=2026-12&months=6", nil)
	if savResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/metrics/savings: want 200, got %d", savResp.StatusCode)
	}
	var savOut domain.SavingsOverview
	decodeBody(t, savResp, &savOut)
	if !savOut.HasSavingsAreas || !savOut.HasUSDConversion || savOut.TotalSavedBaseCents != 120000_00 || savOut.TotalSavedUSDCents == nil || *savOut.TotalSavedUSDCents != 100_00 {
		t.Fatalf("unexpected savings metrics: %+v", savOut)
	}

	// GET /api/metrics/burn-rate (excludes savings area, only sees 50k consumption)
	burnResp := h.doJSON(t, http.MethodGet, "/api/metrics/burn-rate?month=2026-12", nil)
	if burnResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/metrics/burn-rate: want 200, got %d", burnResp.StatusCode)
	}
	var burnOut domain.MonthlyBurnRate
	decodeBody(t, burnResp, &burnOut)
	if burnOut.TotalSpentCents != 50000_00 || burnOut.DaysInMonth != 31 {
		t.Fatalf("unexpected burn rate metrics: %+v", burnOut)
	}

	// PATCH is_savings to false works cleanly.
	offResp := h.doJSON(t, http.MethodPatch, "/api/areas/"+itoa(savArea.ID), map[string]any{"is_savings": false})
	if offResp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH is_savings=false: want 200, got %d", offResp.StatusCode)
	}
	var updatedArea domain.Area
	decodeBody(t, offResp, &updatedArea)
	if updatedArea.IsSavings {
		t.Fatalf("expected is_savings=false, got %+v", updatedArea)
	}
}

func itoa(v int64) string {
	return string(bytes.TrimSpace([]byte(jsonNumber(v))))
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
