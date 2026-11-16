package domain

import "time"

type AuthSession struct {
	ID               string
	UserID           int64
	RefreshTokenHash []byte
	CreatedAt        time.Time
	ExpiresAt        time.Time
}
