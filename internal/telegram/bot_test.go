package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/ai/agent"
	"github.com/Johnny-Fingers/budgeteate/internal/db"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

type sentMessageRecord struct {
	ChatID int64                 `json:"chat_id"`
	Text   string                `json:"text"`
	Markup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

type mockTelegramServer struct {
	mu                sync.Mutex
	server            *httptest.Server
	batches           [][]Update
	failFirstGetCount int
	getOffsets        []int64
	sentMessages      []sentMessageRecord
	clearedKeyboards  int
	answeredCallbacks int
	uploadedDocs      map[string][]byte
	voiceFiles        map[string][]byte
	onBatchDrained    func()
}

func newMockTelegramServer(t *testing.T) *mockTelegramServer {
	t.Helper()
	m := &mockTelegramServer{
		uploadedDocs: make(map[string][]byte),
		voiceFiles:   make(map[string][]byte),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/botTESTTOKEN/getUpdates", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Offset int64 `json:"offset"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		m.mu.Lock()
		m.getOffsets = append(m.getOffsets, req.Offset)
		if m.failFirstGetCount > 0 {
			m.failFirstGetCount--
			m.mu.Unlock()
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"ok":false,"description":"temporary error"}`))
			return
		}
		var batch []Update
		if len(m.batches) > 0 {
			batch = m.batches[0]
			m.batches = m.batches[1:]
			if len(m.batches) == 0 && m.onBatchDrained != nil {
				cb := m.onBatchDrained
				defer func() { go cb() }()
			}
		} else {
			m.mu.Unlock()
			// Wait for context cancellation so polling doesn't spin in tests.
			<-r.Context().Done()
			return
		}
		m.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": batch})
	})

	mux.HandleFunc("/botTESTTOKEN/sendMessage", func(w http.ResponseWriter, r *http.Request) {
		var rec sentMessageRecord
		_ = json.NewDecoder(r.Body).Decode(&rec)
		m.mu.Lock()
		m.sentMessages = append(m.sentMessages, rec)
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":1}}`))
	})

	mux.HandleFunc("/botTESTTOKEN/sendChatAction", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
	})

	mux.HandleFunc("/botTESTTOKEN/editMessageReplyMarkup", func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		m.clearedKeyboards++
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	})

	mux.HandleFunc("/botTESTTOKEN/answerCallbackQuery", func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		m.answeredCallbacks++
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
	})

	mux.HandleFunc("/botTESTTOKEN/getFile", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			FileID string `json:"file_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":     true,
			"result": FileInfo{FileID: req.FileID, FilePath: "voice/" + req.FileID + ".ogg"},
		})
	})

	mux.HandleFunc("/file/botTESTTOKEN/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/file/botTESTTOKEN/")
		m.mu.Lock()
		data := m.voiceFiles[path]
		m.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/botTESTTOKEN/sendDocument", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(16 << 20); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("document")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer file.Close()
		raw, _ := io.ReadAll(file)
		m.mu.Lock()
		m.uploadedDocs[header.Filename] = raw
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":99}}`))
	})

	m.server = httptest.NewServer(mux)
	t.Cleanup(m.server.Close)
	return m
}

func TestBotFIFOWhitelistTextVoiceUndoBackupAndOffsetPersistence(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "bot_test.db")
	conn, err := db.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()
	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	loc, _ := time.LoadLocation("America/Argentina/Buenos_Aires")
	catRepo := repository.NewCatalogRepository(conn)
	incRepo := repository.NewIncomeRepository(conn)
	budRepo := repository.NewBudgetRepository(conn)
	expRepo := repository.NewExpenseRepository(conn)
	metRepo := repository.NewMetricsRepository(conn)
	pendRepo := repository.NewPendingActionRepository(conn)
	stateRepo := repository.NewBotStateRepository(conn)

	catSvc := service.NewCatalogService(catRepo)
	incSvc := service.NewIncomeService(incRepo, "ARS", loc)
	budSvc := service.NewBudgetService(budRepo)
	expSvc := service.NewExpenseService(expRepo, budRepo, "ARS", loc)
	metSvc := service.NewMetricsService(metRepo, "ARS")
	bkpSvc := service.NewBackupService(conn, loc)

	area, _ := catSvc.CreateArea(ctx, "Alimentación", 1)
	kiosco, _ := catSvc.CreateItem(ctx, area.ID, "Kiosco", 1)
	_, _ = incSvc.SetBaseSalary(ctx, "2026-12", 1000000_00)

	// Scripted AI provider:
	// Turn 1 (update 101, text): add_expense Alfajor $1000
	// Turn 2 (update 102, voice): add_expense Café $2000
	mockAI := ai.NewMockProvider(
		ai.Capabilities{SupportsTools: true, SupportsAudio: true},
		ai.MockStep{Response: ai.GenerateResponse{ToolCalls: []ai.ToolCall{{
			ID: "c1", Name: "add_expense",
			Arguments: json.RawMessage(fmt.Sprintf(`{"item_id":%d,"description":"Alfajor","amount":1000,"expense_date":"2026-12-16"}`, kiosco.ID)),
		}}}},
		ai.MockStep{Response: ai.GenerateResponse{Text: "Guardado Alfajor $1000"}},
		ai.MockStep{Response: ai.GenerateResponse{ToolCalls: []ai.ToolCall{{
			ID: "c2", Name: "add_expense",
			Arguments: json.RawMessage(fmt.Sprintf(`{"item_id":%d,"description":"Café","amount":2000,"expense_date":"2026-12-16"}`, kiosco.ID)),
		}}}},
		ai.MockStep{Response: ai.GenerateResponse{Text: "Guardado Café $2000 por audio"}},
	)

	ag := agent.New(agent.Deps{
		Provider:     mockAI,
		Catalog:      catSvc,
		Income:       incSvc,
		Budget:       budSvc,
		Expenses:     expSvc,
		Metrics:      metSvc,
		PendingRepo:  pendRepo,
		BaseCurrency: "ARS",
		Location:     loc,
	})

	tgMock := newMockTelegramServer(t)
	tgMock.voiceFiles["voice/v1.ogg"] = []byte("ogg-voice-payload")
	// Inject 1 transient network failure to test backoff recovery!
	tgMock.failFirstGetCount = 1

	const ownerID int64 = 777777
	const intruderID int64 = 999999
	const chatID int64 = 777777

	// Deliver batch intentionally UNSORTED (102 before 101 before 100) to prove FIFO sort!
	tgMock.batches = [][]Update{
		{
			{
				UpdateID: 102,
				Message: &Message{
					MessageID: 12,
					From:      &User{ID: ownerID},
					Chat:      Chat{ID: chatID},
					Voice:     &Voice{FileID: "v1", Duration: 3, MimeType: "audio/ogg", FileSize: 100},
				},
			},
			{
				UpdateID: 100,
				Message: &Message{
					MessageID: 10,
					From:      &User{ID: intruderID},
					Chat:      Chat{ID: intruderID},
					Text:      "Intruso intentando gastar",
				},
			},
			{
				UpdateID: 101,
				Message: &Message{
					MessageID: 11,
					From:      &User{ID: ownerID},
					Chat:      Chat{ID: chatID},
					Text:      "Compré un alfajor de 1000 pesos",
				},
			},
		},
		{
			// Batch 2: /mes + /backup + undo first expense (#1)
			{
				UpdateID: 103,
				Message: &Message{
					MessageID: 13,
					From:      &User{ID: ownerID},
					Chat:      Chat{ID: chatID},
					Text:      "/mes",
				},
			},
			{
				UpdateID: 104,
				Message: &Message{
					MessageID: 14,
					From:      &User{ID: ownerID},
					Chat:      Chat{ID: chatID},
					Text:      "/backup",
				},
			},
			{
				UpdateID: 105,
				CallbackQuery: &CallbackQuery{
					ID:      "cb1",
					From:    User{ID: ownerID},
					Message: &Message{MessageID: 1, Chat: Chat{ID: chatID}},
					Data:    "undo:expense:1",
				},
			},
		},
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	bot := NewBot(BotDeps{
		Client:        NewClient("TESTTOKEN", WithBaseURL(tgMock.server.URL), WithHTTPClient(tgMock.server.Client())),
		AllowedUserID: ownerID,
		Agent:         ag,
		Metrics:       metSvc,
		Backup:        bkpSvc,
		StateRepo:     stateRepo,
		BaseCurrency:  "ARS",
		Location:      loc,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		PollTimeout:   1,
	})
	bot.backoffBase = 10 * time.Millisecond
	bot.nowFn = func() time.Time { return time.Date(2026, 12, 16, 12, 0, 0, 0, loc) }

	// Stop bot cleanly once update 105 is persisted.
	go func() {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			last, _ := stateRepo.GetLastUpdateID(context.Background())
			if last >= 105 {
				cancel()
				return
			}
			time.Sleep(15 * time.Millisecond)
		}
		cancel()
	}()

	if err := bot.Run(runCtx); err != nil {
		t.Fatalf("bot.Run failed: %v", err)
	}

	// Verify messages:
	// 0: Guardado Alfajor (update 101, processed BEFORE update 102!) + Undo button
	// 1: Guardado Café por audio (update 102) + Undo button
	// 2: /mes summary
	// 3: undo confirmation
	// Intruder (update 100) must have received ZERO messages!
	tgMock.mu.Lock()
	msgs := append([]sentMessageRecord(nil), tgMock.sentMessages...)
	cleared := tgMock.clearedKeyboards
	answered := tgMock.answeredCallbacks
	docs := tgMock.uploadedDocs
	tgMock.mu.Unlock()

	if len(msgs) != 4 {
		t.Fatalf("expected 4 sent messages (0 to intruder), got %d: %+v", len(msgs), msgs)
	}
	for _, m := range msgs {
		if m.ChatID == intruderID {
			t.Fatalf("intruder received a message: %+v", m)
		}
	}
	if !strings.Contains(msgs[0].Text, "Alfajor") || !strings.Contains(msgs[1].Text, "Café") {
		t.Errorf("FIFO order violated: msg0=%q msg1=%q", msgs[0].Text, msgs[1].Text)
	}
	if msgs[0].Markup == nil || msgs[0].Markup.InlineKeyboard[0][0].CallbackData != "undo:expense:1" {
		t.Errorf("expected undo button for expense #1 on msg0, got %+v", msgs[0].Markup)
	}
	if !strings.Contains(msgs[2].Text, "Resumen 2026-12") {
		t.Errorf("expected /mes summary in msg2, got %q", msgs[2].Text)
	}
	if cleared != 1 || answered != 1 || !strings.Contains(msgs[3].Text, "eliminé el gasto #1") {
		t.Errorf("expected undo callback to clear keyboard & delete expense #1 (cleared=%d answered=%d msg=%q)", cleared, answered, msgs[3].Text)
	}

	// Expense #1 was undone; only expense #2 (Café) should remain in SQLite.
	remaining, err := expSvc.ListExpenses(ctx, service.ExpenseListFilter{Month: "2026-12"})
	if err != nil || len(remaining) != 1 || remaining[0].Description != "Café" {
		t.Fatalf("expected only Café remaining after undo, got %+v (err=%v)", remaining, err)
	}

	// Verify /backup uploaded a valid SQLite database.
	if len(docs) != 1 {
		t.Fatalf("expected 1 backup document uploaded, got %d", len(docs))
	}
	for name, raw := range docs {
		if !strings.HasSuffix(name, ".db") || len(raw) == 0 {
			t.Fatalf("invalid backup doc %q len=%d", name, len(raw))
		}
		tmpBkp := filepath.Join(t.TempDir(), name)
		_ = os.WriteFile(tmpBkp, raw, 0o600)
		bkpDB, err := db.Open(ctx, tmpBkp)
		if err != nil {
			t.Fatalf("open uploaded backup db: %v", err)
		}
		var integrity string
		_ = bkpDB.QueryRow(`PRAGMA integrity_check;`).Scan(&integrity)
		_ = bkpDB.Close()
		if integrity != "ok" {
			t.Fatalf("backup integrity check failed: %q", integrity)
		}
	}

	// Verify offset persistence on restart: a new Bot must request offset = 106!
	tgMock2 := newMockTelegramServer(t)
	restartCtx, cancelRestart := context.WithCancel(ctx)
	bot2 := NewBot(BotDeps{
		Client:        NewClient("TESTTOKEN", WithBaseURL(tgMock2.server.URL), WithHTTPClient(tgMock2.server.Client())),
		AllowedUserID: ownerID,
		Agent:         ag,
		Metrics:       metSvc,
		Backup:        bkpSvc,
		StateRepo:     stateRepo,
		BaseCurrency:  "ARS",
		Location:      loc,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		PollTimeout:   1,
	})
	go func() {
		time.Sleep(60 * time.Millisecond)
		cancelRestart()
	}()
	_ = bot2.Run(restartCtx)

	tgMock2.mu.Lock()
	offsets := append([]int64(nil), tgMock2.getOffsets...)
	tgMock2.mu.Unlock()
	if len(offsets) == 0 || offsets[0] != 106 {
		t.Fatalf("expected restarted bot to poll with offset=106, got %v", offsets)
	}
}
