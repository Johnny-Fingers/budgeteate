package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type PendingActionStatus string

const (
	PendingStatusPending   PendingActionStatus = "pending"
	PendingStatusConfirmed PendingActionStatus = "confirmed"
	PendingStatusCancelled PendingActionStatus = "cancelled"
	PendingStatusExpired   PendingActionStatus = "expired"
)

type PendingAction struct {
	ID          string
	ChatID      int64
	ActionType  string
	PayloadJSON string
	Summary     string
	Status      PendingActionStatus
	ExpiresAt   time.Time
	CreatedAt   string
}

type PendingActionRepository struct {
	db *sql.DB
}

func NewPendingActionRepository(db *sql.DB) *PendingActionRepository {
	return &PendingActionRepository{db: db}
}

func (r *PendingActionRepository) Create(ctx context.Context, act PendingAction) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO pending_actions (id, chat_id, action_type, payload_json, summary, status, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, act.ID, act.ChatID, act.ActionType, act.PayloadJSON, act.Summary, string(PendingStatusPending), act.ExpiresAt.UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("insert pending_action %s: %w", act.ID, err)
	}
	return nil
}

func (r *PendingActionRepository) GetByID(ctx context.Context, id string) (PendingAction, error) {
	var act PendingAction
	var status, expiresRaw string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, chat_id, action_type, payload_json, summary, status, expires_at, created_at
		FROM pending_actions
		WHERE id = ?
	`, id).Scan(&act.ID, &act.ChatID, &act.ActionType, &act.PayloadJSON, &act.Summary, &status, &expiresRaw, &act.CreatedAt)
	if err != nil {
		return PendingAction{}, mapNotFound(err, fmt.Sprintf("pending action %s not found", id))
	}
	act.Status = PendingActionStatus(status)
	if parsed, parseErr := time.Parse(time.RFC3339, expiresRaw); parseErr == nil {
		act.ExpiresAt = parsed
	}
	return act, nil
}

// TransitionPending atomically moves a pending action from 'pending' to targetStatus.
// Returns true if the transition succeeded, or false if the action was already processed.
func (r *PendingActionRepository) TransitionPending(ctx context.Context, id string, chatID int64, targetStatus PendingActionStatus) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE pending_actions
		SET status = ?
		WHERE id = ? AND chat_id = ? AND status = 'pending'
	`, string(targetStatus), id, chatID)
	if err != nil {
		return false, fmt.Errorf("transition pending_action %s to %s: %w", id, targetStatus, err)
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (r *PendingActionRepository) CancelAllForChat(ctx context.Context, chatID int64) (int, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE pending_actions
		SET status = 'cancelled'
		WHERE chat_id = ? AND status = 'pending'
	`, chatID)
	if err != nil {
		return 0, fmt.Errorf("cancel pending_actions for chat %d: %w", chatID, err)
	}
	affected, _ := res.RowsAffected()
	return int(affected), nil
}
