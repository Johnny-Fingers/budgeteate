package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all validated runtime configuration for Budgeteate.
type Config struct {
	Server   ServerConfig
	Finance  FinanceConfig
	Auth     AuthConfig
	Telegram TelegramConfig
	AI       AIConfig
}

type ServerConfig struct {
	Host     string
	Port     int
	DBPath   string
	LogLevel slog.Level
}

type FinanceConfig struct {
	BaseCurrency string
	Timezone     string
	Location     *time.Location
}

type AuthConfig struct {
	WebPIN        string
	SessionSecret string
}

type TelegramConfig struct {
	Enabled       bool
	BotToken      string
	AllowedUserID int64
}

type AIConfig struct {
	Provider string
	Model    string
	APIKey   string
	BaseURL  string
	Timeout  time.Duration
}

// Address returns host:port for net/http listening.
func (s ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

// LogValue ensures secrets are never exposed if Config is logged via slog.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("addr", c.Server.Address()),
		slog.String("db_path", c.Server.DBPath),
		slog.String("log_level", c.Server.LogLevel.String()),
		slog.String("base_currency", c.Finance.BaseCurrency),
		slog.String("timezone", c.Finance.Timezone),
		slog.Bool("web_pin_set", c.Auth.WebPIN != ""),
		slog.Bool("session_secret_set", c.Auth.SessionSecret != ""),
		slog.Bool("telegram_enabled", c.Telegram.Enabled),
		slog.Bool("telegram_token_set", c.Telegram.BotToken != ""),
		slog.Int64("telegram_allowed_user_id", c.Telegram.AllowedUserID),
		slog.String("ai_provider", c.AI.Provider),
		slog.String("ai_model", c.AI.Model),
		slog.Bool("ai_api_key_set", c.AI.APIKey != ""),
		slog.String("ai_base_url", c.AI.BaseURL),
		slog.Duration("ai_timeout", c.AI.Timeout),
	)
}

// Load reads configuration from an optional .env file and process environment variables.
// Process environment variables always take precedence over .env values.
func Load(envFilePath string) (Config, error) {
	fileVals := map[string]string{}
	if envFilePath != "" {
		var err error
		fileVals, err = LoadDotEnv(envFilePath)
		if err != nil {
			return Config{}, err
		}
	}

	lookup := func(key string) (string, bool) {
		if v, ok := os.LookupEnv(key); ok {
			return v, true
		}
		v, ok := fileVals[key]
		return v, ok
	}

	return LoadFromLookup(lookup)
}

// LoadFromLookup builds and validates Config using an injected lookup function.
func LoadFromLookup(lookup func(string) (string, bool)) (Config, error) {
	getStr := func(key, fallback string) string {
		if v, ok := lookup(key); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		return fallback
	}

	var errs []error

	portStr := getStr("PORT", "8080")
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		errs = append(errs, fmt.Errorf("PORT must be an integer between 1 and 65535 (got %q)", portStr))
	}

	logLevel, err := parseLogLevel(getStr("LOG_LEVEL", "info"))
	if err != nil {
		errs = append(errs, err)
	}

	baseCurrency := strings.ToUpper(getStr("BASE_CURRENCY", "ARS"))
	if len(baseCurrency) != 3 {
		errs = append(errs, fmt.Errorf("BASE_CURRENCY must be a 3-letter ISO code (got %q)", baseCurrency))
	}

	tzName := getStr("TIMEZONE", "America/Argentina/Buenos_Aires")
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		errs = append(errs, fmt.Errorf("TIMEZONE %q is invalid: %w", tzName, err))
	}

	webPIN := getStr("WEB_PIN", "")
	if webPIN == "" {
		errs = append(errs, errors.New("WEB_PIN is required"))
	}

	sessionSecret := getStr("SESSION_SECRET", "")
	if sessionSecret == "" {
		sessionSecret, err = generateRandomHex(32)
		if err != nil {
			errs = append(errs, fmt.Errorf("generate SESSION_SECRET: %w", err))
		}
	}

	telegramEnabled, err := parseBool(getStr("TELEGRAM_ENABLED", "false"))
	if err != nil {
		errs = append(errs, fmt.Errorf("TELEGRAM_ENABLED: %w", err))
	}

	telegramToken := getStr("TELEGRAM_BOT_TOKEN", "")
	var allowedUserID int64
	if rawUID := getStr("TELEGRAM_ALLOWED_USER_ID", ""); rawUID != "" {
		parsedUID, parseErr := strconv.ParseInt(rawUID, 10, 64)
		if parseErr != nil || parsedUID <= 0 {
			errs = append(errs, fmt.Errorf("TELEGRAM_ALLOWED_USER_ID must be a positive integer (got %q)", rawUID))
		} else {
			allowedUserID = parsedUID
		}
	}

	if telegramEnabled {
		if telegramToken == "" {
			errs = append(errs, errors.New("TELEGRAM_BOT_TOKEN is required when TELEGRAM_ENABLED=true"))
		}
		if allowedUserID <= 0 {
			errs = append(errs, errors.New("TELEGRAM_ALLOWED_USER_ID is required when TELEGRAM_ENABLED=true"))
		}
	}

	aiProvider := strings.ToLower(getStr("AI_PROVIDER", "gemini"))
	defaultModel := ""
	if aiProvider == "gemini" {
		defaultModel = "gemini-2.5-flash"
	}
	aiModel := getStr("AI_MODEL", defaultModel)
	aiAPIKey := getStr("AI_API_KEY", "")
	aiBaseURL := getStr("AI_BASE_URL", "")

	aiTimeoutStr := getStr("AI_TIMEOUT_SECONDS", "30")
	aiTimeoutSec, err := strconv.Atoi(aiTimeoutStr)
	if err != nil || aiTimeoutSec <= 0 {
		errs = append(errs, fmt.Errorf("AI_TIMEOUT_SECONDS must be a positive integer (got %q)", aiTimeoutStr))
	}

	if telegramEnabled {
		if aiProvider == "" {
			errs = append(errs, errors.New("AI_PROVIDER is required when TELEGRAM_ENABLED=true"))
		}
		if aiModel == "" {
			errs = append(errs, errors.New("AI_MODEL is required when TELEGRAM_ENABLED=true"))
		}
		if aiProvider == "gemini" && aiAPIKey == "" {
			errs = append(errs, errors.New("AI_API_KEY is required when TELEGRAM_ENABLED=true and AI_PROVIDER=gemini"))
		}
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}

	return Config{
		Server: ServerConfig{
			Host:     getStr("HOST", "0.0.0.0"),
			Port:     port,
			DBPath:   getStr("DB_PATH", "./data/budgeteate.db"),
			LogLevel: logLevel,
		},
		Finance: FinanceConfig{
			BaseCurrency: baseCurrency,
			Timezone:     tzName,
			Location:     loc,
		},
		Auth: AuthConfig{
			WebPIN:        webPIN,
			SessionSecret: sessionSecret,
		},
		Telegram: TelegramConfig{
			Enabled:       telegramEnabled,
			BotToken:      telegramToken,
			AllowedUserID: allowedUserID,
		},
		AI: AIConfig{
			Provider: aiProvider,
			Model:    aiModel,
			APIKey:   aiAPIKey,
			BaseURL:  aiBaseURL,
			Timeout:  time.Duration(aiTimeoutSec) * time.Second,
		},
	}, nil
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error (got %q)", raw)
	}
}

func parseBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean value %q", raw)
	}
}

func generateRandomHex(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
