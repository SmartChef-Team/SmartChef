package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"smartchef/internal/domain"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByID(
	ctx context.Context,
	id int64,
) (*domain.User, error) {
	var user domain.User

	query := `
        SELECT
            id,
            email,
            name,
            password_hash,
            family_size,
            COALESCE(address, '') AS address,
            email_verified_at,
            created_at
        FROM users
        WHERE id = $1
    `

	if err := r.db.GetContext(ctx, &user, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("get user by ID: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetRestrictions(
	ctx context.Context,
	userID int64,
) ([]domain.UserRestriction, error) {
	restrictions := []domain.UserRestriction{}

	const query = `
        SELECT id, user_id, type, value
        FROM user_restrictions
        WHERE user_id = $1 ORDER BY id
    `

	if err := r.db.SelectContext(
		ctx,
		&restrictions,
		query,
		userID,
	); err != nil {
		return nil, fmt.Errorf("get restrictions: %w", err)
	}

	return restrictions, nil
}

func (r *UserRepository) AddRestriction(
	ctx context.Context,
	restriction *domain.UserRestriction,
) (*domain.UserRestriction, error) {
	const query = `
        INSERT INTO user_restrictions (user_id, type, "value")
        VALUES ($1, $2, $3)
        ON CONFLICT (user_id,type,lower(btrim(value))) DO NOTHING
        RETURNING id
    `

	err := r.db.QueryRowxContext(
		ctx,
		query,
		restriction.UserID,
		restriction.Type,
		restriction.Value,
	).Scan(&restriction.ID)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPreferenceExists
	}
	if err != nil {
		return nil, fmt.Errorf("add restriction: %w", err)
	}

	return restriction, nil
}

func (r *UserRepository) GetMe(
	ctx context.Context,
	userID int64,
) (*domain.User, error) {
	const query = `
        SELECT
            id,
            email,
            name,
            email_verified_at
        FROM users
        WHERE id = $1
    `

	var user domain.User

	err := r.db.GetContext(
		ctx,
		&user,
		query,
		userID,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf(
			"get current user: %w",
			err,
		)
	}

	return &user, nil
}

// UpdateProfile изменяет только переданные поля пользователя.
// nil означает «оставить текущее значение», а пустая строка позволяет очистить имя/адрес.
func (r *UserRepository) UpdateProfile(
	ctx context.Context,
	userID int64,
	name *string,
	familySize *int,
	address *string,
) (*domain.User, error) {
	const query = `
        UPDATE users
        SET name = COALESCE($2::VARCHAR, name),
            family_size = COALESCE($3::INTEGER, family_size),
            address = COALESCE($4::VARCHAR, address)
        WHERE id = $1
        RETURNING
            id, email, name, password_hash, family_size,
            COALESCE(address, '') AS address,
            email_verified_at, created_at
    `

	var user domain.User
	err := r.db.GetContext(ctx, &user, query, userID, name, familySize, address)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("update user profile: %w", err)
	}
	return &user, nil
}

func (r *UserRepository) DeleteRestriction(ctx context.Context, user, restriction int64) error {
	var id int64
	return r.db.QueryRowContext(ctx, "DELETE FROM user_restrictions WHERE user_id=$1 AND id=$2 RETURNING id", user, restriction).Scan(&id)
}
