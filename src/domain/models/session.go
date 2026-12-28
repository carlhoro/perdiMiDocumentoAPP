package models

import "time"

type Session struct {
	Token     string
	ExpiresAt time.Time
	User      User
}
