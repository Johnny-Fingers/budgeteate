package telegram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/ai/agent"
	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

const (
	defaultPollTimeoutSec = 30
	maxVoiceFileBytes     = 5 << 20 // 5 MiB
	initialBackoff        = time.Second
	maxBackoff            = 30 * time.Second
)

type BotDeps struct {
	Client        *Client
	AllowedUserID int64
	Agent         *agent.Agent
	Metrics       *service.MetricsService
	Backup        *service.BackupService
	StateRepo     *repository.BotStateRepository
	BaseCurrency  string
	Location      *time.Location
	Logger        *slog.Logger
	PollTimeout   int // optional override for tests
}

// Bot runs a single sequential FIFO long-polling loop restricted to AllowedUserID.
type Bot struct {
	client        *Client
	allowedUserID int64
	agent         *agent.Agent
	metrics       *service.MetricsService
	backup        *service.BackupService
	stateRepo     *repository.BotStateRepository
	baseCurrency  string
	loc           *time.Location
	logger        *slog.Logger
	pollTimeout   int
	nowFn         func() time.Time
	backoffBase   time.Duration
}

func NewBot(deps BotDeps) *Bot {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}
	pollTimeout := deps.PollTimeout
	if pollTimeout < 0 {
		pollTimeout = 0
	} else if pollTimeout == 0 {
		pollTimeout = defaultPollTimeoutSec
	}

	return &Bot{
		client:        deps.Client,
		allowedUserID: deps.AllowedUserID,
		agent:         deps.Agent,
		metrics:       deps.Metrics,
		backup:        deps.Backup,
		stateRepo:     deps.StateRepo,
		baseCurrency:  strings.ToUpper(strings.TrimSpace(deps.BaseCurrency)),
		loc:           deps.Location,
		logger:        logger,
		pollTimeout:   pollTimeout,
		nowFn:         time.Now,
		backoffBase:   initialBackoff,
	}
}

// Run executes the long-polling FIFO loop until ctx is cancelled.
func (b *Bot) Run(ctx context.Context) error {
	lastID, err := b.stateRepo.GetLastUpdateID(ctx)
	if err != nil {
		return fmt.Errorf("load telegram_last_update_id: %w", err)
	}
	offset := int64(0)
	if lastID > 0 {
		offset = lastID + 1
	}

	b.logger.Info("telegram FIFO bot started", "initial_offset", offset, "allowed_user_id", b.allowedUserID)

	backoff := b.backoffBase
	for {
		if ctx.Err() != nil {
			b.logger.Info("telegram bot stopping")
			return nil
		}

		updates, err := b.client.GetUpdates(ctx, offset, b.pollTimeout)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			b.logger.Warn("telegram getUpdates failed; retrying with backoff", "error", err, "backoff", backoff)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(backoff):
			}
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}
		backoff = b.backoffBase

		if len(updates) == 0 {
			continue
		}

		// Guarantee strict FIFO processing from oldest to newest update_id.
		sort.Slice(updates, func(i, j int) bool {
			return updates[i].UpdateID < updates[j].UpdateID
		})

		for _, upd := range updates {
			if upd.UpdateID < offset {
				continue
			}
			// Give the in-flight update a short grace window even if SIGINT arrives mid-turn.
			b.processUpdate(ctx, upd)

			if err := b.stateRepo.SetLastUpdateID(context.Background(), upd.UpdateID); err != nil {
				b.logger.Error("failed to persist telegram_last_update_id", "update_id", upd.UpdateID, "error", err)
			}
			offset = upd.UpdateID + 1
		}
	}
}

func (b *Bot) processUpdate(ctx context.Context, upd Update) {
	if upd.CallbackQuery != nil {
		b.handleCallback(ctx, upd.CallbackQuery)
		return
	}
	if upd.Message != nil {
		b.handleMessage(ctx, upd.Message)
		return
	}
}

func (b *Bot) isAuthorized(userID int64) bool {
	return b.allowedUserID > 0 && userID == b.allowedUserID
}

func (b *Bot) handleMessage(ctx context.Context, msg *Message) {
	if msg.From == nil || !b.isAuthorized(msg.From.ID) {
		var uid int64
		if msg.From != nil {
			uid = msg.From.ID
		}
		b.logger.Warn("ignoring telegram message from unauthorized user", "user_id", uid, "chat_id", msg.Chat.ID)
		return
	}

	chatID := msg.Chat.ID

	// Voice note
	if msg.Voice != nil {
		b.handleVoiceMessage(ctx, chatID, msg.Voice)
		return
	}

	text := strings.TrimSpace(msg.Text)
	if text == "" {
		_ = b.client.SendMessage(ctx, chatID, "Por ahora solo puedo procesar mensajes de texto y notas de voz.", nil)
		return
	}

	// Deterministic commands (zero LLM quota)
	if strings.HasPrefix(text, "/") {
		cmd := strings.ToLower(strings.Fields(text)[0])
		if at := strings.IndexByte(cmd, '@'); at >= 0 {
			cmd = cmd[:at]
		}
		switch cmd {
		case "/start", "/help":
			_ = b.client.SendMessage(ctx, chatID, helpMessage(), nil)
			return
		case "/mes":
			b.handleMonthSummaryCommand(ctx, chatID)
			return
		case "/cancelar":
			b.handleCancelCommand(ctx, chatID)
			return
		case "/backup":
			b.handleBackupCommand(ctx, chatID)
			return
		}
	}

	// Natural language text -> AI agent
	stopTyping := b.startTypingLoop(ctx, chatID)
	resp, err := b.agent.HandleText(ctx, chatID, text)
	stopTyping()

	if err != nil {
		b.logger.Error("agent HandleText error", "chat_id", chatID, "error", err)
		_ = b.client.SendMessage(ctx, chatID, formatAIErrorForUser(err), nil)
		return
	}

	markup := buildInlineKeyboard(resp)
	if sendErr := b.client.SendMessage(ctx, chatID, resp.Text, markup); sendErr != nil {
		b.logger.Error("telegram sendMessage failed", "chat_id", chatID, "error", sendErr)
	}
}

func (b *Bot) handleVoiceMessage(ctx context.Context, chatID int64, voice *Voice) {
	if voice.FileSize > maxVoiceFileBytes {
		_ = b.client.SendMessage(ctx, chatID, "La nota de voz supera el límite de 5 MB. Probá con un audio más corto.", nil)
		return
	}

	stopTyping := b.startTypingLoop(ctx, chatID)
	defer stopTyping()

	fileInfo, err := b.client.GetFile(ctx, voice.FileID)
	if err != nil {
		b.logger.Error("telegram getFile failed", "file_id", voice.FileID, "error", err)
		_ = b.client.SendMessage(ctx, chatID, "No pude obtener la nota de voz desde Telegram. Intentá de nuevo.", nil)
		return
	}
	audioBytes, err := b.client.DownloadFile(ctx, fileInfo.FilePath)
	if err != nil {
		b.logger.Error("telegram downloadFile failed", "file_path", fileInfo.FilePath, "error", err)
		_ = b.client.SendMessage(ctx, chatID, "No pude descargar la nota de voz. Intentá de nuevo.", nil)
		return
	}

	mimeType := voice.MimeType
	if strings.TrimSpace(mimeType) == "" {
		mimeType = "audio/ogg"
	}

	resp, err := b.agent.HandleAudio(ctx, chatID, audioBytes, mimeType)
	if err != nil {
		b.logger.Error("agent HandleAudio error", "chat_id", chatID, "error", err)
		_ = b.client.SendMessage(ctx, chatID, formatAIErrorForUser(err), nil)
		return
	}

	markup := buildInlineKeyboard(resp)
	if sendErr := b.client.SendMessage(ctx, chatID, resp.Text, markup); sendErr != nil {
		b.logger.Error("telegram sendMessage failed", "chat_id", chatID, "error", sendErr)
	}
}

func (b *Bot) handleCallback(ctx context.Context, cb *CallbackQuery) {
	if !b.isAuthorized(cb.From.ID) {
		b.logger.Warn("ignoring telegram callback from unauthorized user", "user_id", cb.From.ID)
		return
	}

	var chatID, msgID int64
	if cb.Message != nil {
		chatID = cb.Message.Chat.ID
		msgID = cb.Message.MessageID
	}

	parts := strings.Split(cb.Data, ":")
	var (
		replyText string
		err       error
	)

	switch {
	case len(parts) == 3 && parts[0] == "undo":
		resID, parseErr := strconv.ParseInt(parts[2], 10, 64)
		if parseErr != nil {
			replyText = "No pude interpretar la acción de deshacer."
		} else {
			replyText, err = b.agent.UndoAction(ctx, parts[1], resID)
		}

	case len(parts) == 2 && parts[0] == "confirm":
		replyText, err = b.agent.ConfirmAction(ctx, chatID, parts[1])

	case len(parts) == 2 && parts[0] == "cancel":
		replyText, err = b.agent.CancelAction(ctx, chatID, parts[1])

	default:
		replyText = "Acción no reconocida."
	}

	if err != nil {
		b.logger.Error("callback execution error", "data", cb.Data, "error", err)
		replyText = "Hubo un error al ejecutar la acción. Intentá desde la web o volvé a probar."
	}

	_ = b.client.AnswerCallbackQuery(ctx, cb.ID, "Procesado")
	if chatID != 0 && msgID != 0 {
		_ = b.client.ClearInlineKeyboard(ctx, chatID, msgID)
	}
	if chatID != 0 && replyText != "" {
		_ = b.client.SendMessage(ctx, chatID, replyText, nil)
	}
}

func (b *Bot) handleMonthSummaryCommand(ctx context.Context, chatID int64) {
	month := domain.CurrentMonth(b.nowFn(), b.loc)
	dash, err := b.metrics.GetMonthlyDashboard(ctx, string(month))
	if err != nil {
		b.logger.Error("command /mes failed", "error", err)
		_ = b.client.SendMessage(ctx, chatID, "No pude calcular el resumen del mes.", nil)
		return
	}

	cur := b.baseCurrency
	text := fmt.Sprintf(
		"📊 Resumen %s (%s)\n\n"+
			"• Ingresos totales: %s %.2f (sueldo %.2f + variables %.2f)\n"+
			"• Gastos reales: %s %.2f\n"+
			"• Saldo actual: %s %.2f\n"+
			"• Gastos pendientes: %s %.2f\n"+
			"• Proyección de cierre: %s %.2f",
		dash.Month, cur,
		cur, domain.CentsToDecimal(dash.TotalIncomeCents),
		domain.CentsToDecimal(dash.BaseSalaryCents),
		domain.CentsToDecimal(dash.VariableIncomeCents),
		cur, domain.CentsToDecimal(dash.TotalSpentCents),
		cur, domain.CentsToDecimal(dash.CurrentBalanceCents),
		cur, domain.CentsToDecimal(dash.PendingExpensesCents),
		cur, domain.CentsToDecimal(dash.ProjectedClosingBalanceCents),
	)
	_ = b.client.SendMessage(ctx, chatID, text, nil)
}

func (b *Bot) handleCancelCommand(ctx context.Context, chatID int64) {
	cancelled, err := b.agent.ClearChat(ctx, chatID)
	if err != nil {
		b.logger.Error("command /cancelar failed", "error", err)
		_ = b.client.SendMessage(ctx, chatID, "No pude limpiar el estado del chat.", nil)
		return
	}
	msg := "🧹 Contexto de conversación reiniciado."
	if cancelled > 0 {
		msg += fmt.Sprintf(" Se cancelaron %d confirmación(es) pendiente(s).", cancelled)
	}
	_ = b.client.SendMessage(ctx, chatID, msg, nil)
}

func (b *Bot) handleBackupCommand(ctx context.Context, chatID int64) {
	snap, err := b.backup.CreateSnapshot(ctx)
	if err != nil {
		b.logger.Error("command /backup snapshot failed", "error", err)
		_ = b.client.SendMessage(ctx, chatID, "No pude generar el backup de la base de datos.", nil)
		return
	}
	defer snap.Cleanup()

	f, err := os.Open(snap.Path)
	if err != nil {
		b.logger.Error("command /backup open failed", "error", err)
		_ = b.client.SendMessage(ctx, chatID, "No pude leer el archivo de backup.", nil)
		return
	}
	defer f.Close()

	caption := fmt.Sprintf("💾 Backup SQLite de Budgeteate (%s, %.1f KB)", snap.Filename, float64(snap.Size)/1024.0)
	if err := b.client.SendDocument(ctx, chatID, snap.Filename, f, caption); err != nil {
		b.logger.Error("command /backup sendDocument failed", "error", err)
		_ = b.client.SendMessage(ctx, chatID, "No pude enviar el archivo de backup por Telegram.", nil)
	}
}

func (b *Bot) startTypingLoop(ctx context.Context, chatID int64) func() {
	typingCtx, cancel := context.WithCancel(ctx)
	_ = b.client.SendChatAction(typingCtx, chatID, "typing")
	go func() {
		ticker := time.NewTicker(4 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-typingCtx.Done():
				return
			case <-ticker.C:
				_ = b.client.SendChatAction(typingCtx, chatID, "typing")
			}
		}
	}()
	return cancel
}

func buildInlineKeyboard(resp agent.Response) *InlineKeyboardMarkup {
	var rows [][]InlineKeyboardButton

	for _, u := range resp.UndoActions {
		rows = append(rows, []InlineKeyboardButton{
			{
				Text:         "↩️ Deshacer",
				CallbackData: fmt.Sprintf("undo:%s:%d", u.ResourceType, u.ResourceID),
			},
		})
	}

	for _, p := range resp.PendingConfirmations {
		rows = append(rows, []InlineKeyboardButton{
			{
				Text:         "✅ Confirmar",
				CallbackData: "confirm:" + p.ActionID,
			},
			{
				Text:         "❌ Cancelar",
				CallbackData: "cancel:" + p.ActionID,
			},
		})
	}

	if len(rows) == 0 {
		return nil
	}
	return &InlineKeyboardMarkup{InlineKeyboard: rows}
}

func formatAIErrorForUser(err error) string {
	switch {
	case errors.Is(err, ai.ErrRateLimited):
		return "⏳ El proveedor de IA alcanzó el límite temporal de consultas. Probá de nuevo en unos momentos."
	case errors.Is(err, ai.ErrAuthFailed):
		return "🔑 Error de autenticación con el proveedor de IA. Revisá tu AI_API_KEY en el archivo .env."
	case errors.Is(err, ai.ErrTimeout):
		return "⌛ El proveedor de IA tardó demasiado en responder. Intentá nuevamente."
	case errors.Is(err, ai.ErrProviderUnavailable):
		return "🌐 El proveedor de IA no está disponible en este momento. Probá más tarde."
	default:
		return "⚠️ No pude procesar tu mensaje en este momento. Intentá de nuevo o revisá los logs."
	}
}

func helpMessage() string {
	return "👋 Hola! Soy Budgeteate, tu asistente de finanzas personales.\n\n" +
		"Podés escribirme o mandarme notas de voz en lenguaje natural:\n" +
		"• \"Compré un alfajor y me costó 1000 pesos\"\n" +
		"• \"Pagué la luz, fueron 35000, marcala como pagada\"\n" +
		"• \"¿Cómo van los gastos del mes? ¿Me estoy sobregirando?\"\n" +
		"• \"Borrá el último gasto de kiosco\"\n\n" +
		"Comandos rápidos:\n" +
		"/mes — Resumen instantáneo del mes actual\n" +
		"/backup — Descargar copia consistente de tu SQLite\n" +
		"/cancelar — Limpiar memoria y cancelaciones pendientes\n" +
		"/help — Mostrar esta ayuda"
}
