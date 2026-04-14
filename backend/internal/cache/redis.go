package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const DeviceStatusTTL = 30 * time.Second

type Redis struct {
	client    *redis.Client
	userCache *UserCache
}

func NewRedis(url string) (*Redis, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	userCache := NewUserCache(client)

	return &Redis{client: client, userCache: userCache}, nil
}

func (r *Redis) Close() error {
	return r.client.Close()
}

func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *Redis) UserCache() *UserCache {
	return r.userCache
}
