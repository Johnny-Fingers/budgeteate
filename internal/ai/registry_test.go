package ai

import (
	"strings"
	"testing"

	"github.com/Johnny-Fingers/budgeteate/internal/config"
)

func TestRegistryRegisterAndLookup(t *testing.T) {
	reg := NewRegistry()
	reg.Register("alpha", func(_ config.AIConfig) (Provider, error) {
		return NewMockProvider(Capabilities{SupportsTools: true}), nil
	})
	reg.Register("beta", func(_ config.AIConfig) (Provider, error) {
		return NewMockProvider(Capabilities{SupportsTools: true, SupportsAudio: true}), nil
	})

	p, err := reg.New(config.AIConfig{Provider: "BETA"})
	if err != nil {
		t.Fatalf("expected beta provider, got err: %v", err)
	}
	if !p.Capabilities().SupportsAudio {
		t.Errorf("expected SupportsAudio=true for beta")
	}

	_, err = reg.New(config.AIConfig{Provider: "unknown"})
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
	if !strings.Contains(err.Error(), "alpha") || !strings.Contains(err.Error(), "beta") {
		t.Errorf("expected error to list registered providers, got: %v", err)
	}
}
