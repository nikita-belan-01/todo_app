package pool

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Pool interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	SetNX(ctx context.Context, key string, value any, ttl time.Duration) error
	Del(ctx context.Context, keys ...string) error
	HGet(ctx context.Context, key, field string) ([]byte, error)
	HSet(ctx context.Context, key, field string, value any, ttl time.Duration) error
	TTL() time.Duration
	Close() error
}
