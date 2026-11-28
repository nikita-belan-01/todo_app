package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/nikita-belan-01/todo_app/pkg/default_env"
)

var (
	ErrEmptyRedisPassword = errors.New("empty REDIS_PASSWORD")
	ErrInvalidRedisDB     = errors.New("parameter must be between 0 and 15")
)

type Redis struct {
	Host             string
	Port             int
	Password         string
	DB               int
	TTL              time.Duration
	PingTimeout      time.Duration
	OperationTimeout time.Duration
}

func newRedis() (Redis, error) {
	host := default_env.GetString("REDIS_HOST", "127.0.0.1")

	port, err := default_env.GetNumber("REDIS_PORT", 6379)
	if err != nil {
		return Redis{}, err
	}

	if err = validatePort(port); err != nil {
		return Redis{}, fmt.Errorf("REDIS_PORT: %w", err)
	}

	password := default_env.GetString("REDIS_PASSWORD", "")
	if password == "" {
		return Redis{}, ErrEmptyRedisPassword
	}

	db, err := default_env.GetNumber("REDIS_DB", 0)
	if err != nil {
		return Redis{}, err
	}

	if db < 0 || db > 15 {
		return Redis{}, fmt.Errorf("REDIS_DB: %w", ErrInvalidRedisDB)
	}

	ttl, err := default_env.GetDuration("REDIS_TTL", 5*time.Minute)
	if err != nil {
		return Redis{}, err
	}

	if err = validateDuration(ttl); err != nil {
		return Redis{}, fmt.Errorf("REDIS_TTL: %w", err)
	}

	pingTimeout, err := default_env.GetDuration("REDIS_PING_TIMEOUT", 5*time.Second)
	if err != nil {
		return Redis{}, err
	}

	if err = validateDuration(pingTimeout); err != nil {
		return Redis{}, fmt.Errorf("REDIS_PING_TIMEOUT: %w", err)
	}

	operationTimeout, err := default_env.GetDuration("REDIS_OPERATION_TIMEOUT", 200*time.Millisecond)
	if err != nil {
		return Redis{}, err
	}

	if err = validateDuration(operationTimeout); err != nil {
		return Redis{}, fmt.Errorf("REDIS_OPERATION_TIMEOUT: %w", err)
	}

	return Redis{
		Host:             host,
		Port:             port,
		Password:         password,
		DB:               db,
		TTL:              ttl,
		PingTimeout:      pingTimeout,
		OperationTimeout: operationTimeout,
	}, nil
}
