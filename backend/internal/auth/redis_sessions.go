package auth

import (
	"context"
	"time"

	"errors"

	"github.com/redis/go-redis/v9"
)

type RedisSessions struct{ client *redis.Client }

func NewRedisSessions(client *redis.Client) *RedisSessions { return &RedisSessions{client: client} }

func (s *RedisSessions) SaveSession(ctx context.Context, key, userID string, ttl time.Duration) error {
	return s.client.Set(ctx, key, userID, ttl).Err()
}
func (s *RedisSessions) GetSession(ctx context.Context, key string) (string, error) {
	userID, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrNotAuthenticated
	}
	return userID, err
}
func (s *RedisSessions) DeleteSession(ctx context.Context, key string) error {
	return s.client.Del(ctx, key).Err()
}
