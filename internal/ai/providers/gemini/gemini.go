package gemini

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/config"
)

const (
	defaultBaseURL = "https://generativelanguage.googleapis.com"
	defaultModel   = "gemini-2.5-flash"
	defaultTimeout = 30 * time.Second
)

func init() {
	ai.RegisterProvider("gemini", func(cfg config.AIConfig) (ai.Provider, error) {
		return New(cfg)
	})
}

// Provider implements ai.Provider against the Google Gemini REST API.
// All Gemini wire types are strictly private to this package.
type Provider struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

type Option func(*Provider)

func WithHTTPClient(c *http.Client) Option {
	return func(p *Provider) {
		if c != nil {
			p.httpClient = c
		}
	}
}

func WithBaseURL(u string) Option {
	return func(p *Provider) {
		if strings.TrimSpace(u) != "" {
			p.baseURL = strings.TrimRight(strings.TrimSpace(u), "/")
		}
	}
}

func New(cfg config.AIConfig, opts ...Option) (*Provider, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, fmt.Errorf("gemini provider: %w (missing AI_API_KEY)", ai.ErrAuthFailed)
	}

	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = defaultModel
	}

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	p := &Provider{
		apiKey:     apiKey,
		model:      model,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: timeout},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p, nil
}

func (p *Provider) Name() string {
	return "gemini"
}

func (p *Provider) Capabilities() ai.Capabilities {
	return ai.Capabilities{
		SupportsTools:  true,
		SupportsAudio:  true,
		SupportsImages: true,
	}
}

// --- Private Gemini REST API wire types ---

type generateRequestBody struct {
	SystemInstruction *content          `json:"systemInstruction,omitempty"`
	Contents          []content         `json:"contents"`
	Tools             []toolBundle      `json:"tools,omitempty"`
	GenerationConfig  *generationConfig `json:"generationConfig,omitempty"`
}

type generationConfig struct {
	Temperature     *float64 `json:"temperature,omitempty"`
	MaxOutputTokens int      `json:"maxOutputTokens,omitempty"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

type part struct {
	Text             string            `json:"text,omitempty"`
	Thought          bool              `json:"thought,omitempty"`
	ThoughtSignature string            `json:"thoughtSignature,omitempty"`
	InlineData       *inlineData       `json:"inlineData,omitempty"`
	FunctionCall     *functionCall     `json:"functionCall,omitempty"`
	FunctionResponse *functionResponse `json:"functionResponse,omitempty"`
}

type inlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type functionCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args,omitempty"`
}

type functionResponse struct {
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type toolBundle struct {
	FunctionDeclarations []functionDeclaration `json:"functionDeclarations"`
}

type functionDeclaration struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type generateResponseBody struct {
	Candidates    []candidate    `json:"candidates"`
	UsageMetadata *usageMetadata `json:"usageMetadata,omitempty"`
	Error         *apiErrorBody  `json:"error,omitempty"`
}

type candidate struct {
	Content      content `json:"content"`
	FinishReason string  `json:"finishReason"`
}

type usageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

type apiErrorBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

func (p *Provider) Generate(ctx context.Context, req ai.GenerateRequest) (ai.GenerateResponse, error) {
	wireReq, err := toWireRequest(req)
	if err != nil {
		return ai.GenerateResponse{}, err
	}

	payload, err := json.Marshal(wireReq)
	if err != nil {
		return ai.GenerateResponse{}, fmt.Errorf("gemini marshal request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", p.baseURL, p.model)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return ai.GenerateResponse{}, fmt.Errorf("gemini build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", p.apiKey)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "Client.Timeout") {
			return ai.GenerateResponse{}, fmt.Errorf("%w: %v", ai.ErrTimeout, err)
		}
		return ai.GenerateResponse{}, fmt.Errorf("%w: %v", ai.ErrProviderUnavailable, err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return ai.GenerateResponse{}, fmt.Errorf("gemini read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ai.GenerateResponse{}, mapHTTPError(resp.StatusCode, rawBody)
	}

	var wireResp generateResponseBody
	if err := json.Unmarshal(rawBody, &wireResp); err != nil {
		return ai.GenerateResponse{}, fmt.Errorf("%w: decode gemini json: %v", ai.ErrInvalidResponse, err)
	}
	if len(wireResp.Candidates) == 0 {
		return ai.GenerateResponse{}, fmt.Errorf("%w: gemini returned zero candidates", ai.ErrInvalidResponse)
	}

	cand := wireResp.Candidates[0]
	var textParts []string
	var calls []ai.ToolCall

	for i, pt := range cand.Content.Parts {
		if pt.Text != "" && !pt.Thought {
			textParts = append(textParts, pt.Text)
		}
		if pt.FunctionCall != nil {
			args := pt.FunctionCall.Args
			if len(args) == 0 {
				args = json.RawMessage(`{}`)
			}
			var meta map[string]string
			if pt.ThoughtSignature != "" {
				meta = map[string]string{"gemini_thought_signature": pt.ThoughtSignature}
			}
			calls = append(calls, ai.ToolCall{
				ID:        fmt.Sprintf("call_%d_%s", i+1, pt.FunctionCall.Name),
				Name:      pt.FunctionCall.Name,
				Arguments: args,
				Metadata:  meta,
			})
		}
	}

	out := ai.GenerateResponse{
		Text:         strings.TrimSpace(strings.Join(textParts, "\n")),
		ToolCalls:    calls,
		FinishReason: cand.FinishReason,
	}
	if wireResp.UsageMetadata != nil {
		out.Usage = ai.Usage{
			InputTokens:  wireResp.UsageMetadata.PromptTokenCount,
			OutputTokens: wireResp.UsageMetadata.CandidatesTokenCount,
			TotalTokens:  wireResp.UsageMetadata.TotalTokenCount,
		}
	}

	return out, nil
}

func toWireRequest(req ai.GenerateRequest) (generateRequestBody, error) {
	body := generateRequestBody{}

	if strings.TrimSpace(req.SystemPrompt) != "" {
		body.SystemInstruction = &content{
			Parts: []part{{Text: req.SystemPrompt}},
		}
	}

	if req.Temperature != nil || req.MaxTokens > 0 {
		body.GenerationConfig = &generationConfig{
			Temperature:     req.Temperature,
			MaxOutputTokens: req.MaxTokens,
		}
	}

	if len(req.Tools) > 0 {
		decls := make([]functionDeclaration, 0, len(req.Tools))
		for _, t := range req.Tools {
			decls = append(decls, functionDeclaration{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Parameters,
			})
		}
		body.Tools = []toolBundle{{FunctionDeclarations: decls}}
	}

	for _, msg := range req.Messages {
		switch msg.Role {
		case ai.RoleUser:
			parts := make([]part, 0, len(msg.Parts))
			for _, pt := range msg.Parts {
				if pt.Text != "" {
					parts = append(parts, part{Text: pt.Text})
				}
				if pt.Media != nil {
					parts = append(parts, part{
						InlineData: &inlineData{
							MimeType: pt.Media.MimeType,
							Data:     base64.StdEncoding.EncodeToString(pt.Media.Data),
						},
					})
				}
			}
			if len(parts) > 0 {
				body.Contents = append(body.Contents, content{Role: "user", Parts: parts})
			}

		case ai.RoleAssistant:
			parts := make([]part, 0, len(msg.Parts)+len(msg.ToolCalls))
			for _, pt := range msg.Parts {
				if pt.Text != "" {
					parts = append(parts, part{Text: pt.Text})
				}
			}
			for _, tc := range msg.ToolCalls {
				args := tc.Arguments
				if len(args) == 0 {
					args = json.RawMessage(`{}`)
				}
				parts = append(parts, part{
					ThoughtSignature: tc.Metadata["gemini_thought_signature"],
					FunctionCall: &functionCall{
						Name: tc.Name,
						Args: args,
					},
				})
			}
			if len(parts) > 0 {
				body.Contents = append(body.Contents, content{Role: "model", Parts: parts})
			}

		case ai.RoleTool:
			if msg.ToolResult == nil {
				continue
			}
			frPart := part{
				FunctionResponse: &functionResponse{
					Name:     msg.ToolResult.Name,
					Response: normalizeToolResponseObject(msg.ToolResult.Content, msg.ToolResult.IsError),
				},
			}
			// Group consecutive tool responses into a single "user" content turn as required by Gemini.
			if n := len(body.Contents); n > 0 && body.Contents[n-1].Role == "user" &&
				len(body.Contents[n-1].Parts) > 0 && body.Contents[n-1].Parts[0].FunctionResponse != nil {
				body.Contents[n-1].Parts = append(body.Contents[n-1].Parts, frPart)
			} else {
				body.Contents = append(body.Contents, content{
					Role:  "user",
					Parts: []part{frPart},
				})
			}
		}
	}

	return body, nil
}

func normalizeToolResponseObject(raw string, isError bool) map[string]any {
	if isError {
		return map[string]any{"error": raw}
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err == nil && obj != nil {
		return obj
	}
	var anyVal any
	if err := json.Unmarshal([]byte(raw), &anyVal); err == nil {
		return map[string]any{"result": anyVal}
	}
	return map[string]any{"result": raw}
}

func mapHTTPError(status int, body []byte) error {
	var errWrap struct {
		Error *apiErrorBody `json:"error"`
	}
	msg := strings.TrimSpace(string(body))
	if json.Unmarshal(body, &errWrap) == nil && errWrap.Error != nil && errWrap.Error.Message != "" {
		msg = errWrap.Error.Message
	}

	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return fmt.Errorf("%w: gemini (%d): %s", ai.ErrAuthFailed, status, msg)
	case status == http.StatusTooManyRequests:
		return fmt.Errorf("%w: gemini (%d): %s", ai.ErrRateLimited, status, msg)
	case status == http.StatusRequestTimeout || status == http.StatusGatewayTimeout:
		return fmt.Errorf("%w: gemini (%d): %s", ai.ErrTimeout, status, msg)
	case status >= 500:
		return fmt.Errorf("%w: gemini (%d): %s", ai.ErrProviderUnavailable, status, msg)
	default:
		return fmt.Errorf("%w: gemini (%d): %s", ai.ErrInvalidResponse, status, msg)
	}
}
