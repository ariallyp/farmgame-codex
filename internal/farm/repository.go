package farm

import (
	"context"
	"database/sql"
	"errors"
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

func (r *Repository) ListPlots(ctx context.Context, playerID int64) ([]domain.FarmPlot, error) {
	var plots []domain.FarmPlot
	err := r.db.SelectContext(ctx, &plots, `SELECT player_id, plot_index, plot_instance_id, crop_id, crop_config_version,
plot_state, planted_at, mature_at, wither_at, base_yield, remaining_yield, harvest_gold_per_yield,
harvest_exp, max_steal_count, max_steal_ratio_bp, steal_ratio_per_time_bp, fertilizer_count,
harvest_request_id, version, updated_at
FROM farm_plot WHERE player_id = ? ORDER BY plot_index`, playerID)
	return plots, err
}

func (r *Repository) ListPlotsView(ctx context.Context, playerID int64, now time.Time) ([]domain.FarmPlot, error) {
	plots, err := r.ListPlots(ctx, playerID)
	if err != nil {
		return nil, err
	}
	for i := range plots {
		plots[i] = PlotView(plots[i], now)
	}
	return plots, nil
}

func InsertInitialPlotsTx(ctx context.Context, tx *sqlx.Tx, playerID int64, count int, now time.Time) error {
	for i := 0; i < count; i++ {
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO farm_plot
(player_id, plot_index, plot_state, fertilizer_count, version, updated_at)
VALUES (?, ?, 0, 0, 0, ?)`,
			playerID,
			i,
			now,
		); err != nil {
			return err
		}
	}
	return nil
}

func GetPlotForUpdateTx(ctx context.Context, tx *sqlx.Tx, playerID int64, plotIndex int) (*domain.FarmPlot, error) {
	var plot domain.FarmPlot
	err := tx.GetContext(ctx, &plot, `SELECT player_id, plot_index, plot_instance_id, crop_id, crop_config_version,
plot_state, planted_at, mature_at, wither_at, base_yield, remaining_yield, harvest_gold_per_yield,
harvest_exp, max_steal_count, max_steal_ratio_bp, steal_ratio_per_time_bp, fertilizer_count,
harvest_request_id, version, updated_at
FROM farm_plot WHERE player_id = ? AND plot_index = ? FOR UPDATE`, playerID, plotIndex)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPlotNotFound
	}
	if err != nil {
		return nil, err
	}
	return &plot, nil
}

type PlantSnapshot struct {
	PlotInstanceID      string
	CropID              string
	CropConfigVersion   int
	PlantedAt           time.Time
	MatureAt            time.Time
	WitherAt            time.Time
	BaseYield           int
	RemainingYield      int
	HarvestGoldPerYield int
	HarvestExp          int
	MaxStealCount       int
	MaxStealRatioBP     int
	StealRatioPerTimeBP int
}

func PlantTx(ctx context.Context, tx *sqlx.Tx, playerID int64, plotIndex int, snapshot PlantSnapshot, now time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE farm_plot
SET plot_instance_id = ?, crop_id = ?, crop_config_version = ?, plot_state = ?,
planted_at = ?, mature_at = ?, wither_at = ?, base_yield = ?, remaining_yield = ?,
harvest_gold_per_yield = ?, harvest_exp = ?, max_steal_count = ?, max_steal_ratio_bp = ?,
steal_ratio_per_time_bp = ?, fertilizer_count = 0, harvest_request_id = NULL,
version = version + 1, updated_at = ?
WHERE player_id = ? AND plot_index = ?`,
		snapshot.PlotInstanceID,
		snapshot.CropID,
		snapshot.CropConfigVersion,
		PlotStateGrowing,
		snapshot.PlantedAt,
		snapshot.MatureAt,
		snapshot.WitherAt,
		snapshot.BaseYield,
		snapshot.RemainingYield,
		snapshot.HarvestGoldPerYield,
		snapshot.HarvestExp,
		snapshot.MaxStealCount,
		snapshot.MaxStealRatioBP,
		snapshot.StealRatioPerTimeBP,
		now,
		playerID,
		plotIndex,
	)
	return err
}

func ClearAfterHarvestTx(ctx context.Context, tx *sqlx.Tx, playerID int64, plotIndex int, requestID string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE farm_plot
SET plot_instance_id = NULL, crop_id = NULL, crop_config_version = NULL, plot_state = ?,
planted_at = NULL, mature_at = NULL, wither_at = NULL, base_yield = NULL, remaining_yield = NULL,
harvest_gold_per_yield = NULL, harvest_exp = NULL, max_steal_count = NULL, max_steal_ratio_bp = NULL,
steal_ratio_per_time_bp = NULL, fertilizer_count = 0, harvest_request_id = ?,
version = version + 1, updated_at = ?
WHERE player_id = ? AND plot_index = ?`,
		PlotStateEmpty,
		requestID,
		now,
		playerID,
		plotIndex,
	)
	return err
}

func FertilizeTx(ctx context.Context, tx *sqlx.Tx, playerID int64, plotIndex int, matureAt time.Time, witherAt time.Time, now time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE farm_plot
SET mature_at = ?, wither_at = ?, fertilizer_count = fertilizer_count + 1,
version = version + 1, updated_at = ?
WHERE player_id = ? AND plot_index = ?`,
		matureAt,
		witherAt,
		now,
		playerID,
		plotIndex,
	)
	return err
}

func InsertFertilizerRecordTx(ctx context.Context, tx *sqlx.Tx, playerID int64, plotIndex int, plotInstanceID string, itemID string, requestID string, reduceSeconds int, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO plot_fertilizer_record
(player_id, plot_index, plot_instance_id, item_id, request_id, reduce_secs, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		playerID,
		plotIndex,
		plotInstanceID,
		itemID,
		requestID,
		reduceSeconds,
		now,
	)
	return err
}

func CountStealsForPlotTx(ctx context.Context, tx *sqlx.Tx, plotInstanceID string) (int, error) {
	var count int
	err := tx.GetContext(ctx, &count, `SELECT COUNT(*) FROM plot_steal_record WHERE plot_instance_id = ?`, plotInstanceID)
	return count, err
}

func HasStolenPlotTx(ctx context.Context, tx *sqlx.Tx, plotInstanceID string, thiefPlayerID int64) (bool, error) {
	var count int
	err := tx.GetContext(ctx, &count, `SELECT COUNT(*) FROM plot_steal_record
WHERE plot_instance_id = ? AND thief_player_id = ?`, plotInstanceID, thiefPlayerID)
	return count > 0, err
}

func GetDailyStealCountForUpdateTx(ctx context.Context, tx *sqlx.Tx, playerID int64, actionDate time.Time, now time.Time) (int, error) {
	date := actionDate.Format("2006-01-02")
	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO player_daily_counter
(player_id, action_date, steal_total_count, updated_at)
VALUES (?, ?, 0, ?)`, playerID, date, now)
	if err != nil {
		return 0, err
	}
	var count int
	err = tx.GetContext(ctx, &count, `SELECT steal_total_count FROM player_daily_counter
WHERE player_id = ? AND action_date = ? FOR UPDATE`, playerID, date)
	return count, err
}

func GetFriendDailyStealCountForUpdateTx(ctx context.Context, tx *sqlx.Tx, playerID int64, targetPlayerID int64, actionDate time.Time, now time.Time) (int, error) {
	date := actionDate.Format("2006-01-02")
	_, err := tx.ExecContext(ctx, `INSERT IGNORE INTO player_friend_daily_counter
(player_id, target_player_id, action_date, steal_count, updated_at)
VALUES (?, ?, ?, 0, ?)`, playerID, targetPlayerID, date, now)
	if err != nil {
		return 0, err
	}
	var count int
	err = tx.GetContext(ctx, &count, `SELECT steal_count FROM player_friend_daily_counter
WHERE player_id = ? AND target_player_id = ? AND action_date = ? FOR UPDATE`, playerID, targetPlayerID, date)
	return count, err
}

func IncreaseStealCountersTx(ctx context.Context, tx *sqlx.Tx, playerID int64, targetPlayerID int64, actionDate time.Time, now time.Time) error {
	date := actionDate.Format("2006-01-02")
	if _, err := tx.ExecContext(ctx, `UPDATE player_daily_counter
SET steal_total_count = steal_total_count + 1, updated_at = ?
WHERE player_id = ? AND action_date = ?`, now, playerID, date); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE player_friend_daily_counter
SET steal_count = steal_count + 1, updated_at = ?
WHERE player_id = ? AND target_player_id = ? AND action_date = ?`, now, playerID, targetPlayerID, date)
	return err
}

func ReducePlotYieldTx(ctx context.Context, tx *sqlx.Tx, ownerPlayerID int64, plotIndex int, yield int, now time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE farm_plot
SET remaining_yield = remaining_yield - ?, version = version + 1, updated_at = ?
WHERE player_id = ? AND plot_index = ?`, yield, now, ownerPlayerID, plotIndex)
	return err
}

func InsertStealRecordTx(ctx context.Context, tx *sqlx.Tx, ownerPlayerID int64, plotIndex int, plotInstanceID string, thiefPlayerID int64, stolenYield int, requestID string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO plot_steal_record
(owner_player_id, plot_index, plot_instance_id, thief_player_id, action_date, stolen_yield, request_id, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ownerPlayerID,
		plotIndex,
		plotInstanceID,
		thiefPlayerID,
		now.Format("2006-01-02"),
		stolenYield,
		requestID,
		now,
	)
	return err
}
