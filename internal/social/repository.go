package social

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	StatusPending = 0
	StatusActive  = 1
	StatusDeleted = 2
)

type FriendEdge struct {
	PlayerLowID  int64      `db:"player_low_id" json:"playerLowId"`
	PlayerHighID int64      `db:"player_high_id" json:"playerHighId"`
	Status       int        `db:"status" json:"status"`
	RequestedBy  int64      `db:"requested_by" json:"requestedBy"`
	CreatedAt    time.Time  `db:"created_at" json:"createdAt"`
	AcceptedAt   *time.Time `db:"accepted_at" json:"acceptedAt,omitempty"`
}

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func RequestTx(ctx context.Context, tx *sqlx.Tx, playerID int64, targetPlayerID int64, now time.Time) error {
	low, high := normalizePair(playerID, targetPlayerID)
	_, err := tx.ExecContext(ctx, `INSERT INTO friend_edge
(player_low_id, player_high_id, status, requested_by, created_at, accepted_at)
VALUES (?, ?, ?, ?, ?, NULL)
ON DUPLICATE KEY UPDATE
  status = IF(status = 1, status, VALUES(status)),
  requested_by = IF(status = 1, requested_by, VALUES(requested_by)),
  created_at = IF(status = 1, created_at, VALUES(created_at)),
  accepted_at = IF(status = 1, accepted_at, NULL)`,
		low,
		high,
		StatusPending,
		playerID,
		now,
	)
	return err
}

func AcceptTx(ctx context.Context, tx *sqlx.Tx, playerID int64, requesterID int64, now time.Time) error {
	edge, err := getEdgeForUpdateTx(ctx, tx, playerID, requesterID)
	if err != nil {
		return err
	}
	if edge.Status != StatusPending || edge.RequestedBy != requesterID {
		return ErrRequestNotFound
	}
	low, high := normalizePair(playerID, requesterID)
	_, err = tx.ExecContext(ctx, `UPDATE friend_edge
SET status = ?, accepted_at = ?
WHERE player_low_id = ? AND player_high_id = ?`,
		StatusActive,
		now,
		low,
		high,
	)
	return err
}

func RejectTx(ctx context.Context, tx *sqlx.Tx, playerID int64, requesterID int64) error {
	edge, err := getEdgeForUpdateTx(ctx, tx, playerID, requesterID)
	if err != nil {
		return err
	}
	if edge.Status != StatusPending || edge.RequestedBy != requesterID {
		return ErrRequestNotFound
	}
	low, high := normalizePair(playerID, requesterID)
	_, err = tx.ExecContext(ctx, `UPDATE friend_edge
SET status = ?, accepted_at = NULL
WHERE player_low_id = ? AND player_high_id = ?`,
		StatusDeleted,
		low,
		high,
	)
	return err
}

func DeleteTx(ctx context.Context, tx *sqlx.Tx, playerID int64, friendPlayerID int64) error {
	low, high := normalizePair(playerID, friendPlayerID)
	_, err := tx.ExecContext(ctx, `UPDATE friend_edge
SET status = ?, accepted_at = NULL
WHERE player_low_id = ? AND player_high_id = ?`,
		StatusDeleted,
		low,
		high,
	)
	return err
}

func (r *Repository) ListFriends(ctx context.Context, playerID int64) ([]int64, error) {
	var edges []FriendEdge
	err := r.db.SelectContext(ctx, &edges, `SELECT player_low_id, player_high_id, status, requested_by, created_at, accepted_at
FROM friend_edge
WHERE status = ? AND (player_low_id = ? OR player_high_id = ?)
ORDER BY accepted_at DESC`,
		StatusActive,
		playerID,
		playerID,
	)
	if err != nil {
		return nil, err
	}
	friends := make([]int64, 0, len(edges))
	for _, edge := range edges {
		if edge.PlayerLowID == playerID {
			friends = append(friends, edge.PlayerHighID)
		} else {
			friends = append(friends, edge.PlayerLowID)
		}
	}
	return friends, nil
}

func (r *Repository) ListPendingRequests(ctx context.Context, playerID int64) ([]FriendEdge, error) {
	var edges []FriendEdge
	err := r.db.SelectContext(ctx, &edges, `SELECT player_low_id, player_high_id, status, requested_by, created_at, accepted_at
FROM friend_edge
WHERE status = ? AND requested_by <> ? AND (player_low_id = ? OR player_high_id = ?)
ORDER BY created_at DESC`,
		StatusPending,
		playerID,
		playerID,
		playerID,
	)
	return edges, err
}

func (r *Repository) AreFriends(ctx context.Context, playerID int64, targetPlayerID int64) (bool, error) {
	low, high := normalizePair(playerID, targetPlayerID)
	var status int
	err := r.db.GetContext(ctx, &status, `SELECT status FROM friend_edge
WHERE player_low_id = ? AND player_high_id = ?`, low, high)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == StatusActive, nil
}

func AreFriendsTx(ctx context.Context, tx *sqlx.Tx, playerID int64, targetPlayerID int64) (bool, error) {
	low, high := normalizePair(playerID, targetPlayerID)
	var status int
	err := tx.GetContext(ctx, &status, `SELECT status FROM friend_edge
WHERE player_low_id = ? AND player_high_id = ?`, low, high)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == StatusActive, nil
}

func getEdgeForUpdateTx(ctx context.Context, tx *sqlx.Tx, a int64, b int64) (*FriendEdge, error) {
	low, high := normalizePair(a, b)
	var edge FriendEdge
	err := tx.GetContext(ctx, &edge, `SELECT player_low_id, player_high_id, status, requested_by, created_at, accepted_at
FROM friend_edge
WHERE player_low_id = ? AND player_high_id = ? FOR UPDATE`, low, high)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRequestNotFound
	}
	if err != nil {
		return nil, err
	}
	return &edge, nil
}

func normalizePair(a int64, b int64) (int64, int64) {
	if a < b {
		return a, b
	}
	return b, a
}
