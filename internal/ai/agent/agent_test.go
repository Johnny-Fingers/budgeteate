package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/db"
	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

type agentTestEnv struct {
	catalog     *service.CatalogService
	income      *service.IncomeService
	budget      *service.BudgetService
	expenses    *service.ExpenseService
	metrics     *service.MetricsService
	pendingRepo *repository.PendingActionRepository
	loc         *time.Location
}

func newAgentTestEnv(t *testing.T) *agentTestEnv {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "agent.db"))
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
	pendRepo := repository.NewPendingActionRepository(conn)

	return &agentTestEnv{
		catalog:     service.NewCatalogService(catRepo),
		income:      service.NewIncomeService(incRepo, "ARS", loc),
		budget:      service.NewBudgetService(budRepo),
		expenses:    service.NewExpenseService(expRepo, budRepo, "ARS", loc),
		metrics:     service.NewMetricsService(metRepo, "ARS"),
		pendingRepo: pendRepo,
		loc:         loc,
	}
}

func (e *agentTestEnv) newAgent(provider ai.Provider, transcriber ai.AudioTranscriber) *Agent {
	ag := New(Deps{
		Provider:     provider,
		Transcriber:  transcriber,
		Catalog:      e.catalog,
		Income:       e.income,
		Budget:       e.budget,
		Expenses:     e.expenses,
		Metrics:      e.metrics,
		PendingRepo:  e.pendingRepo,
		BaseCurrency: "ARS",
		Location:     e.loc,
	})
	ag.nowFn = func() time.Time {
		return time.Date(2026, 12, 16, 15, 0, 0, 0, e.loc)
	}
	return ag
}

func TestAgentDirectExpenseBudgetAlertAndUndo(t *testing.T) {
	ctx := context.Background()
	env := newAgentTestEnv(t)

	area, _ := env.catalog.CreateArea(ctx, "Alimentación", 1)
	kiosco, _ := env.catalog.CreateItem(ctx, area.ID, "Kiosco", 1)
	_, _ = env.budget.UpsertBudgetEntry(ctx, "2026-12", kiosco.ID, 1000_00) // budget $1000

	// Scripted provider: calls add_expense for $1000 -> 100% (warning_80), then responds WITHOUT mentioning warning (testing safety net).
	mock := ai.NewMockProvider(
		ai.Capabilities{SupportsTools: true, SupportsAudio: true},
		ai.MockStep{
			Response: ai.GenerateResponse{
				ToolCalls: []ai.ToolCall{{
					ID:        "c1",
					Name:      "add_expense",
					Arguments: json.RawMessage(fmt.Sprintf(`{"item_id":%d,"description":"Alfajor","amount":1000,"expense_date":"2026-12-16"}`, kiosco.ID)),
				}},
			},
		},
		ai.MockStep{
			Response: ai.GenerateResponse{
				Text: "Listo, registré tu gasto de ARS 1000 en Alfajor (Kiosco).",
			},
		},
	)

	ag := env.newAgent(mock, nil)
	resp, err := ag.HandleText(ctx, 101, "Oye, he comprado un alfajor y me costó 1000 pesos")
	if err != nil {
		t.Fatalf("HandleText: %v", err)
	}

	if len(resp.UndoActions) != 1 || resp.UndoActions[0].ResourceType != "expense" {
		t.Fatalf("expected 1 expense undo action, got %+v", resp.UndoActions)
	}
	if len(resp.BudgetAlerts) != 1 || resp.BudgetAlerts[0].Level != domain.AlertWarning80 {
		t.Fatalf("expected warning_80 budget alert, got %+v", resp.BudgetAlerts)
	}
	if !strings.Contains(resp.Text, "⚠️") {
		t.Errorf("expected budget alert safety net to append warning to reply, got: %q", resp.Text)
	}

	// Undo deterministically (zero LLM calls).
	callsBeforeUndo := mock.CallCount()
	undoMsg, err := ag.UndoAction(ctx, resp.UndoActions[0].ResourceType, resp.UndoActions[0].ResourceID)
	if err != nil {
		t.Fatalf("UndoAction: %v", err)
	}
	if !strings.Contains(undoMsg, "eliminé") || mock.CallCount() != callsBeforeUndo {
		t.Errorf("unexpected undoMsg=%q or extra LLM calls", undoMsg)
	}

	// Second undo is idempotent.
	undoAgain, err := ag.UndoAction(ctx, resp.UndoActions[0].ResourceType, resp.UndoActions[0].ResourceID)
	if err != nil || !strings.Contains(undoAgain, "ya había sido deshecho") {
		t.Errorf("expected idempotent second undo, got %q (err=%v)", undoAgain, err)
	}
}

func TestAgentMonthlySummaryAndDeleteConfirmation(t *testing.T) {
	ctx := context.Background()
	env := newAgentTestEnv(t)

	area, _ := env.catalog.CreateArea(ctx, "Vivienda", 1)
	luz, _ := env.catalog.CreateItem(ctx, area.ID, "Luz", 1)
	_, _ = env.income.SetBaseSalary(ctx, "2026-12", 1000000_00)
	created, _ := env.expenses.CreateExpense(ctx, service.ExpenseInput{
		ItemID:          luz.ID,
		Description:     "Boleta luz",
		AmountBaseCents: 35000_00,
		ExpenseDate:     "2026-12-05",
	})

	// Turn 1: monthly summary query; Turn 2: propose delete expense.
	mock := ai.NewMockProvider(
		ai.Capabilities{SupportsTools: true},
		ai.MockStep{
			Response: ai.GenerateResponse{
				ToolCalls: []ai.ToolCall{{ID: "c1", Name: "get_monthly_summary", Arguments: json.RawMessage(`{"month":"2026-12"}`)}},
			},
		},
		ai.MockStep{
			Response: ai.GenerateResponse{Text: "Llevás gastados $35.000 de $1.000.000 de ingresos."},
		},
		ai.MockStep{
			Response: ai.GenerateResponse{
				ToolCalls: []ai.ToolCall{{
					ID:        "c2",
					Name:      "propose_delete_expense",
					Arguments: json.RawMessage(fmt.Sprintf(`{"expense_id":%d,"reason":"duplicado"}`, created.Expense.ID)),
				}},
			},
		},
		ai.MockStep{
			Response: ai.GenerateResponse{Text: "¿Confirmás que elimine la boleta de luz?"},
		},
	)

	ag := env.newAgent(mock, nil)

	sumResp, err := ag.HandleText(ctx, 202, "¿Cómo van los gastos del mes?")
	if err != nil {
		t.Fatalf("summary HandleText: %v", err)
	}
	if !strings.Contains(sumResp.Text, "35.000") {
		t.Errorf("unexpected summary text: %q", sumResp.Text)
	}

	delResp, err := ag.HandleText(ctx, 202, "Borrá el gasto de luz")
	if err != nil {
		t.Fatalf("delete HandleText: %v", err)
	}
	if len(delResp.PendingConfirmations) != 1 {
		t.Fatalf("expected 1 pending confirmation, got %+v", delResp.PendingConfirmations)
	}

	// Expense must still exist until confirmed!
	if _, err := env.expenses.GetExpenseByID(ctx, created.Expense.ID); err != nil {
		t.Fatalf("expense should NOT be deleted before confirmation: %v", err)
	}

	// Confirm action deterministically.
	actionID := delResp.PendingConfirmations[0].ActionID
	confirmMsg, err := ag.ConfirmAction(ctx, 202, actionID)
	if err != nil || !strings.Contains(confirmMsg, "Confirmado") {
		t.Fatalf("ConfirmAction failed: %q (err=%v)", confirmMsg, err)
	}

	// Expense is now deleted.
	if _, err := env.expenses.GetExpenseByID(ctx, created.Expense.ID); err == nil {
		t.Fatalf("expected expense to be deleted after confirmation")
	}

	// Confirming twice is idempotent.
	secondConfirm, err := ag.ConfirmAction(ctx, 202, actionID)
	if err != nil || !strings.Contains(secondConfirm, "ya fue procesada") {
		t.Errorf("expected idempotent second confirm, got %q (err=%v)", secondConfirm, err)
	}
}

func TestAgentAgnosticAudioModes(t *testing.T) {
	ctx := context.Background()
	env := newAgentTestEnv(t)

	// Mode 1: Provider supports native audio (like Gemini).
	nativeMock := ai.NewMockProvider(
		ai.Capabilities{SupportsTools: true, SupportsAudio: true},
		ai.MockStep{Response: ai.GenerateResponse{Text: "Escuché tu audio correctamente."}},
	)
	ag1 := env.newAgent(nativeMock, nil)
	r1, err := ag1.HandleAudio(ctx, 301, []byte("ogg-audio-bytes"), "audio/ogg")
	if err != nil {
		t.Fatalf("native audio failed: %v", err)
	}
	if r1.Text != "Escuché tu audio correctamente." {
		t.Errorf("unexpected native audio reply: %q", r1.Text)
	}
	if len(nativeMock.Requests) != 1 || len(nativeMock.Requests[0].Messages[0].Parts) < 2 || nativeMock.Requests[0].Messages[0].Parts[1].Media == nil {
		t.Errorf("expected native audio media part in request: %+v", nativeMock.Requests)
	}

	// Mode 2: Text-only provider + AudioTranscriber fallback.
	textOnlyMock := ai.NewMockProvider(
		ai.Capabilities{SupportsTools: true, SupportsAudio: false},
		ai.MockStep{Response: ai.GenerateResponse{Text: "Procesé tu transcripción."}},
	)
	transcriber := &ai.MockTranscriber{Text: "Gasté 2000 en café"}
	ag2 := env.newAgent(textOnlyMock, transcriber)
	r2, err := ag2.HandleAudio(ctx, 302, []byte("ogg-audio-bytes"), "audio/ogg")
	if err != nil {
		t.Fatalf("transcriber fallback failed: %v", err)
	}
	if transcriber.Calls != 1 || r2.Text != "Procesé tu transcripción." {
		t.Errorf("expected transcriber fallback to run, calls=%d reply=%q", transcriber.Calls, r2.Text)
	}

	// Mode 3: Text-only provider without transcriber -> graceful message, no crash.
	noAudioMock := ai.NewMockProvider(ai.Capabilities{SupportsTools: true, SupportsAudio: false})
	ag3 := env.newAgent(noAudioMock, nil)
	r3, err := ag3.HandleAudio(ctx, 303, []byte("ogg-audio-bytes"), "audio/ogg")
	if err != nil {
		t.Fatalf("expected graceful message, got err: %v", err)
	}
	if !strings.Contains(r3.Text, "no soporta notas de voz") || noAudioMock.CallCount() != 0 {
		t.Errorf("unexpected unsupported-audio reply=%q calls=%d", r3.Text, noAudioMock.CallCount())
	}
}

func TestAgentLoopSafetyLimit(t *testing.T) {
	ctx := context.Background()
	env := newAgentTestEnv(t)

	// Scripted provider keeps calling list_areas_and_items forever.
	loopStep := ai.MockStep{
		Response: ai.GenerateResponse{
			ToolCalls: []ai.ToolCall{{ID: "c", Name: "list_areas_and_items", Arguments: json.RawMessage(`{}`)}},
		},
	}
	mock := ai.NewMockProvider(ai.Capabilities{SupportsTools: true}, loopStep, loopStep, loopStep, loopStep)
	ag := New(Deps{
		Provider:      mock,
		Catalog:       env.catalog,
		Income:        env.income,
		Budget:        env.budget,
		Expenses:      env.expenses,
		Metrics:       env.metrics,
		PendingRepo:   env.pendingRepo,
		BaseCurrency:  "ARS",
		Location:      env.loc,
		MaxIterations: 3,
	})

	resp, err := ag.HandleText(ctx, 401, "probando límite")
	if err != nil {
		t.Fatalf("expected graceful stop at maxIterations, got err: %v", err)
	}
	if mock.CallCount() != 3 || !strings.Contains(resp.Text, "límite de pasos") {
		t.Errorf("expected stop after 3 iterations, got calls=%d text=%q", mock.CallCount(), resp.Text)
	}
}
