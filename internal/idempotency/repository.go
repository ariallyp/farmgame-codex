package idempotency

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	StatusPending = 0
	StatusSuccess = 1
	StatusFailed  = 2
)

type Record struct {
	PlayerID     int64           `db:"player_id"`
	Action       string          `db:"action"`
	RequestID    string          `db:"request_id"`
	Status       int             `db:"status"`
	ResponseBody json.RawMessage `db:"response_body"`
}

func GetTx(ctx context.Context, tx *sqlx.Tx, playerID int64, action string, requestID string) (*Record, error) {
	var record Record
	err := tx.GetContext(ctx, &record, `SELECT player_id, action, request_id, status, response_body
FROM idempotency_request WHERE player_id = ? AND action = ? AND request_id = ? FOR UPDATE`,
		playerID,
		action,
		requestID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func InsertPendingTx(ctx context.Context, tx *sqlx.Tx, playerID int64, action string, requestID string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO idempotency_request
(player_id, action, request_id, status, response_body, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, ?)`,
		playerID,
		action,
		requestID,
		StatusPending,
		now,
		now,
	)
	return err
}

func MarkSuccessTx(ctx context.Context, tx *sqlx.Tx, playerID int64, action string, requestID string, response any, now time.Time) error {
	data, err := json.Marshal(response)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE idempotency_request
SET status = ?, response_body = ?, updated_at = ?
WHERE player_id = ? AND action = ? AND request_id = ?`,
		StatusSuccess,
		string(data),
		now,
		playerID,
		action,
		requestID,
	)
	return err
}
