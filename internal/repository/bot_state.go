package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
)

const KeyTelegramLastUpdateID = "telegram_last_update_id"

type BotStateRepository struct {
	db *sql.DB
}

func NewBotStateRepository(db *sql.DB) *BotStateRepository {
	return &BotStateRepository{db: db}
}

func (r *BotStateRepository) Get(ctx context.Context, key string) (string, bool, error) {
	var val string
	err := r.db.QueryRowContext(ctx, `SELECT value FROM bot_state WHERE key = ?`, key).Scan(&val)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("get bot_state %q: %w", key, err)
	}
	return val, true, nil
}

func (r *BotStateRepository) Set(ctx context.Context, key, value string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO bot_state (key, value)
		VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
	`, key, value)
	if err != nil {
		return fmt.Errorf("set bot_state %q: %w", key, err)
	}
	return nil
}

func (r *BotStateRepository) GetLastUpdateID(ctx context.Context) (int64, error) {
	raw, ok, err := r.Get(ctx, KeyTelegramLastUpdateID)
	if err != nil || !ok {
		return 0, err
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse telegram_last_update_id %q: %w", raw, err)
	}
	return id, nil
}

func (r *BotStateRepository) SetLastUpdateID(ctx context.Context, updateID int64) error {
	return r.Set(ctx, KeyTelegramLastUpdateID, strconv.FormatInt(updateID, 10))
}
