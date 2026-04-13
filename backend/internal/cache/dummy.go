package cache

import (
	"context"
	"encoding/json"
	"time"
)

const userTTL = 30 * time.Second

func (r *Redis) SetUser(ctx context.Context, userID string, status interface{}) error {
	data, err := json.Marshal(status)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, dummyKey(userID), data, userTTL).Err()
}


func dummyKey(dummyID string) string {
	return "dummy:status:" + dummyID
}