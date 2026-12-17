package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/domain"
)

// ToolContext supplies execution metadata for a single agent turn.
type ToolContext struct {
	ChatID       int64
	Now          time.Time
	Location     *time.Location
	BaseCurrency string
}

// UndoAction describes a direct write that can be immediately reverted (e.g. via inline button).
type UndoAction struct {
	ResourceType string // "expense" | "variable_income"
	ResourceID   int64
	Label        string
}

// PendingConfirmation describes a sensitive action waiting for explicit user approval.
type PendingConfirmation struct {
	ActionID   string
	ActionType string
	Summary    string
}

// BudgetAlertNote carries structured alert info when an expense approaches or exceeds budget.
type BudgetAlertNote struct {
	Level   domain.AlertLevel
	Message string
}

// ToolOutput is returned by every tool execution.
type ToolOutput struct {
	Data                 any
	UndoActions          []UndoAction
	PendingConfirmations []PendingConfirmation
	BudgetAlerts         []BudgetAlertNote
}

// Tool is a single financial capability exposed to the AI agent.
type Tool interface {
	Definition() ai.ToolDefinition
	Execute(ctx context.Context, tctx ToolContext, args json.RawMessage) (ToolOutput, error)
}

// Registry stores all registered financial tools and dispatches tool calls by name.
type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

func (r *Registry) Register(t Tool) {
	def := t.Definition()
	r.tools[def.Name] = t
}

func (r *Registry) Definitions() []ai.ToolDefinition {
	names := make([]string, 0, len(r.tools))
	for n := range r.tools {
		names = append(names, n)
	}
	sort.Strings(names)

	defs := make([]ai.ToolDefinition, 0, len(names))
	for _, n := range names {
		defs = append(defs, r.tools[n].Definition())
	}
	return defs
}

func (r *Registry) Execute(ctx context.Context, tctx ToolContext, call ai.ToolCall) (ToolOutput, error) {
	t, ok := r.tools[call.Name]
	if !ok {
		return ToolOutput{}, fmt.Errorf("unknown tool %q", call.Name)
	}
	args := call.Arguments
	if len(args) == 0 {
		args = json.RawMessage(`{}`)
	}
	return t.Execute(ctx, tctx, args)
}

type funcTool struct {
	def ai.ToolDefinition
	fn  func(ctx context.Context, tctx ToolContext, args json.RawMessage) (ToolOutput, error)
}

func (f funcTool) Definition() ai.ToolDefinition {
	return f.def
}

func (f funcTool) Execute(ctx context.Context, tctx ToolContext, args json.RawMessage) (ToolOutput, error) {
	return f.fn(ctx, tctx, args)
}

func newFuncTool(
	def ai.ToolDefinition,
	fn func(ctx context.Context, tctx ToolContext, args json.RawMessage) (ToolOutput, error),
) Tool {
	return funcTool{def: def, fn: fn}
}
