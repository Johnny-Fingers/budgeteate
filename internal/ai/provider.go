package ai

import (
	"context"
	"encoding/json"
	"errors"
)

// Normalized provider errors isolate vendor HTTP status codes from the agent and bot.
var (
	ErrRateLimited         = errors.New("ai provider rate limited")
	ErrAuthFailed          = errors.New("ai provider authentication failed")
	ErrTimeout             = errors.New("ai provider timed out")
	ErrUnsupportedMedia    = errors.New("ai provider does not support this media type")
	ErrProviderUnavailable = errors.New("ai provider temporarily unavailable")
	ErrInvalidResponse     = errors.New("ai provider returned an invalid response")
)

// Capabilities declares which features a concrete LLM adapter supports natively.
type Capabilities struct {
	SupportsTools  bool
	SupportsAudio  bool
	SupportsImages bool
}

// Provider is the single vendor-agnostic contract every LLM backend must satisfy.
// Swapping Gemini for OpenAI, Anthropic, Groq, OpenRouter, or Ollama only requires
// implementing this interface and registering it in Registry.
type Provider interface {
	Name() string
	Capabilities() Capabilities
	Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error)
}

// AudioTranscriber is an optional fallback contract for text-only LLM providers
// that do not accept native audio input.
type AudioTranscriber interface {
	Transcribe(ctx context.Context, audio []byte, mimeType string) (string, error)
}

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type MediaPart struct {
	MimeType string
	Data     []byte
}

type Part struct {
	Text  string
	Media *MediaPart
}

func TextPart(text string) Part {
	return Part{Text: text}
}

func AudioPart(mimeType string, data []byte) Part {
	return Part{
		Media: &MediaPart{
			MimeType: mimeType,
			Data:     data,
		},
	}
}

type ToolCall struct {
	ID        string
	Name      string
	Arguments json.RawMessage
	// Metadata preserves opaque provider-specific round-trip state (e.g. Gemini thoughtSignature)
	// without leaking vendor types into the agnostic agent layer.
	Metadata map[string]string
}

type ToolResult struct {
	CallID  string
	Name    string
	Content string
	IsError bool
}

type Message struct {
	Role       Role
	Parts      []Part
	ToolCalls  []ToolCall
	ToolResult *ToolResult
}

func UserTextMessage(text string) Message {
	return Message{
		Role:  RoleUser,
		Parts: []Part{TextPart(text)},
	}
}

func AssistantMessage(text string, toolCalls ...ToolCall) Message {
	var parts []Part
	if text != "" {
		parts = []Part{TextPart(text)}
	}
	return Message{
		Role:      RoleAssistant,
		Parts:     parts,
		ToolCalls: toolCalls,
	}
}

func ToolResultMessage(res ToolResult) Message {
	return Message{
		Role:       RoleTool,
		ToolResult: &res,
	}
}

// ToolDefinition describes a callable tool using standard JSON Schema (object).
type ToolDefinition struct {
	Name        string
	Description string
	Parameters  map[string]any
}

type GenerateRequest struct {
	SystemPrompt string
	Messages     []Message
	Tools        []ToolDefinition
	Temperature  *float64
	MaxTokens    int
}

type Usage struct {
	InputTokens  int
	OutputTokens int
	TotalTokens  int
}

type GenerateResponse struct {
	Text         string
	ToolCalls    []ToolCall
	FinishReason string
	Usage        Usage
}
