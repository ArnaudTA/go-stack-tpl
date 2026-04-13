package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const StatusTTL = 30 * time.Second

type Redis struct {
	client *redis.Client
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

	return &Redis{client: client}, nil
}

func (r *Redis) Close() error {
	return r.client.Close()
}

func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// ─── Pub/Sub : Dummy Notifications ─────────────────────────

const dummyChannelPrefix = "dummy:"

// PublishApprovalEvent publie un événement d'approbation/rejet sur le canal Redis
func (r *Redis) PublishApprovalEvent(ctx context.Context, userID, message string) error {
	return r.client.Publish(ctx, dummyChannelPrefix+userID, message).Err()
}

// SubscribeApproval souscrit au canal d'approbation d'un utilisateur.
// Retourne un PubSub qui émet les messages d'approbation/rejet en temps réel.
func (r *Redis) SubscribeApproval(ctx context.Context, userID string) *redis.PubSub {
	return r.client.Subscribe(ctx, dummyChannelPrefix+userID)
}
