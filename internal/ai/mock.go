package ai

import (
	"context"
	"fmt"
	"sync"
)

// MockStep represents a single scripted response or error from MockProvider.
type MockStep struct {
	Response GenerateResponse
	Err      error
}

// MockProvider is a deterministic, zero-network Provider implementation for testing.
type MockProvider struct {
	mu           sync.Mutex
	ProviderName string
	Caps         Capabilities
	Steps        []MockStep
	Requests     []GenerateRequest
	callIndex    int
}

func NewMockProvider(caps Capabilities, steps ...MockStep) *MockProvider {
	return &MockProvider{
		ProviderName: "mock",
		Caps:         caps,
		Steps:        steps,
	}
}

func (m *MockProvider) Name() string {
	if m.ProviderName != "" {
		return m.ProviderName
	}
	return "mock"
}

func (m *MockProvider) Capabilities() Capabilities {
	return m.Caps
}

func (m *MockProvider) Generate(_ context.Context, req GenerateRequest) (GenerateResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.Requests = append(m.Requests, req)
	if m.callIndex >= len(m.Steps) {
		return GenerateResponse{}, fmt.Errorf("mock provider ran out of scripted steps (call #%d)", m.callIndex+1)
	}
	step := m.Steps[m.callIndex]
	m.callIndex++
	return step.Response, step.Err
}

func (m *MockProvider) CallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.callIndex
}

// MockTranscriber is a test double for AudioTranscriber.
type MockTranscriber struct {
	Text string
	Err  error
	Calls int
}

func (t *MockTranscriber) Transcribe(_ context.Context, _ []byte, _ string) (string, error) {
	t.Calls++
	return t.Text, t.Err
}
