package repository

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"smartchef/internal/domain"

	"github.com/jmoiron/sqlx"
)

type SessionRepository struct {
	db *sqlx.DB
}

func NewSessionRepository(db *sqlx.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(
	ctx context.Context,
	session *domain.AuthSession,
) error {
	const query = `
        INSERT INTO auth_sessions (
            id,
            user_id,
            refresh_token_hash,
            created_at,
            expires_at
        )
        VALUES ($1, $2, $3, $4, $5)
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		session.ID,
		session.UserID,
		session.RefreshTokenHash,
		session.CreatedAt,
		session.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("create auth session: %w", err)
	}

	return nil
}

func (r *SessionRepository) Rotate(
	ctx context.Context,
	sessionID string,
	presentedHash []byte,
	newHash []byte,
) (int64, time.Time, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf(
			"begin session rotation: %w", err,
		)
	}
	defer tx.Rollback()

	const query = `
        SELECT
            s.user_id,
            s.refresh_token_hash,
            s.previous_refresh_token_hash,
            s.expires_at,
            s.revoked_at,
            u.email_verified_at
        FROM auth_sessions s
        JOIN users u ON u.id = s.user_id
        WHERE s.id = $1
        FOR UPDATE OF s
    `

	var userID int64
	var currentHash, previousHash []byte
	var expiresAt time.Time
	var revokedAt, verifiedAt sql.NullTime

	err = tx.QueryRowxContext(ctx, query, sessionID).Scan(
		&userID,
		&currentHash,
		&previousHash,
		&expiresAt,
		&revokedAt,
		&verifiedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, time.Time{}, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return 0, time.Time{}, fmt.Errorf(
			"load auth session: %w", err,
		)
	}

	now := time.Now().UTC()

	if revokedAt.Valid ||
		!now.Before(expiresAt) ||
		!verifiedAt.Valid {
		return 0, time.Time{}, domain.ErrInvalidRefreshToken
	}

	if len(previousHash) == 32 &&
		subtle.ConstantTimeCompare(
			previousHash, presentedHash,
		) == 1 {
		const revokeQuery = `
            UPDATE auth_sessions
            SET revoked_at = $1
            WHERE id = $2
        `

		if _, err := tx.ExecContext(
			ctx, revokeQuery, now, sessionID,
		); err != nil {
			return 0, time.Time{}, fmt.Errorf(
				"revoke replayed session: %w", err,
			)
		}

		if err := tx.Commit(); err != nil {
			return 0, time.Time{}, fmt.Errorf(
				"commit replay revocation: %w", err,
			)
		}

		return 0, time.Time{}, domain.ErrInvalidRefreshToken
	}

	if subtle.ConstantTimeCompare(
		currentHash, presentedHash,
	) != 1 {
		return 0, time.Time{}, domain.ErrInvalidRefreshToken
	}

	const rotateQuery = `
        UPDATE auth_sessions
        SET
            previous_refresh_token_hash = refresh_token_hash,
            refresh_token_hash = $1,
            rotated_at = $2
        WHERE id = $3
    `

	_, err = tx.ExecContext(
		ctx,
		rotateQuery,
		newHash,
		now,
		sessionID,
	)

	if err != nil {
		return 0, time.Time{}, fmt.Errorf(
			"update refresh token: %w", err,
		)
	}

	if err := tx.Commit(); err != nil {
		return 0, time.Time{}, fmt.Errorf(
			"commit session rotation: %w", err,
		)
	}

	return userID, expiresAt, nil
}

func (r *SessionRepository) Revoke(
	ctx context.Context,
	sessionID string,
	presentedHash []byte,
) error {
	const query = `
        UPDATE auth_sessions
        SET revoked_at = NOW()
        WHERE id = $1
          AND refresh_token_hash = $2
          AND revoked_at IS NULL
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		sessionID,
		presentedHash,
	)

	if err != nil {
		return fmt.Errorf("revoke auth session: %w", err)
	}

	return nil
}

func (r *SessionRepository) IsActive(
	ctx context.Context,
	userID int64,
	sessionID string,
) (bool, error) {
	const query = `
        SELECT EXISTS (
            SELECT 1
            FROM auth_sessions AS s
            JOIN users AS u
                ON u.id = s.user_id
            WHERE s.id = $1
              AND s.user_id = $2
              AND s.revoked_at IS NULL
              AND s.expires_at > NOW()
              AND u.email_verified_at IS NOT NULL
        )
    `

	var active bool

	err := r.db.GetContext(
		ctx,
		&active,
		query,
		sessionID,
		userID,
	)

	if err != nil {
		return false, fmt.Errorf(
			"check auth session: %w",
			err,
		)
	}

	return active, nil
}
