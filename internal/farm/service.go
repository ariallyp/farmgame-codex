package farm

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"farmgame/internal/config"
	"farmgame/internal/domain"
	"farmgame/internal/idempotency"
	"farmgame/internal/inventory"
	"farmgame/internal/outbox"
	"farmgame/internal/platform/mysql"
	"farmgame/internal/progression"
	"farmgame/internal/social"
	"farmgame/internal/wallet"

	"github.com/jmoiron/sqlx"
)

type Service struct {
	db     *sqlx.DB
	game   *config.GameConfig
	repo   *Repository
	nowUTC func() time.Time
}

func NewService(db *sqlx.DB, game *config.GameConfig) *Service {
	return &Service{
		db:     db,
		game:   game,
		repo:   NewRepository(db),
		nowUTC: time.Now,
	}
}

type PlantRequest struct {
	RequestID string `json:"requestId"`
	PlotIndex int    `json:"plotIndex"`
	CropID    string `json:"cropId"`
}

type PlantResponse struct {
	Plot domain.FarmPlot `json:"plot"`
}

type HarvestRequest struct {
	RequestID string `json:"requestId"`
	PlotIndex int    `json:"plotIndex"`
}

type FertilizeRequest struct {
	RequestID        string `json:"requestId"`
	PlotIndex        int    `json:"plotIndex"`
	FertilizerItemID string `json:"fertilizerItemId"`
}

type StealRequest struct {
	RequestID      string `json:"requestId"`
	TargetPlayerID int64  `json:"targetPlayerId"`
	PlotIndex      int    `json:"plotIndex"`
}

type HarvestResponse struct {
	GoldGain int64                    `json:"goldGain"`
	ExpGain  int64                    `json:"expGain"`
	Gold     int64                    `json:"gold"`
	Progress domain.PlayerProgression `json:"progression"`
}

type FertilizeResponse struct {
	Plot          domain.FarmPlot `json:"plot"`
	ReduceSeconds int             `json:"reduceSeconds"`
}

type StealResponse struct {
	StolenYield int   `json:"stolenYield"`
	GoldGain    int64 `json:"goldGain"`
	Gold        int64 `json:"gold"`
}

func (s *Service) ListPlots(ctx context.Context, playerID int64) ([]domain.FarmPlot, error) {
	return s.repo.ListPlotsView(ctx, playerID, s.nowUTC())
}

func (s *Service) Visit(ctx context.Context, playerID int64, targetPlayerID int64) ([]domain.FarmPlot, error) {
	if playerID == targetPlayerID {
		return s.ListPlots(ctx, playerID)
	}
	ok, err := social.NewRepository(s.db).AreFriends(ctx, playerID, targetPlayerID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFriends
	}
	return s.repo.ListPlotsView(ctx, targetPlayerID, s.nowUTC())
}

func (s *Service) Plant(ctx context.Context, playerID int64, req PlantRequest) (*PlantResponse, error) {
	if req.RequestID == "" {
		return nil, ErrRequestIDMissing
	}
	now := s.nowUTC()
	var response *PlantResponse
	err := mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		existing, err := idempotency.GetTx(ctx, tx, playerID, "plant", req.RequestID)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.Status == idempotency.StatusSuccess {
				var cached PlantResponse
				if err := json.Unmarshal(existing.ResponseBody, &cached); err != nil {
					return err
				}
				response = &cached
				return nil
			}
			return ErrRequestPending
		}
		if err := idempotency.InsertPendingTx(ctx, tx, playerID, "plant", req.RequestID, now); err != nil {
			return err
		}

		plot, err := GetPlotForUpdateTx(ctx, tx, playerID, req.PlotIndex)
		if err != nil {
			return err
		}
		if VisibleState(*plot, now) != PlotStateEmpty {
			return ErrPlotNotEmpty
		}

		progress, err := progression.GetForUpdateTx(ctx, tx, playerID)
		if err != nil {
			return err
		}
		crop, ok := s.game.Crop(req.CropID)
		if !ok {
			return fmt.Errorf("crop not found")
		}
		if progress.Level < crop.UnlockLevel {
			return ErrCropLocked
		}

		instanceID, err := newPlotInstanceID()
		if err != nil {
			return err
		}
		matureAt := now.Add(time.Duration(crop.GrowSeconds) * time.Second)
		witherAt := matureAt.Add(time.Duration(crop.WitherSeconds) * time.Second)
		snapshot := PlantSnapshot{
			PlotInstanceID:      instanceID,
			CropID:              req.CropID,
			CropConfigVersion:   s.game.Crops.Version,
			PlantedAt:           now,
			MatureAt:            matureAt,
			WitherAt:            witherAt,
			BaseYield:           crop.BaseYield,
			RemainingYield:      crop.BaseYield,
			HarvestGoldPerYield: crop.HarvestGoldPerYield,
			HarvestExp:          crop.HarvestExp,
			MaxStealCount:       crop.MaxStealCount,
			MaxStealRatioBP:     crop.MaxStealRatioBP,
			StealRatioPerTimeBP: crop.StealRatioPerTimeBP,
		}

		if _, err := inventory.ConsumeItemTx(ctx, tx, playerID, crop.SeedItemID, 1, "plant", req.RequestID, "plot", instanceID, now); err != nil {
			return err
		}
		if err := PlantTx(ctx, tx, playerID, req.PlotIndex, snapshot, now); err != nil {
			return err
		}
		if err := outbox.InsertTx(ctx, tx, "farm", instanceID, "FarmPlanted", map[string]any{
			"playerId":       playerID,
			"plotIndex":      req.PlotIndex,
			"plotInstanceId": instanceID,
			"cropId":         req.CropID,
		}, now); err != nil {
			return err
		}

		updated, err := GetPlotForUpdateTx(ctx, tx, playerID, req.PlotIndex)
		if err != nil {
			return err
		}
		view := PlotView(*updated, now)
		response = &PlantResponse{Plot: view}
		return idempotency.MarkSuccessTx(ctx, tx, playerID, "plant", req.RequestID, response, now)
	})
	return response, err
}

func (s *Service) Harvest(ctx context.Context, playerID int64, req HarvestRequest) (*HarvestResponse, error) {
	if req.RequestID == "" {
		return nil, ErrRequestIDMissing
	}
	now := s.nowUTC()
	var response *HarvestResponse
	err := mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		existing, err := idempotency.GetTx(ctx, tx, playerID, "harvest", req.RequestID)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.Status == idempotency.StatusSuccess {
				var cached HarvestResponse
				if err := json.Unmarshal(existing.ResponseBody, &cached); err != nil {
					return err
				}
				response = &cached
				return nil
			}
			return ErrRequestPending
		}
		if err := idempotency.InsertPendingTx(ctx, tx, playerID, "harvest", req.RequestID, now); err != nil {
			return err
		}

		plot, err := GetPlotForUpdateTx(ctx, tx, playerID, req.PlotIndex)
		if err != nil {
			return err
		}
		if plot.PlotInstanceID == nil || plot.CropID == nil {
			return ErrCropNotPlanted
		}
		if VisibleState(*plot, now) != PlotStateMature {
			return ErrPlotNotMature
		}
		if plot.RemainingYield == nil || plot.HarvestGoldPerYield == nil || plot.HarvestExp == nil {
			return fmt.Errorf("plot snapshot is incomplete")
		}
		instanceID := *plot.PlotInstanceID
		goldGain := int64(*plot.RemainingYield * *plot.HarvestGoldPerYield)
		expGain := int64(*plot.HarvestExp)

		newGold, err := wallet.AddGoldTx(ctx, tx, playerID, goldGain, "harvest", req.RequestID, "plot", instanceID, now)
		if err != nil {
			return err
		}
		currentProgress, err := progression.GetForUpdateTx(ctx, tx, playerID)
		if err != nil {
			return err
		}
		newExp := currentProgress.Exp + expGain
		level := s.game.LevelForExp(newExp)
		updatedProgress, err := progression.AddExpTx(ctx, tx, playerID, expGain, level.Level, level.MaxPlots, level.DailyStealLimit, level.MaxFriends, now)
		if err != nil {
			return err
		}
		if err := ClearAfterHarvestTx(ctx, tx, playerID, req.PlotIndex, req.RequestID, now); err != nil {
			return err
		}
		if err := outbox.InsertTx(ctx, tx, "farm", instanceID, "FarmHarvested", map[string]any{
			"playerId":       playerID,
			"plotIndex":      req.PlotIndex,
			"plotInstanceId": instanceID,
			"goldGain":       goldGain,
			"expGain":        expGain,
		}, now); err != nil {
			return err
		}

		response = &HarvestResponse{
			GoldGain: goldGain,
			ExpGain:  expGain,
			Gold:     newGold,
			Progress: *updatedProgress,
		}
		return idempotency.MarkSuccessTx(ctx, tx, playerID, "harvest", req.RequestID, response, now)
	})
	return response, err
}

func (s *Service) Fertilize(ctx context.Context, playerID int64, req FertilizeRequest) (*FertilizeResponse, error) {
	if req.RequestID == "" {
		return nil, ErrRequestIDMissing
	}
	now := s.nowUTC()
	var response *FertilizeResponse
	err := mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		existing, err := idempotency.GetTx(ctx, tx, playerID, "fertilize", req.RequestID)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.Status == idempotency.StatusSuccess {
				var cached FertilizeResponse
				if err := json.Unmarshal(existing.ResponseBody, &cached); err != nil {
					return err
				}
				response = &cached
				return nil
			}
			return ErrRequestPending
		}
		if err := idempotency.InsertPendingTx(ctx, tx, playerID, "fertilize", req.RequestID, now); err != nil {
			return err
		}

		plot, err := GetPlotForUpdateTx(ctx, tx, playerID, req.PlotIndex)
		if err != nil {
			return err
		}
		if plot.PlotInstanceID == nil || plot.CropID == nil || plot.MatureAt == nil || plot.WitherAt == nil {
			return ErrCropNotPlanted
		}
		if VisibleState(*plot, now) != PlotStateGrowing {
			return ErrPlotNotGrowing
		}
		fertilizer, ok := s.game.Fertilizer(req.FertilizerItemID)
		if !ok {
			return ErrFertilizerNotFound
		}
		if plot.FertilizerCount >= fertilizer.MaxPerCrop {
			return ErrFertilizerLimitExceeded
		}

		instanceID := *plot.PlotInstanceID
		if _, err := inventory.ConsumeItemTx(ctx, tx, playerID, req.FertilizerItemID, 1, "fertilize", req.RequestID, "plot", instanceID, now); err != nil {
			return err
		}

		newMatureAt, newWitherAt := reduceGrowthTime(*plot.MatureAt, *plot.WitherAt, time.Duration(fertilizer.ReduceSeconds)*time.Second, now)
		if err := FertilizeTx(ctx, tx, playerID, req.PlotIndex, newMatureAt, newWitherAt, now); err != nil {
			return err
		}
		if err := InsertFertilizerRecordTx(ctx, tx, playerID, req.PlotIndex, instanceID, req.FertilizerItemID, req.RequestID, fertilizer.ReduceSeconds, now); err != nil {
			return err
		}
		if err := outbox.InsertTx(ctx, tx, "farm", instanceID, "FarmFertilized", map[string]any{
			"playerId":         playerID,
			"plotIndex":        req.PlotIndex,
			"plotInstanceId":   instanceID,
			"fertilizerItemId": req.FertilizerItemID,
			"reduceSeconds":    fertilizer.ReduceSeconds,
		}, now); err != nil {
			return err
		}

		updated, err := GetPlotForUpdateTx(ctx, tx, playerID, req.PlotIndex)
		if err != nil {
			return err
		}
		view := PlotView(*updated, now)
		response = &FertilizeResponse{Plot: view, ReduceSeconds: fertilizer.ReduceSeconds}
		return idempotency.MarkSuccessTx(ctx, tx, playerID, "fertilize", req.RequestID, response, now)
	})
	return response, err
}

func (s *Service) Steal(ctx context.Context, playerID int64, req StealRequest) (*StealResponse, error) {
	if req.RequestID == "" {
		return nil, ErrRequestIDMissing
	}
	if playerID == req.TargetPlayerID {
		return nil, ErrCannotStealOwnPlot
	}
	now := s.nowUTC()
	var response *StealResponse
	err := mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		existing, err := idempotency.GetTx(ctx, tx, playerID, "steal", req.RequestID)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.Status == idempotency.StatusSuccess {
				var cached StealResponse
				if err := json.Unmarshal(existing.ResponseBody, &cached); err != nil {
					return err
				}
				response = &cached
				return nil
			}
			return ErrRequestPending
		}
		if err := idempotency.InsertPendingTx(ctx, tx, playerID, "steal", req.RequestID, now); err != nil {
			return err
		}

		areFriends, err := social.AreFriendsTx(ctx, tx, playerID, req.TargetPlayerID)
		if err != nil {
			return err
		}
		if !areFriends {
			return ErrNotFriends
		}

		plot, err := GetPlotForUpdateTx(ctx, tx, req.TargetPlayerID, req.PlotIndex)
		if err != nil {
			return err
		}
		if plot.PlotInstanceID == nil || plot.CropID == nil {
			return ErrCropNotPlanted
		}
		if VisibleState(*plot, now) != PlotStateMature {
			return ErrPlotNotMature
		}
		if plot.RemainingYield == nil || plot.BaseYield == nil || plot.StealRatioPerTimeBP == nil || plot.MaxStealCount == nil || plot.HarvestGoldPerYield == nil {
			return fmt.Errorf("plot steal snapshot is incomplete")
		}

		instanceID := *plot.PlotInstanceID
		stolenByPlayer, err := HasStolenPlotTx(ctx, tx, instanceID, playerID)
		if err != nil {
			return err
		}
		if stolenByPlayer {
			return ErrStealLimitExceeded
		}
		stealCount, err := CountStealsForPlotTx(ctx, tx, instanceID)
		if err != nil {
			return err
		}
		if stealCount >= *plot.MaxStealCount {
			return ErrStealLimitExceeded
		}
		progress, err := progression.GetForUpdateTx(ctx, tx, playerID)
		if err != nil {
			return err
		}
		dailyCount, err := GetDailyStealCountForUpdateTx(ctx, tx, playerID, now, now)
		if err != nil {
			return err
		}
		if dailyCount >= progress.DailyStealLimit {
			return ErrStealLimitExceeded
		}
		friendCount, err := GetFriendDailyStealCountForUpdateTx(ctx, tx, playerID, req.TargetPlayerID, now, now)
		if err != nil {
			return err
		}
		if friendCount >= 2 {
			return ErrStealLimitExceeded
		}

		stolenYield := calculateStealYield(*plot.BaseYield, *plot.RemainingYield, *plot.StealRatioPerTimeBP)
		if stolenYield <= 0 {
			return ErrNothingToSteal
		}
		if err := ReducePlotYieldTx(ctx, tx, req.TargetPlayerID, req.PlotIndex, stolenYield, now); err != nil {
			return err
		}
		if err := InsertStealRecordTx(ctx, tx, req.TargetPlayerID, req.PlotIndex, instanceID, playerID, stolenYield, req.RequestID, now); err != nil {
			return err
		}
		if err := IncreaseStealCountersTx(ctx, tx, playerID, req.TargetPlayerID, now, now); err != nil {
			return err
		}

		goldGain := int64(stolenYield * *plot.HarvestGoldPerYield)
		newGold, err := wallet.AddGoldTx(ctx, tx, playerID, goldGain, "steal", req.RequestID, "plot", instanceID, now)
		if err != nil {
			return err
		}
		if err := outbox.InsertTx(ctx, tx, "farm", instanceID, "FarmStolen", map[string]any{
			"ownerPlayerId":  req.TargetPlayerID,
			"thiefPlayerId":  playerID,
			"plotIndex":      req.PlotIndex,
			"plotInstanceId": instanceID,
			"stolenYield":    stolenYield,
			"goldGain":       goldGain,
		}, now); err != nil {
			return err
		}

		response = &StealResponse{StolenYield: stolenYield, GoldGain: goldGain, Gold: newGold}
		return idempotency.MarkSuccessTx(ctx, tx, playerID, "steal", req.RequestID, response, now)
	})
	return response, err
}

func newPlotInstanceID() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return "plot_" + hex.EncodeToString(buf[:]), nil
}

func StatusCode(err error) (int, string) {
	switch {
	case errors.Is(err, ErrRequestIDMissing):
		return 400, "request_id_missing"
	case errors.Is(err, ErrRequestPending):
		return 409, "request_pending"
	case errors.Is(err, ErrPlotNotFound):
		return 404, "plot_not_found"
	case errors.Is(err, ErrPlotNotEmpty):
		return 400, "plot_not_empty"
	case errors.Is(err, ErrPlotNotMature):
		return 400, "plot_not_mature"
	case errors.Is(err, ErrPlotNotGrowing):
		return 400, "plot_not_growing"
	case errors.Is(err, ErrCropNotPlanted):
		return 400, "crop_not_planted"
	case errors.Is(err, ErrCropLocked):
		return 400, "crop_locked"
	case errors.Is(err, ErrFertilizerNotFound):
		return 400, "fertilizer_not_found"
	case errors.Is(err, ErrFertilizerLimitExceeded):
		return 400, "fertilizer_limit_exceeded"
	case errors.Is(err, ErrNotFriends):
		return 403, "not_friends"
	case errors.Is(err, ErrCannotStealOwnPlot):
		return 400, "cannot_steal_own_plot"
	case errors.Is(err, ErrStealLimitExceeded):
		return 400, "steal_limit_exceeded"
	case errors.Is(err, ErrNothingToSteal):
		return 400, "nothing_to_steal"
	case errors.Is(err, inventory.ErrInsufficientItem):
		return 400, "insufficient_item"
	default:
		return 500, "farm_error"
	}
}

func calculateStealYield(baseYield int, remainingYield int, ratioBP int) int {
	yield := baseYield * ratioBP / 10000
	if yield <= 0 {
		yield = 1
	}
	if yield > remainingYield {
		return remainingYield
	}
	return yield
}

func reduceGrowthTime(matureAt time.Time, witherAt time.Time, reduce time.Duration, now time.Time) (time.Time, time.Time) {
	newMatureAt := matureAt.Add(-reduce)
	if newMatureAt.Before(now) {
		newMatureAt = now
	}
	newWitherAt := witherAt.Add(-reduce)
	if newWitherAt.Before(newMatureAt) {
		newWitherAt = newMatureAt
	}
	return newMatureAt, newWitherAt
}
