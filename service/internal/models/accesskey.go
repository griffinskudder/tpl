package models

import "time"

type AccessKey struct {
	Name      string
	KeyHash   string
	CreatedAt time.Time
}
