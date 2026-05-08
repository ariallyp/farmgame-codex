package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	StatusPending = 0
	StatusDone    = 1
	StatusFailed  = 2
)

type Event struct {
	EventID       int64           `db:"event_id"`
	AggregateType string          `db:"aggregate_type"`
	AggregateID   string          `db:"aggregate_id"`
	EventType     string          `db:"event_type"`
	Payload       json.RawMessage `db:"payload"`
	Status        int             `db:"status"`
	AvailableAt   time.Time       `db:"available_at"`
}

func InsertTx(ctx context.Context, tx *sqlx.Tx, aggregateType string, aggregateID string, eventType string, payload any, now time.Time) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO outbox_event
(aggregate_type, aggregate_id, event_type, payload, status, available_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		aggregateType,
		aggregateID,
		eventType,
		string(data),
		StatusPending,
		now,
		now,
		now,
	)
	return err
}

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ClaimPending(ctx context.Context, workerID string, limit int, lockUntil time.Time) ([]Event, error) {
	var events []Event
	err := r.db.SelectContext(ctx, &events, `SELECT event_id, aggregate_type, aggregate_id, event_type, payload, status, available_at
FROM outbox_event
WHERE status = 0 AND available_at <= NOW() AND (locked_until IS NULL OR locked_until < NOW())
ORDER BY event_id
LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}

	claimed := make([]Event, 0, len(events))
	for _, event := range events {
		result, err := r.db.ExecContext(ctx, `UPDATE outbox_event
SET locked_by = ?, locked_until = ?, updated_at = NOW()
WHERE event_id = ? AND status = 0 AND (locked_until IS NULL OR locked_until < NOW())`,
			workerID,
			lockUntil,
			event.EventID,
		)
		if err != nil {
			return nil, err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return nil, err
		}
		if rows == 1 {
			claimed = append(claimed, event)
		}
	}
	return claimed, nil
}

func (r *Repository) MarkDone(ctx context.Context, eventID int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE outbox_event
SET status = 1, locked_by = NULL, locked_until = NULL, updated_at = NOW()
WHERE event_id = ?`, eventID)
	return err
}
