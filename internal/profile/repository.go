package profile

import (
	"context"
	"strconv"
	"time"

	"farmgame/internal/domain"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Get(ctx context.Context, playerID int64) (*domain.PlayerProfile, error) {
	var profile domain.PlayerProfile
	err := r.db.GetContext(ctx, &profile, `SELECT player_id, open_id, nickname, avatar_url, status, created_at, updated_at
FROM player_profile WHERE player_id = ?`, playerID)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func InsertTx(ctx context.Context, tx *sqlx.Tx, playerID int64, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO player_profile
(player_id, open_id, nickname, avatar_url, status, created_at, updated_at)
VALUES (?, ?, ?, ?, 1, ?, ?)`,
		playerID,
		"mock_"+formatPlayerID(playerID),
		"农夫"+formatPlayerID(playerID),
		"",
		now,
		now,
	)
	return err
}

func formatPlayerID(playerID int64) string {
	return strconv.FormatInt(playerID, 10)
}
