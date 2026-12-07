package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const keyPrefix = "mac11:"

type RedisClient struct {
	client *redis.Client
}

// ConnectRedis parses a Redis connection URL (redis:// or rediss://),
// configures timeouts, and verifies connectivity.
func ConnectRedis(ctx context.Context, redisURL string) (*RedisClient, error) {
	if redisURL == "" {
		return nil, errors.New("redis URL is required")
	}

	if !strings.Contains(redisURL, "://") {
		redisURL = "redis://" + redisURL
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis URL: %w", err)
	}

	// Enforce explicit timeouts so a stalled Redis node never hangs workers indefinitely
	opts.DialTimeout = 5 * time.Second
	opts.ReadTimeout = 3 * time.Second
	opts.WriteTimeout = 3 * time.Second

	rdb := redis.NewClient(opts)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := rdb.Ping(pingCtx).Err(); err != nil {
		_ = rdb.Close() // Prevent connection pool goroutine leak on failed startup
		return nil, fmt.Errorf("ping redis at %s: %w", opts.Addr, err)
	}

	return &RedisClient{client: rdb}, nil
}

// Close cleanly shuts down the Redis connection pool.
func (r *RedisClient) Close() error {
	if r.client == nil {
		return nil
	}
	return r.client.Close()
}

// AcquireIdempotencyLock atomically claims an event/operation key for the given TTL.
// Returns true if acquired, false if already processed or currently in flight.
func (r *RedisClient) AcquireIdempotencyLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if key == "" {
		return false, errors.New("idempotency key cannot be empty")
	}
	if ttl <= 0 {
		return false, errors.New("ttl must be greater than zero")
	}

	acquired, err := r.client.SetNX(ctx, keyPrefix+"idem:"+key, "1", ttl).Result()
	if err != nil {
		return false, fmt.Errorf("redis setnx %s: %w", key, err)
	}
	return acquired, nil
}

// ReleaseIdempotencyLock deletes an idempotency key if the downstream operation fails
// so a subsequent Kafka redelivery can retry safely.
func (r *RedisClient) ReleaseIdempotencyLock(ctx context.Context, key string) error {
	if key == "" {
		return nil
	}
	if err := r.client.Del(ctx, keyPrefix+"idem:"+key).Err(); err != nil {
		return fmt.Errorf("redis del %s: %w", key, err)
	}
	return nil
}
