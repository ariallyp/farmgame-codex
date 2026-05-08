package social

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"farmgame/internal/platform/mysql"

	"github.com/jmoiron/sqlx"
	goredis "github.com/redis/go-redis/v9"
)

type Service struct {
	db    *sqlx.DB
	redis *goredis.Client
	repo  *Repository
}

func NewService(db *sqlx.DB, redis *goredis.Client) *Service {
	return &Service{db: db, redis: redis, repo: NewRepository(db)}
}

func (s *Service) Request(ctx context.Context, playerID int64, targetPlayerID int64) error {
	if playerID <= 0 || targetPlayerID <= 0 || playerID == targetPlayerID {
		return ErrInvalidTarget
	}
	now := time.Now()
	return mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		return RequestTx(ctx, tx, playerID, targetPlayerID, now)
	})
}

func (s *Service) Accept(ctx context.Context, playerID int64, requesterID int64) error {
	if playerID <= 0 || requesterID <= 0 || playerID == requesterID {
		return ErrInvalidTarget
	}
	now := time.Now()
	if err := mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		return AcceptTx(ctx, tx, playerID, requesterID, now)
	}); err != nil {
		return err
	}
	return s.cacheFriendPair(ctx, playerID, requesterID)
}

func (s *Service) Reject(ctx context.Context, playerID int64, requesterID int64) error {
	if playerID <= 0 || requesterID <= 0 || playerID == requesterID {
		return ErrInvalidTarget
	}
	return mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		return RejectTx(ctx, tx, playerID, requesterID)
	})
}

func (s *Service) Delete(ctx context.Context, playerID int64, friendPlayerID int64) error {
	if playerID <= 0 || friendPlayerID <= 0 || playerID == friendPlayerID {
		return ErrInvalidTarget
	}
	if err := mysql.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		return DeleteTx(ctx, tx, playerID, friendPlayerID)
	}); err != nil {
		return err
	}
	pipe := s.redis.Pipeline()
	pipe.SRem(ctx, friendKey(playerID), friendPlayerID)
	pipe.SRem(ctx, friendKey(friendPlayerID), playerID)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *Service) ListFriends(ctx context.Context, playerID int64) ([]int64, error) {
	friends, err := s.repo.ListFriends(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if len(friends) > 0 {
		values := make([]interface{}, 0, len(friends))
		for _, id := range friends {
			values = append(values, id)
		}
		_ = s.redis.SAdd(ctx, friendKey(playerID), values...).Err()
	}
	return friends, nil
}

func (s *Service) ListPendingRequests(ctx context.Context, playerID int64) ([]FriendEdge, error) {
	return s.repo.ListPendingRequests(ctx, playerID)
}

func (s *Service) AreFriends(ctx context.Context, playerID int64, targetPlayerID int64) (bool, error) {
	if playerID == targetPlayerID {
		return false, nil
	}
	cached, err := s.redis.SIsMember(ctx, friendKey(playerID), targetPlayerID).Result()
	if err == nil && cached {
		return true, nil
	}
	ok, err := s.repo.AreFriends(ctx, playerID, targetPlayerID)
	if err != nil {
		return false, err
	}
	if ok {
		_ = s.cacheFriendPair(ctx, playerID, targetPlayerID)
	}
	return ok, nil
}

func (s *Service) cacheFriendPair(ctx context.Context, a int64, b int64) error {
	pipe := s.redis.Pipeline()
	pipe.SAdd(ctx, friendKey(a), b)
	pipe.SAdd(ctx, friendKey(b), a)
	_, err := pipe.Exec(ctx)
	return err
}

func friendKey(playerID int64) string {
	return fmt.Sprintf("friend:list:%d", playerID)
}

func ParsePlayerID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidTarget
	}
	return id, nil
}

func StatusCode(err error) (int, string) {
	switch {
	case errors.Is(err, ErrInvalidTarget):
		return 400, "invalid_target"
	case errors.Is(err, ErrRequestNotFound):
		return 404, "friend_request_not_found"
	case errors.Is(err, ErrNotFriends):
		return 403, "not_friends"
	default:
		return 500, "social_error"
	}
}
