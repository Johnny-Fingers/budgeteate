package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/ai/tools"
	"github.com/Johnny-Fingers/budgeteate/internal/domain"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

const (
	defaultMaxIterations = 6
	maxMemoryMessages    = 10
	memoryTTL            = 30 * time.Minute
	maxAudioBytes        = 5 << 20 // 5 MiB
)

// Response is the channel-agnostic output produced by a single agent turn.
type Response struct {
	Text                 string
	UndoActions          []tools.UndoAction
	PendingConfirmations []tools.PendingConfirmation
	BudgetAlerts         []tools.BudgetAlertNote
}

type chatMemory struct {
	messages []ai.Message
	lastSeen time.Time
}

type Deps struct {
	Provider      ai.Provider
	Transcriber   ai.AudioTranscriber // optional fallback for text-only providers
	Catalog       *service.CatalogService
	Income        *service.IncomeService
	Budget        *service.BudgetService
	Expenses      *service.ExpenseService
	Metrics       *service.MetricsService
	PendingRepo   *repository.PendingActionRepository
	BaseCurrency  string
	Location      *time.Location
	MaxIterations int
}

// Agent orchestrates vendor-agnostic LLM turns, tool calling, short-term memory,
// voice input routing, budget alerts, and deterministic confirm/undo actions.
type Agent struct {
	provider      ai.Provider
	transcriber   ai.AudioTranscriber
	registry      *tools.Registry
	catalog       *service.CatalogService
	income        *service.IncomeService
	budget        *service.BudgetService
	expenses      *service.ExpenseService
	pendingRepo   *repository.PendingActionRepository
	baseCurrency  string
	loc           *time.Location
	maxIterations int
	nowFn         func() time.Time

	mu     sync.Mutex
	memory map[int64]*chatMemory
}

func New(deps Deps) *Agent {
	reg := tools.NewRegistry()
	tools.RegisterFinancialTools(reg, tools.FinancialDeps{
		Catalog:  deps.Catalog,
		Income:   deps.Income,
		Budget:   deps.Budget,
		Expenses: deps.Expenses,
		Metrics:  deps.Metrics,
		Pending:  deps.PendingRepo,
	})

	maxIter := deps.MaxIterations
	if maxIter <= 0 {
		maxIter = defaultMaxIterations
	}

	return &Agent{
		provider:      deps.Provider,
		transcriber:   deps.Transcriber,
		registry:      reg,
		catalog:       deps.Catalog,
		income:        deps.Income,
		budget:        deps.Budget,
		expenses:      deps.Expenses,
		pendingRepo:   deps.PendingRepo,
		baseCurrency:  strings.ToUpper(strings.TrimSpace(deps.BaseCurrency)),
		loc:           deps.Location,
		maxIterations: maxIter,
		nowFn:         time.Now,
		memory:        make(map[int64]*chatMemory),
	}
}

func (a *Agent) HandleText(ctx context.Context, chatID int64, text string) (Response, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Response{Text: "No recibí texto en el mensaje."}, nil
	}
	return a.runTurn(ctx, chatID, ai.UserTextMessage(text), text)
}

// HandleAudio routes voice messages agnostically based on Provider.Capabilities().
func (a *Agent) HandleAudio(ctx context.Context, chatID int64, audio []byte, mimeType string) (Response, error) {
	if len(audio) == 0 {
		return Response{Text: "La nota de voz llegó vacía."}, nil
	}
	if len(audio) > maxAudioBytes {
		return Response{Text: "La nota de voz es demasiado larga (máximo 5 MB). Probá con un audio más corto."}, nil
	}
	if strings.TrimSpace(mimeType) == "" {
		mimeType = "audio/ogg"
	}

	if a.provider.Capabilities().SupportsAudio {
		userMsg := ai.Message{
			Role: ai.RoleUser,
			Parts: []ai.Part{
				ai.TextPart("Escuchá esta nota de voz del usuario, interpretá su pedido financiero y ejecutá las herramientas necesarias."),
				ai.AudioPart(mimeType, audio),
			},
		}
		return a.runTurn(ctx, chatID, userMsg, "[Nota de voz]")
	}

	if a.transcriber != nil {
		transcript, err := a.transcriber.Transcribe(ctx, audio, mimeType)
		if err != nil {
			return Response{}, fmt.Errorf("transcribe audio: %w", err)
		}
		transcript = strings.TrimSpace(transcript)
		if transcript == "" {
			return Response{Text: "No pude entender lo que dijiste en el audio. ¿Podés repetirlo o escribirlo?"}, nil
		}
		return a.HandleText(ctx, chatID, transcript)
	}

	return Response{
		Text: fmt.Sprintf("El proveedor de IA activo (%s) no soporta notas de voz en este momento. Escribime el mensaje en texto o cambiá a un proveedor con soporte de audio.", a.provider.Name()),
	}, nil
}

func (a *Agent) runTurn(ctx context.Context, chatID int64, userMsg ai.Message, memoryLabel string) (Response, error) {
	now := a.nowFn()
	catalog, err := a.catalog.ListAreasWithItems(ctx, false)
	if err != nil {
		return Response{}, fmt.Errorf("load catalog for prompt: %w", err)
	}
	systemPrompt := buildSystemPrompt(now, a.loc, a.baseCurrency, catalog)

	history := a.loadHistory(chatID, now)
	turnMessages := make([]ai.Message, 0, len(history)+1)
	turnMessages = append(turnMessages, history...)
	turnMessages = append(turnMessages, userMsg)

	var (
		undoActions   []tools.UndoAction
		confirmations []tools.PendingConfirmation
		alerts        []tools.BudgetAlertNote
		finalText     string
	)

	tctx := tools.ToolContext{
		ChatID:       chatID,
		Now:          now,
		Location:     a.loc,
		BaseCurrency: a.baseCurrency,
	}

	toolDefs := a.registry.Definitions()
	temp := 0.2

	for iter := 0; iter < a.maxIterations; iter++ {
		resp, err := a.provider.Generate(ctx, ai.GenerateRequest{
			SystemPrompt: systemPrompt,
			Messages:     turnMessages,
			Tools:        toolDefs,
			Temperature:  &temp,
		})
		if err != nil {
			return Response{}, err
		}

		if len(resp.ToolCalls) == 0 {
			finalText = strings.TrimSpace(resp.Text)
			break
		}

		turnMessages = append(turnMessages, ai.AssistantMessage(resp.Text, resp.ToolCalls...))

		for _, call := range resp.ToolCalls {
			out, execErr := a.registry.Execute(ctx, tctx, call)
			if execErr != nil {
				turnMessages = append(turnMessages, ai.ToolResultMessage(ai.ToolResult{
					CallID:  call.ID,
					Name:    call.Name,
					Content: execErr.Error(),
					IsError: true,
				}))
				continue
			}

			undoActions = append(undoActions, out.UndoActions...)
			confirmations = append(confirmations, out.PendingConfirmations...)
			alerts = append(alerts, out.BudgetAlerts...)

			encoded, _ := json.Marshal(out.Data)
			turnMessages = append(turnMessages, ai.ToolResultMessage(ai.ToolResult{
				CallID:  call.ID,
				Name:    call.Name,
				Content: string(encoded),
			}))
		}
	}

	if finalText == "" {
		if len(confirmations) > 0 {
			finalText = "Necesito tu confirmación para continuar:\n• " + confirmations[0].Summary
		} else {
			finalText = "No pude completar la operación dentro del límite de pasos. Probá reformular el pedido."
		}
	}

	// Safety net: ensure any budget warning/exceeded alert is visible in the user reply.
	for _, al := range alerts {
		if al.Message != "" && !strings.Contains(finalText, "⚠️") && !strings.Contains(finalText, "🚨") {
			finalText = finalText + "\n\n" + al.Message
		}
	}

	// Store compact text-only turn in sliding-window memory (never keep raw audio bytes in RAM).
	a.appendHistory(chatID, now, ai.UserTextMessage(memoryLabel), ai.AssistantMessage(finalText))

	return Response{
		Text:                 finalText,
		UndoActions:          undoActions,
		PendingConfirmations: confirmations,
		BudgetAlerts:         alerts,
	}, nil
}

// ConfirmAction deterministically executes an approved pending action without calling the LLM.
func (a *Agent) ConfirmAction(ctx context.Context, chatID int64, actionID string) (string, error) {
	act, err := a.pendingRepo.GetByID(ctx, actionID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "Esta acción ya no existe o expiró.", nil
		}
		return "", err
	}
	if act.ChatID != chatID {
		return "No tenés permiso para confirmar esta acción.", nil
	}
	if act.Status != repository.PendingStatusPending {
		return fmt.Sprintf("Esta acción ya fue procesada (%s).", act.Status), nil
	}
	if a.nowFn().UTC().After(act.ExpiresAt) {
		_, _ = a.pendingRepo.TransitionPending(ctx, actionID, chatID, repository.PendingStatusExpired)
		return "Esta confirmación expiró. Volvé a pedir la operación si todavía la querés hacer.", nil
	}

	ok, err := a.pendingRepo.TransitionPending(ctx, actionID, chatID, repository.PendingStatusConfirmed)
	if err != nil {
		return "", err
	}
	if !ok {
		return "Esta acción ya fue procesada.", nil
	}

	switch act.ActionType {
	case tools.ActionDeleteExpense:
		var p tools.DeleteExpensePayload
		if err := json.Unmarshal([]byte(act.PayloadJSON), &p); err != nil {
			return "", err
		}
		if err := a.expenses.DeleteExpense(ctx, p.ExpenseID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return fmt.Sprintf("El gasto #%d ya había sido eliminado.", p.ExpenseID), nil
			}
			return "", err
		}
		return fmt.Sprintf("✅ Confirmado: gasto #%d eliminado.", p.ExpenseID), nil

	case tools.ActionUpdateExpense:
		var p tools.UpdateExpensePayload
		if err := json.Unmarshal([]byte(act.PayloadJSON), &p); err != nil {
			return "", err
		}
		existing, err := a.expenses.GetExpenseByID(ctx, p.ExpenseID)
		if err != nil {
			return "", err
		}
		in := service.ExpenseInput{
			ItemID:          existing.ItemID,
			Description:     existing.Description,
			AmountBaseCents: existing.AmountBaseCents,
			ExpenseDate:     existing.ExpenseDate,
		}
		if p.ItemID != nil {
			in.ItemID = *p.ItemID
		}
		if p.Description != nil {
			in.Description = *p.Description
		}
		if p.AmountBaseCents != nil {
			in.AmountBaseCents = *p.AmountBaseCents
		}
		if p.ExpenseDate != nil {
			in.ExpenseDate = *p.ExpenseDate
		}
		updated, err := a.expenses.UpdateExpense(ctx, p.ExpenseID, in)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("✅ Confirmado: gasto #%d actualizado (%s — %s %.2f).",
			updated.ID, updated.Description, a.baseCurrency, domain.CentsToDecimal(updated.AmountBaseCents)), nil

	case tools.ActionUpsertBudgetEntry:
		var p tools.UpsertBudgetEntryPayload
		if err := json.Unmarshal([]byte(act.PayloadJSON), &p); err != nil {
			return "", err
		}
		entry, err := a.budget.UpsertBudgetEntry(ctx, p.Month, p.ItemID, p.BudgetedCents)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("✅ Confirmado: presupuesto actualizado para %s en %s %.2f.",
			entry.Month, a.baseCurrency, domain.CentsToDecimal(entry.BudgetedCents)), nil

	case tools.ActionCreateItem:
		var p tools.CreateItemPayload
		if err := json.Unmarshal([]byte(act.PayloadJSON), &p); err != nil {
			return "", err
		}
		item, err := a.catalog.CreateItem(ctx, p.AreaID, p.Name, 0)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("✅ Confirmado: ítem %q creado en %s (id=%d).", item.Name, item.AreaName, item.ID), nil

	default:
		return "", fmt.Errorf("unsupported pending action type %q", act.ActionType)
	}
}

// CancelAction marks a pending action as cancelled deterministically.
func (a *Agent) CancelAction(ctx context.Context, chatID int64, actionID string) (string, error) {
	ok, err := a.pendingRepo.TransitionPending(ctx, actionID, chatID, repository.PendingStatusCancelled)
	if err != nil {
		return "", err
	}
	if !ok {
		return "Esta acción ya había sido procesada o cancelada.", nil
	}
	return "❌ Acción cancelada. No se modificó ningún dato.", nil
}

// UndoAction deterministically reverts a direct write (expense or variable_income).
func (a *Agent) UndoAction(ctx context.Context, resourceType string, resourceID int64) (string, error) {
	switch resourceType {
	case "expense":
		if err := a.expenses.DeleteExpense(ctx, resourceID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return fmt.Sprintf("El gasto #%d ya había sido deshecho.", resourceID), nil
			}
			return "", err
		}
		return fmt.Sprintf("↩️ Listo, deshice y eliminé el gasto #%d.", resourceID), nil

	case "variable_income":
		if err := a.income.DeleteVariableIncome(ctx, resourceID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return fmt.Sprintf("El ingreso variable #%d ya había sido deshecho.", resourceID), nil
			}
			return "", err
		}
		return fmt.Sprintf("↩️ Listo, deshice y eliminé el ingreso extra #%d.", resourceID), nil

	default:
		return "", fmt.Errorf("unsupported undo resource type %q", resourceType)
	}
}

// ClearChat resets short-term memory and cancels any open pending confirmations for chatID.
func (a *Agent) ClearChat(ctx context.Context, chatID int64) (int, error) {
	a.mu.Lock()
	delete(a.memory, chatID)
	a.mu.Unlock()
	return a.pendingRepo.CancelAllForChat(ctx, chatID)
}

func (a *Agent) loadHistory(chatID int64, now time.Time) []ai.Message {
	a.mu.Lock()
	defer a.mu.Unlock()

	mem, ok := a.memory[chatID]
	if !ok || now.Sub(mem.lastSeen) > memoryTTL {
		delete(a.memory, chatID)
		return nil
	}
	cp := make([]ai.Message, len(mem.messages))
	copy(cp, mem.messages)
	return cp
}

func (a *Agent) appendHistory(chatID int64, now time.Time, msgs ...ai.Message) {
	a.mu.Lock()
	defer a.mu.Unlock()

	mem, ok := a.memory[chatID]
	if !ok || now.Sub(mem.lastSeen) > memoryTTL {
		mem = &chatMemory{}
		a.memory[chatID] = mem
	}
	mem.messages = append(mem.messages, msgs...)
	if len(mem.messages) > maxMemoryMessages {
		mem.messages = mem.messages[len(mem.messages)-maxMemoryMessages:]
	}
	mem.lastSeen = now
}
