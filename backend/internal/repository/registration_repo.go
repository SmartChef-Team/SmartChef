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
	"github.com/lib/pq"
)

type RegistrationRepository struct {
	db *sqlx.DB
}

func NewRegistrationRepository(
	db *sqlx.DB,
) *RegistrationRepository {
	return &RegistrationRepository{db: db}
}

func (r *RegistrationRepository) CreateWithVerificationCode(
	ctx context.Context,
	user *domain.User,
	verification *domain.EmailVerificationToken,
) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf(
			"begin registration transaction: %w",
			err,
		)
	}

	defer tx.Rollback()

	const createUserQuery = `
        INSERT INTO users (
            email,
            password_hash,
            family_size
        )
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `

	err = tx.QueryRowxContext(
		ctx,
		createUserQuery,
		user.Email,
		user.PasswordHash,
		user.FamilySize,
	).Scan(&user.ID, &user.CreatedAt)

	if err != nil {
		var pgErr *pq.Error

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			(pgErr.Constraint == "users_email_key" ||
				pgErr.Constraint == "users_email_ci_unique") {
			return domain.ErrEmailAlreadyExist
		}

		return fmt.Errorf(
			"insert registration user: %w",
			err,
		)
	}

	verification.UserID = user.ID

	const createVerificationQuery = `
        INSERT INTO email_verification_tokens (
            user_id,
            token_hash,
            created_at,
            expires_at,
            failed_attempts
        )
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id
		`

	const recordInitialIssuance = `
    INSERT INTO email_verification_issuances (
        user_id,
        issued_at
    )
    VALUES ($1, $2)
`

	_, err = tx.ExecContext(
		ctx,
		recordInitialIssuance,
		user.ID,
		verification.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf(
			"record initial verification issuance: %w",
			err,
		)
	}

	err = tx.QueryRowxContext(
		ctx,
		createVerificationQuery,
		verification.UserID,
		verification.TokenHash,
		verification.CreatedAt,
		verification.ExpiresAt,
		verification.FailedAttempts,
	).Scan(&verification.ID)

	if err != nil {
		return fmt.Errorf(
			"insert verification code: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"commit registration transaction: %w",
			err,
		)
	}

	return nil
}

func (r *RegistrationRepository) VerifyEmailCode(
	ctx context.Context,
	email string,
	codeHash []byte,
) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf(
			"begin email verification transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	const query = `
        SELECT
            u.id,
            t.id,
            t.token_hash,
            t.expires_at,
            t.used_at,
            t.failed_attempts,
            t.failed_attempts_in_window,
            t.failed_attempts_window_started_at,
            u.email_verified_at
        FROM users u
        JOIN email_verification_tokens t
            ON t.user_id = u.id
        WHERE LOWER(u.email) = $1
        FOR UPDATE OF u, t
    `

	var userID, verificationID int64
	var storedHash []byte
	var expiresAt time.Time
	var usedAt, verifiedAt sql.NullTime
	var failedAttempts int
	var hourlyFailures int
	var failureWindowStart time.Time

	err = tx.QueryRowxContext(ctx, query, email).Scan(
		&userID,
		&verificationID,
		&storedHash,
		&expiresAt,
		&usedAt,
		&failedAttempts,
		&hourlyFailures,
		&failureWindowStart,
		&verifiedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrInvalidVerificationCode
	}
	if err != nil {
		return fmt.Errorf(
			"load email verification: %w",
			err,
		)
	}

	now := time.Now().UTC()

	if verifiedAt.Valid ||
		usedAt.Valid ||
		!now.Before(expiresAt) ||
		failedAttempts >= 5 {
		return domain.ErrInvalidVerificationCode
	}

	if hourlyFailures >= verificationMaxErrorsPerHour &&
		now.Before(failureWindowStart.Add(time.Hour)) {
		return domain.ErrInvalidVerificationCode
	}

	if subtle.ConstantTimeCompare(
		codeHash,
		storedHash,
	) != 1 {
		const incrementAttempts = `
            UPDATE email_verification_tokens
            SET
                failed_attempts = failed_attempts + 1,
                failed_attempts_in_window =
                    CASE
                        WHEN failed_attempts_window_started_at
                             <= $2::timestamptz - INTERVAL '1 hour'
                        THEN 1
                        ELSE failed_attempts_in_window + 1
                    END,
                failed_attempts_window_started_at =
                    CASE
                        WHEN failed_attempts_window_started_at
                             <= $2::timestamptz - INTERVAL '1 hour'
                        THEN $2
                        ELSE failed_attempts_window_started_at
                    END
            WHERE id = $1
        `

		_, err = tx.ExecContext(
			ctx,
			incrementAttempts,
			verificationID,
			now,
		)
		if err != nil {
			return fmt.Errorf(
				"increment verification attempts: %w",
				err,
			)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf(
				"commit failed verification attempt: %w",
				err,
			)
		}

		return domain.ErrInvalidVerificationCode
	}

	const confirmUser = `
        UPDATE users
        SET email_verified_at = $1
        WHERE id = $2
    `

	_, err = tx.ExecContext(ctx, confirmUser, now, userID)
	if err != nil {
		return fmt.Errorf("confirm email: %w", err)
	}

	const consumeCode = `
        UPDATE email_verification_tokens
        SET used_at = $1
        WHERE id = $2
    `

	_, err = tx.ExecContext(
		ctx,
		consumeCode,
		now,
		verificationID,
	)
	if err != nil {
		return fmt.Errorf(
			"consume verification code: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"commit email verification: %w",
			err,
		)
	}

	return nil
}

const (
	verificationResendCooldown   = time.Minute
	verificationMaxIssuesPerHour = 3
	verificationMaxErrorsPerHour = 10
)

func (r *RegistrationRepository) ReissueVerificationCode(
	ctx context.Context,
	email string,
	newCodeHash []byte,
	ttl time.Duration,
) (bool, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf(
			"begin resend transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	const query = `
        SELECT
            u.id,
            u.email_verified_at,
            t.id,
            t.token_hash,
            t.created_at,
            t.used_at,
            t.failed_attempts_in_window,
            t.failed_attempts_window_started_at
        FROM users u
        JOIN email_verification_tokens t
            ON t.user_id = u.id
        WHERE LOWER(u.email) = $1
        FOR UPDATE OF u, t
    `

	var userID, verificationID int64
	var verifiedAt, usedAt sql.NullTime
	var oldCodeHash []byte
	var previousIssuedAt time.Time
	var hourlyFailures int
	var failureWindowStart time.Time

	err = tx.QueryRowxContext(ctx, query, email).Scan(
		&userID,
		&verifiedAt,
		&verificationID,
		&oldCodeHash,
		&previousIssuedAt,
		&usedAt,
		&hourlyFailures,
		&failureWindowStart,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf(
			"load verification for resend: %w",
			err,
		)
	}

	now := time.Now().UTC()

	if verifiedAt.Valid || usedAt.Valid {
		return false, nil
	}

	if now.Before(
		previousIssuedAt.Add(verificationResendCooldown),
	) {
		return false, nil
	}

	if hourlyFailures >= verificationMaxErrorsPerHour &&
		now.Before(failureWindowStart.Add(time.Hour)) {
		return false, nil
	}

	const countIssuances = `
        SELECT COUNT(*)
        FROM email_verification_issuances
        WHERE user_id = $1
          AND issued_at > $2
    `

	var issuanceCount int

	err = tx.GetContext(
		ctx,
		&issuanceCount,
		countIssuances,
		userID,
		now.Add(-time.Hour),
	)
	if err != nil {
		return false, fmt.Errorf(
			"count verification issuances: %w",
			err,
		)
	}

	if issuanceCount >= verificationMaxIssuesPerHour {
		return false, nil
	}

	if subtle.ConstantTimeCompare(
		oldCodeHash,
		newCodeHash,
	) == 1 {
		return false, domain.ErrVerificationCodeCollision
	}

	const updateVerification = `
        UPDATE email_verification_tokens
        SET
            token_hash = $1,
            created_at = $2,
            expires_at = $3,
            used_at = NULL,
            failed_attempts = 0
        WHERE id = $4
    `

	_, err = tx.ExecContext(
		ctx,
		updateVerification,
		newCodeHash,
		now,
		now.Add(ttl),
		verificationID,
	)
	if err != nil {
		return false, fmt.Errorf(
			"replace verification code: %w",
			err,
		)
	}

	const recordIssuance = `
        INSERT INTO email_verification_issuances (
            user_id,
            issued_at
        )
        VALUES ($1, $2)
    `

	_, err = tx.ExecContext(
		ctx,
		recordIssuance,
		userID,
		now,
	)
	if err != nil {
		return false, fmt.Errorf(
			"record verification issuance: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf(
			"commit verification resend: %w",
			err,
		)
	}

	return true, nil
}

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	var user domain.User

	const query = `
        SELECT
            id,
            email,
            password_hash,
            email_verified_at
        FROM users
        WHERE LOWER(email) = $1
    `

	err := r.db.GetContext(
		ctx,
		&user,
		query,
		email,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf(
			"get user by email: %w",
			err,
		)
	}

	return &user, nil
}
