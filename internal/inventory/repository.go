package inventory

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

func (r *Repository) List(ctx context.Context, playerID int64) ([]domain.PlayerItem, error) {
	var items []domain.PlayerItem
	err := r.db.SelectContext(ctx, &items, `SELECT player_id, item_id, quantity, version, updated_at
FROM player_item WHERE player_id = ? ORDER BY item_id`, playerID)
	return items, err
}

func UpsertItemTx(ctx context.Context, tx *sqlx.Tx, playerID int64, itemID string, quantity int64, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO player_item
(player_id, item_id, quantity, version, updated_at)
VALUES (?, ?, ?, 0, ?)
ON DUPLICATE KEY UPDATE updated_at = updated_at`,
		playerID,
		itemID,
		quantity,
		now,
	)
	return err
}

func ConsumeItemTx(ctx context.Context, tx *sqlx.Tx, playerID int64, itemID string, quantity int64, action string, requestID string, bizRefType string, bizRefID string, now time.Time) (int64, error) {
	var item domain.PlayerItem
	if err := tx.GetContext(ctx, &item, `SELECT player_id, item_id, quantity, version, updated_at
FROM player_item WHERE player_id = ? AND item_id = ? FOR UPDATE`, playerID, itemID); err != nil {
		return 0, err
	}
	if item.Quantity < quantity {
		return 0, ErrInsufficientItem
	}
	newQuantity := item.Quantity - quantity
	if _, err := tx.ExecContext(ctx, `UPDATE player_item
SET quantity = ?, version = version + 1, updated_at = ?
WHERE player_id = ? AND item_id = ?`,
		newQuantity,
		now,
		playerID,
		itemID,
	); err != nil {
		return 0, err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO item_ledger
(player_id, item_id, action, request_id, delta_quantity, balance_after, biz_ref_type, biz_ref_id, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		playerID,
		itemID,
		action,
		requestID,
		-quantity,
		newQuantity,
		bizRefType,
		bizRefID,
		now,
	)
	return newQuantity, err
}
