package cache

import (
	"context"
	"encoding/json"
	"time"

	redislib "github.com/redis/go-redis/v9"

	"github.com/nonot/go-stack-tpl/backend/internal/users/domain"
)

const cacheTTL = 2 * time.Minute

type UserCache struct {
	client *redislib.Client
}

func NewUserCache(client *redislib.Client) *UserCache {
	return &UserCache{client: client}
}

func (c *UserCache) Get(ctx context.Context, id string) (*domain.User, bool, error) {
	data, err := c.client.Get(ctx, cacheKey(id)).Bytes()
	if err == redislib.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var user domain.User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, false, err
	}
	return &user, true, nil
}

func (c *UserCache) Set(ctx context.Context, user *domain.User) error {
	encoded, err := json.Marshal(user)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, cacheKey(user.ID), encoded, cacheTTL).Err()
}

func (c *UserCache) Delete(ctx context.Context, id string) error {
	return c.client.Del(ctx, cacheKey(id)).Err()
}

func cacheKey(id string) string {
	return "demo-user:" + id
}
