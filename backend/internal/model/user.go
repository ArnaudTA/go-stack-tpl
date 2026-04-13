package model

import (
	"time"
)

type User struct {
	ID       string    `db:"user_id"              json:"id"`
	LastSeen time.Time `db:"last_seen"       json:"last_seen"`
}
