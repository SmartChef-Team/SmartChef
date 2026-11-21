package domain

import "time"

type User struct {
	ID              int64      `db:"id" json:"id"`
	Email           string     `db:"email" json:"email"`
	Name            string     `db:"name" json:"name"`
	PasswordHash    string     `db:"password_hash" json:"-"`
	FamilySize      *int       `db:"family_size" json:"family_size"`
	EmailVerifiedAt *time.Time `db:"email_verified_at" json:"email_verified_at"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	Address         string     `db:"address" json:"address"`
}

type UserRestriction struct {
	ID     int64  `db:"id" json:"id"`
	UserID int64  `db:"user_id" json:"user_id"`
	Type   string `db:"type" json:"type"`
	Value  string `db:"value" json:"value"`
}
