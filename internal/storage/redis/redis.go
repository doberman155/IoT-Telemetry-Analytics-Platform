package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
}

func New(addr string) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &Client{rdb: rdb}, nil
}

func (c *Client) SaveLastState(ctx context.Context, deviceID string, data []byte) error {
	key := fmt.Sprintf("device:%s", deviceID)
	return c.rdb.Set(ctx, key, data, 24*time.Hour).Err()
}
