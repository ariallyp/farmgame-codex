package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type Store struct {
	redis *goredis.Client
	ttl   time.Duration
}

func NewStore(redis *goredis.Client, ttl time.Duration) *Store {
	return &Store{redis: redis, ttl: ttl}
}

func (s *Store) Create(ctx context.Context, playerID int64) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	key := sessionKey(token)
	if err := s.redis.Set(ctx, key, strconv.FormatInt(playerID, 10), s.ttl).Err(); err != nil {
		return "", fmt.Errorf("store session: %w", err)
	}
	return token, nil
}

func (s *Store) Get(ctx context.Context, token string) (int64, error) {
	value, err := s.redis.Get(ctx, sessionKey(token)).Result()
	if err != nil {
		return 0, err
	}
	playerID, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse session player id: %w", err)
	}
	return playerID, nil
}

func (s *Store) Delete(ctx context.Context, token string) error {
	return s.redis.Del(ctx, sessionKey(token)).Err()
}

func sessionKey(token string) string {
	return "session:" + token
}

func randomToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(buf[:]), nil
}
