package gemini

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/config"
)

func TestGeminiTextAudioAndToolCallRoundTrip(t *testing.T) {
	var captured generateRequestBody
	var capturedAPIKey string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAPIKey = r.Header.Get("x-goog-api-key")
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode gemini request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"candidates": [{
				"content": {
					"role": "model",
					"parts": [
						{"text": "internal reasoning", "thought": true},
						{"functionCall": {"name": "add_expense", "args": {"item_id": 5, "amount": 1000, "description": "Alfajor"}}, "thoughtSignature": "sig-abc-123"}
					]
				},
				"finishReason": "STOP"
			}],
			"usageMetadata": {"promptTokenCount": 50, "candidatesTokenCount": 12, "totalTokenCount": 62}
		}`))
	}))
	defer ts.Close()

	provider, err := New(config.AIConfig{
		Provider: "gemini",
		Model:    "gemini-2.5-flash",
		APIKey:   "secret-gemini-key",
	}, WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	if err != nil {
		t.Fatalf("New gemini provider: %v", err)
	}

	audioPayload := []byte("fake-ogg-bytes")
	resp, err := provider.Generate(context.Background(), ai.GenerateRequest{
		SystemPrompt: "Sos un asistente financiero.",
		Messages: []ai.Message{
			{
				Role: ai.RoleUser,
				Parts: []ai.Part{
					ai.TextPart("Procesá este audio"),
					ai.AudioPart("audio/ogg", audioPayload),
				},
			},
			ai.AssistantMessage("", ai.ToolCall{
				ID:        "c1",
				Name:      "list_areas_and_items",
				Arguments: json.RawMessage(`{}`),
				Metadata:  map[string]string{"gemini_thought_signature": "prev-sig-999"},
			}),
			ai.ToolResultMessage(ai.ToolResult{CallID: "c1", Name: "list_areas_and_items", Content: `[{"id":5,"name":"Kiosco"}]`}),
		},
		Tools: []ai.ToolDefinition{
			{
				Name:        "add_expense",
				Description: "Agrega un gasto",
				Parameters:  map[string]any{"type": "object"},
			},
		},
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if capturedAPIKey != "secret-gemini-key" {
		t.Errorf("expected x-goog-api-key header, got %q", capturedAPIKey)
	}
	if captured.SystemInstruction == nil || captured.SystemInstruction.Parts[0].Text != "Sos un asistente financiero." {
		t.Errorf("unexpected systemInstruction: %+v", captured.SystemInstruction)
	}
	if len(captured.Contents) != 3 {
		t.Fatalf("expected 3 content turns, got %d", len(captured.Contents))
	}
	if captured.Contents[0].Parts[1].InlineData == nil ||
		captured.Contents[0].Parts[1].InlineData.MimeType != "audio/ogg" ||
		captured.Contents[0].Parts[1].InlineData.Data != base64.StdEncoding.EncodeToString(audioPayload) {
		t.Errorf("audio inlineData mismatch: %+v", captured.Contents[0].Parts[1].InlineData)
	}
	if captured.Contents[1].Parts[0].ThoughtSignature != "prev-sig-999" {
		t.Errorf("expected outgoing thoughtSignature 'prev-sig-999', got %q", captured.Contents[1].Parts[0].ThoughtSignature)
	}
	if captured.Contents[2].Parts[0].FunctionResponse == nil || captured.Contents[2].Parts[0].FunctionResponse.Name != "list_areas_and_items" {
		t.Errorf("functionResponse mismatch: %+v", captured.Contents[2].Parts)
	}

	if resp.Text != "" {
		t.Errorf("expected thought:true text to be excluded from resp.Text, got %q", resp.Text)
	}
	if len(resp.ToolCalls) != 1 || resp.ToolCalls[0].Name != "add_expense" {
		t.Fatalf("expected 1 add_expense tool call, got %+v", resp.ToolCalls)
	}
	if resp.ToolCalls[0].Metadata["gemini_thought_signature"] != "sig-abc-123" {
		t.Errorf("expected parsed thoughtSignature 'sig-abc-123', got %+v", resp.ToolCalls[0].Metadata)
	}
	if resp.Usage.TotalTokens != 62 {
		t.Errorf("expected TotalTokens=62, got %d", resp.Usage.TotalTokens)
	}
}

func TestGeminiErrorMapping(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{http.StatusUnauthorized, ai.ErrAuthFailed},
		{http.StatusForbidden, ai.ErrAuthFailed},
		{http.StatusTooManyRequests, ai.ErrRateLimited},
		{http.StatusInternalServerError, ai.ErrProviderUnavailable},
	}

	for _, tc := range cases {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(`{"error":{"message":"boom"}}`))
		}))

		p, err := New(config.AIConfig{APIKey: "key"}, WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
		if err != nil {
			ts.Close()
			t.Fatalf("New: %v", err)
		}

		_, err = p.Generate(context.Background(), ai.GenerateRequest{
			Messages: []ai.Message{ai.UserTextMessage("hola")},
		})
		ts.Close()

		if !errors.Is(err, tc.want) {
			t.Errorf("status %d: expected %v, got %v", tc.status, tc.want, err)
		}
	}
}

func TestGeminiAutoRegisteredInGlobalRegistry(t *testing.T) {
	p, err := ai.NewProvider(config.AIConfig{
		Provider: "gemini",
		APIKey:   "test-key",
	})
	if err != nil {
		t.Fatalf("ai.NewProvider(gemini): %v", err)
	}
	if p.Name() != "gemini" || !p.Capabilities().SupportsAudio || !p.Capabilities().SupportsTools {
		t.Errorf("unexpected provider metadata: name=%s caps=%+v", p.Name(), p.Capabilities())
	}
}
