package wallet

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

func (r *Repository) Get(ctx context.Context, playerID int64) (*domain.PlayerWallet, error) {
	var wallet domain.PlayerWallet
	err := r.db.GetContext(ctx, &wallet, `SELECT player_id, gold, version, updated_at
FROM player_wallet WHERE player_id = ?`, playerID)
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func InsertTx(ctx context.Context, tx *sqlx.Tx, playerID int64, initialGold int64, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO player_wallet
(player_id, gold, version, updated_at)
VALUES (?, ?, 0, ?)`,
		playerID,
		initialGold,
		now,
	)
	return err
}

func AddGoldTx(ctx context.Context, tx *sqlx.Tx, playerID int64, amount int64, action string, requestID string, bizRefType string, bizRefID string, now time.Time) (int64, error) {
	var wallet domain.PlayerWallet
	if err := tx.GetContext(ctx, &wallet, `SELECT player_id, gold, version, updated_at
FROM player_wallet WHERE player_id = ? FOR UPDATE`, playerID); err != nil {
		return 0, err
	}
	newGold := wallet.Gold + amount
	if _, err := tx.ExecContext(ctx, `UPDATE player_wallet
SET gold = ?, version = version + 1, updated_at = ?
WHERE player_id = ?`,
		newGold,
		now,
		playerID,
	); err != nil {
		return 0, err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO wallet_ledger
(player_id, action, request_id, biz_ref_type, biz_ref_id, delta_gold, balance_after, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		playerID,
		action,
		requestID,
		bizRefType,
		bizRefID,
		amount,
		newGold,
		now,
	)
	return newGold, err
}
