package ai

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/Johnny-Fingers/budgeteate/internal/config"
)

// ProviderFactory builds a concrete Provider from AIConfig.
type ProviderFactory func(cfg config.AIConfig) (Provider, error)

// Registry manages available AI provider adapters keyed by normalized provider name.
type Registry struct {
	mu        sync.RWMutex
	factories map[string]ProviderFactory
}

func NewRegistry() *Registry {
	return &Registry{
		factories: make(map[string]ProviderFactory),
	}
}

func (r *Registry) Register(name string, factory ProviderFactory) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" || factory == nil {
		panic("ai.Registry.Register: provider name and factory must be non-empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[key] = factory
}

func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.factories))
	for k := range r.factories {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func (r *Registry) New(cfg config.AIConfig) (Provider, error) {
	key := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if key == "" {
		return nil, fmt.Errorf("AI_PROVIDER is empty (registered providers: %s)", strings.Join(r.Names(), ", "))
	}

	r.mu.RLock()
	factory, ok := r.factories[key]
	r.mu.RUnlock()
	if !ok {
		registered := r.Names()
		if len(registered) == 0 {
			return nil, fmt.Errorf("unknown AI_PROVIDER %q (no providers registered)", cfg.Provider)
		}
		return nil, fmt.Errorf("unknown AI_PROVIDER %q (registered providers: %s)", cfg.Provider, strings.Join(registered, ", "))
	}

	return factory(cfg)
}

var defaultRegistry = NewRegistry()

// RegisterProvider registers a provider adapter in the global default registry.
func RegisterProvider(name string, factory ProviderFactory) {
	defaultRegistry.Register(name, factory)
}

// NewProvider instantiates the configured provider from the global default registry.
func NewProvider(cfg config.AIConfig) (Provider, error) {
	return defaultRegistry.New(cfg)
}

// RegisteredProviders lists all provider names registered in the global default registry.
func RegisteredProviders() []string {
	return defaultRegistry.Names()
}
