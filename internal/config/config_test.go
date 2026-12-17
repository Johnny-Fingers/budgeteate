package config

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mapLookup(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestLoadFromLookupDefaults(t *testing.T) {
	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"WEB_PIN": "4321",
	}))
	if err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}

	if cfg.Server.Host != "0.0.0.0" || cfg.Server.Port != 8080 {
		t.Errorf("unexpected server address: %s", cfg.Server.Address())
	}
	if cfg.Server.DBPath != "./data/budgeteate.db" {
		t.Errorf("unexpected default db path: %q", cfg.Server.DBPath)
	}
	if cfg.Finance.BaseCurrency != "ARS" {
		t.Errorf("unexpected default currency: %q", cfg.Finance.BaseCurrency)
	}
	if cfg.Finance.Location == nil || cfg.Finance.Timezone != "America/Argentina/Buenos_Aires" {
		t.Errorf("unexpected timezone: %q", cfg.Finance.Timezone)
	}
	if cfg.Auth.WebPIN != "4321" {
		t.Errorf("unexpected WEB_PIN: %q", cfg.Auth.WebPIN)
	}
	if len(cfg.Auth.SessionSecret) != 64 {
		t.Errorf("expected auto-generated 64-char hex session secret, got len %d", len(cfg.Auth.SessionSecret))
	}
	if cfg.Telegram.Enabled {
		t.Errorf("expected telegram disabled by default")
	}
	if cfg.AI.Provider != "gemini" || cfg.AI.Model != "gemini-2.5-flash" || cfg.AI.Timeout != 30*time.Second {
		t.Errorf("unexpected AI defaults: %+v", cfg.AI)
	}
}

func TestLoadFromLookupValidationErrors(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantSub string
	}{
		{
			name:    "missing WEB_PIN",
			env:     map[string]string{},
			wantSub: "WEB_PIN is required",
		},
		{
			name:    "invalid PORT",
			env:     map[string]string{"WEB_PIN": "1234", "PORT": "70000"},
			wantSub: "PORT must be an integer",
		},
		{
			name:    "invalid BASE_CURRENCY",
			env:     map[string]string{"WEB_PIN": "1234", "BASE_CURRENCY": "PESOS"},
			wantSub: "BASE_CURRENCY",
		},
		{
			name:    "invalid TIMEZONE",
			env:     map[string]string{"WEB_PIN": "1234", "TIMEZONE": "Mars/Olympus"},
			wantSub: "TIMEZONE",
		},
		{
			name: "telegram enabled without token/user/ai key",
			env: map[string]string{
				"WEB_PIN":          "1234",
				"TELEGRAM_ENABLED": "true",
			},
			wantSub: "TELEGRAM_BOT_TOKEN is required",
		},
		{
			name: "telegram enabled with invalid user id",
			env: map[string]string{
				"WEB_PIN":                  "1234",
				"TELEGRAM_ENABLED":         "true",
				"TELEGRAM_BOT_TOKEN":       "tok",
				"TELEGRAM_ALLOWED_USER_ID": "abc",
				"AI_API_KEY":               "key",
			},
			wantSub: "TELEGRAM_ALLOWED_USER_ID",
		},
		{
			name: "invalid AI timeout",
			env: map[string]string{
				"WEB_PIN":            "1234",
				"AI_TIMEOUT_SECONDS": "0",
			},
			wantSub: "AI_TIMEOUT_SECONDS",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadFromLookup(mapLookup(tc.env))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantSub)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("expected error containing %q, got %q", tc.wantSub, err.Error())
			}
		})
	}
}

func TestLoadDotEnvAndEnvPrecedence(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := `
# Comment line
WEB_PIN="from-file-pin"
PORT=9090 # inline comment
export BASE_CURRENCY='usd'
TELEGRAM_ENABLED=true
TELEGRAM_BOT_TOKEN=secret-tg-token
TELEGRAM_ALLOWED_USER_ID=123456789
AI_PROVIDER=gemini
AI_API_KEY=secret-ai-key
`
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	t.Setenv("PORT", "9999")

	cfg, err := Load(envPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.Server.Port != 9999 {
		t.Errorf("expected process env PORT=9999 to override .env, got %d", cfg.Server.Port)
	}
	if cfg.Auth.WebPIN != "from-file-pin" {
		t.Errorf("expected WEB_PIN from .env, got %q", cfg.Auth.WebPIN)
	}
	if cfg.Finance.BaseCurrency != "USD" {
		t.Errorf("expected normalized BASE_CURRENCY=USD, got %q", cfg.Finance.BaseCurrency)
	}
	if !cfg.Telegram.Enabled || cfg.Telegram.AllowedUserID != 123456789 {
		t.Errorf("unexpected telegram config: %+v", cfg.Telegram)
	}
}

func TestConfigLogValueRedactsSecrets(t *testing.T) {
	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"WEB_PIN":                  "super-secret-pin",
		"SESSION_SECRET":           "super-secret-session",
		"TELEGRAM_ENABLED":         "true",
		"TELEGRAM_BOT_TOKEN":       "super-secret-tg-token",
		"TELEGRAM_ALLOWED_USER_ID": "42",
		"AI_API_KEY":               "super-secret-ai-key",
	}))
	if err != nil {
		t.Fatalf("LoadFromLookup: %v", err)
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	logger.Info("startup", "config", cfg)

	out := buf.String()
	for _, secret := range []string{
		"super-secret-pin",
		"super-secret-session",
		"super-secret-tg-token",
		"super-secret-ai-key",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("log output leaked secret %q: %s", secret, out)
		}
	}
}
