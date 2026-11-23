package database

import (
	"context"
	"log"
	"time"
)

type RedisClient struct {
	Client *redis.Client
}

// ConnectRedis initialises the redis client and verifies connectivity
func ConnectRedis(addr string) (*RedisClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	log.Println("Connected to Redis Successfully")
	return &RedisClient{Client: rdb}, nil
}

func (r *RedisClient) SetIfNotExist(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return r.Client.SetNX(ctx, key, "1", ttl).Result()
}
