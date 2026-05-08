package progression

import (
	"context"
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

func (r *Repository) Get(ctx context.Context, playerID int64) (*domain.PlayerProgression, error) {
	var progression domain.PlayerProgression
	err := r.db.GetContext(ctx, &progression, `SELECT player_id, level, exp, unlocked_plot_count, daily_steal_limit, friend_limit, created_at, updated_at
FROM player_progression WHERE player_id = ?`, playerID)
	if err != nil {
		return nil, err
	}
	return &progression, nil
}

func InsertTx(ctx context.Context, tx *sqlx.Tx, playerID int64, initialPlots int, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO player_progression
(player_id, level, exp, unlocked_plot_count, daily_steal_limit, friend_limit, created_at, updated_at)
VALUES (?, 1, 0, ?, 20, 50, ?, ?)`,
		playerID,
		initialPlots,
		now,
		now,
	)
	return err
}

func AddExpTx(ctx context.Context, tx *sqlx.Tx, playerID int64, expGain int64, level int, unlockedPlots int, dailyStealLimit int, friendLimit int, now time.Time) (*domain.PlayerProgression, error) {
	var current domain.PlayerProgression
	if err := tx.GetContext(ctx, &current, `SELECT player_id, level, exp, unlocked_plot_count, daily_steal_limit, friend_limit, created_at, updated_at
FROM player_progression WHERE player_id = ? FOR UPDATE`, playerID); err != nil {
		return nil, err
	}
	current.Exp += expGain
	current.Level = level
	current.UnlockedPlotCount = unlockedPlots
	current.DailyStealLimit = dailyStealLimit
	current.FriendLimit = friendLimit
	current.UpdatedAt = now
	_, err := tx.ExecContext(ctx, `UPDATE player_progression
SET exp = ?, level = ?, unlocked_plot_count = ?, daily_steal_limit = ?, friend_limit = ?, updated_at = ?
WHERE player_id = ?`,
		current.Exp,
		current.Level,
		current.UnlockedPlotCount,
		current.DailyStealLimit,
		current.FriendLimit,
		now,
		playerID,
	)
	if err != nil {
		return nil, err
	}
	return &current, nil
}

func GetForUpdateTx(ctx context.Context, tx *sqlx.Tx, playerID int64) (*domain.PlayerProgression, error) {
	var progression domain.PlayerProgression
	err := tx.GetContext(ctx, &progression, `SELECT player_id, level, exp, unlocked_plot_count, daily_steal_limit, friend_limit, created_at, updated_at
FROM player_progression WHERE player_id = ? FOR UPDATE`, playerID)
	if err != nil {
		return nil, err
	}
	return &progression, nil
}
