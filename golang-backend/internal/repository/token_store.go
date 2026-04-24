package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type TokenStore interface {
	SetRefreshToken(ctx context.Context, userID uint, token string, expiry time.Duration) error
	GetRefreshToken(ctx context.Context, userID uint) (string, error)
}

type redisTokenStore struct {
	client *redis.Client
}

func NewRedisTokenStore(client *redis.Client) TokenStore {
	return &redisTokenStore{client: client}
}

func (r *redisTokenStore) SetRefreshToken(ctx context.Context, userID uint, token string, expiry time.Duration) error {
	key := fmt.Sprintf("refresh_token:%d", userID)
	return r.client.Set(ctx, key, token, expiry).Err()
}

func (r *redisTokenStore) GetRefreshToken(ctx context.Context, userID uint) (string, error) {
	key := fmt.Sprintf("refresh_token:%d", userID)
	return r.client.Get(ctx, key).Result()
}
