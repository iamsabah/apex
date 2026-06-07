// Package queue define the orchestrator engine and
// a caching client
package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// RedisClient wraps *redis.Client and implements Queue
type RedisClient struct {
	client *redis.Client
}

// NewRedisClient returns an initialized instance of
// RedisClient
func NewRedisClient(ctx context.Context, address, password string) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     address,
		Password: password,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisClient{client: client}, nil
}

// Push
func (rc *RedisClient) Push(ctx context.Context, name string, payload []byte) error {
	return rc.client.LPush(ctx, name, payload).Err()
}

// BPop
func (rc *RedisClient) BPop(ctx context.Context, name string) ([]byte, error) {
	result, err := rc.client.BLPop(ctx, 0, name).Result()
	if err != nil {
		return nil, err
	}

	return []byte(result[1]), nil
}

// Close
func (rc *RedisClient) Close() error {
	return rc.client.Close()
}
