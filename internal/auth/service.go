package auth

import (
	"context"
	"fmt"
	"time"

	"farmgame/internal/config"
	"farmgame/internal/farm"
	"farmgame/internal/inventory"
	"farmgame/internal/platform/mysql"
	"farmgame/internal/profile"
	"farmgame/internal/progression"
	"farmgame/internal/session"
	"farmgame/internal/wallet"

	"github.com/jmoiron/sqlx"
)

type Service struct {
	db      *sqlx.DB
	cfg     config.AppConfig
	session *session.Store
}

func NewService(db *sqlx.DB, cfg config.AppConfig, session *session.Store) *Service {
	return &Service{db: db, cfg: cfg, session: session}
}

type LoginResult struct {
	Token    string `json:"token"`
	PlayerID int64  `json:"playerId"`
}

func (s *Service) Login(ctx context.Context, playerID int64) (*LoginResult, error) {
	if playerID <= 0 {
		return nil, fmt.Errorf("player id must be positive")
	}

	now := time.Now()
	if err := mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if err := profile.InsertTx(ctx, tx, playerID, now); err != nil {
			return err
		}
		if err := progression.InsertTx(ctx, tx, playerID, s.cfg.InitialPlots, now); err != nil {
			return err
		}
		if err := wallet.InsertTx(ctx, tx, playerID, s.cfg.InitialGold, now); err != nil {
			return err
		}
		if err := farm.InsertInitialPlotsTx(ctx, tx, playerID, s.cfg.InitialPlots, now); err != nil {
			return err
		}
		if err := inventory.UpsertItemTx(ctx, tx, playerID, s.cfg.InitialSeedItemID, s.cfg.InitialSeedQuantity, now); err != nil {
			return err
		}
		if s.cfg.InitialFertilizerItemID != "" && s.cfg.InitialFertilizerQuantity > 0 {
			if err := inventory.UpsertItemTx(ctx, tx, playerID, s.cfg.InitialFertilizerItemID, s.cfg.InitialFertilizerQuantity, now); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	token, err := s.session.Create(ctx, playerID)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, PlayerID: playerID}, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.session.Delete(ctx, token)
}
