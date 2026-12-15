package goredis

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/nikita-belan-01/todo_app/config"
	"github.com/nikita-belan-01/todo_app/internal/core/repository/redis/pool"
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

type Pool struct {
	client *redis.Client
	ttl    time.Duration
}

func NewPool(ctx context.Context, conf *config.Redis) (*Pool, error) {
	client := redis.NewClient(&redis.Options{
		Addr:                  net.JoinHostPort(conf.Host, strconv.Itoa(conf.Port)),
		Password:              conf.Password,
		DB:                    conf.DB,
		DialTimeout:           conf.OperationTimeout,
		ReadTimeout:           conf.OperationTimeout,
		WriteTimeout:          conf.OperationTimeout,
		ContextTimeoutEnabled: true,
		MaxRetries:            -1,
		MaintNotificationsConfig: &maintnotifications.Config{
			Mode: maintnotifications.ModeDisabled,
		},
	})

	if err := client.Ping(ctx).Err(); err != nil {
		pingErr := fmt.Errorf("redis ping: %w", err)

		if closeErr := client.Close(); closeErr != nil {
			return nil, errors.Join(pingErr, fmt.Errorf("close redis client: %w", closeErr))
		}

		return nil, pingErr
	}

	return &Pool{client: client, ttl: conf.TTL}, nil
}

func (p *Pool) Get(ctx context.Context, key string) ([]byte, error) {
	value, err := p.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, mapError(err)
	}

	return value, nil
}

func (p *Pool) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	return mapError(p.client.Set(ctx, key, value, ttl).Err())
}

func (p *Pool) SetNX(ctx context.Context, key string, value any, ttl time.Duration) error {
	return mapError(p.client.SetNX(ctx, key, value, ttl).Err())
}

func (p *Pool) FillCache(
	ctx context.Context,
	key, field string,
	load func() ([]byte, error),
) error {
	err := p.client.Watch(ctx, func(tx *redis.Tx) error {
		data, err := load()
		if err != nil {
			return err
		}

		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			if field == "" {
				pipe.SetNX(ctx, key, data, p.ttl)
			} else {
				pipe.HSet(ctx, key, field, data)
				pipe.HExpire(ctx, key, p.ttl, field)
			}

			return nil
		})

		return err
	}, key)
	if errors.Is(err, redis.TxFailedErr) {
		return nil
	}

	return mapError(err)
}

func (p *Pool) Invalidate(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}

	if _, err := p.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, key := range keys {
			pipe.Set(ctx, key, "", 0)
		}
		pipe.Del(ctx, keys...)

		return nil
	}); err != nil {
		return mapError(err)
	}

	return nil
}

func (p *Pool) Del(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}

	return mapError(p.client.Del(ctx, keys...).Err())
}

func (p *Pool) HGet(ctx context.Context, key, field string) ([]byte, error) {
	value, err := p.client.HGet(ctx, key, field).Bytes()
	if err != nil {
		return nil, mapError(err)
	}

	return value, nil
}

func (p *Pool) HSet(ctx context.Context, key, field string, value any, ttl time.Duration) error {
	if _, err := p.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.HSet(ctx, key, field, value)
		pipe.HExpire(ctx, key, ttl, field)

		return nil
	}); err != nil {
		return mapError(err)
	}

	return nil
}

func (p *Pool) TTL() time.Duration {
	return p.ttl
}

func (p *Pool) Close() error {
	return p.client.Close()
}

func mapError(err error) error {
	if errors.Is(err, redis.Nil) {
		return pool.ErrNotFound
	}

	return err
}
