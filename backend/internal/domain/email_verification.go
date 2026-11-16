package domain

import "time"

type EmailVerificationToken struct {
	ID                        int64      `db:"id" json:"id"`
	UserID                    int64      `db:"user_id" json:"user_id"`
	TokenHash                 []byte     `db:"token_hash" json:"-"`
	CreatedAt                 time.Time  `db:"created_at" json:"created_at"`
	ExpiresAt                 time.Time  `db:"expires_at" json:"expires_at"`
	UsedAt                    *time.Time `db:"used_at" json:"used_at"`
	FailedAttempts            int        `db:"failed_attempts" json:"-"`
	FailedAttemptsInWindow    int        `db:"failed_attempts_in_window" json:"-"`
	FailedAttemptsWindowStart time.Time  `db:"failed_attempts_window_started_at" json:"-"`
}
