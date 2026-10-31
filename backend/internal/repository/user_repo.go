package repository

import (
	"context"
	"database/sql"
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

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	var user domain.User

	query := `SELECT id, email, password_hash, family_size, address, created_at FROM users WHERE id = $1`

	err := r.db.GetContext(ctx, &user, query, id)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("Error getting user %w", err)
	}
	return &user, nil
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	query := `
			INSERT INTO users (email, password_hash, family_size, address)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at`

	err := r.db.QueryRowxContext(ctx, query, user.Email, user.PasswordHash, user.FamilySize, user.Address).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("Error creating user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) GetRestrictions(ctx context.Context, userID int64) ([]domain.UserRestriction, error) {
	var restrictions []domain.UserRestriction

	query := `SELECT id, user_id, type, value FROM user_restrictions WHERE user_id = $1`

	err := r.db.SelectContext(ctx, &restrictions, query, userID)
	if err != nil {
		return nil, fmt.Errorf("Error getting restrictions: %w", err)
	}
	return restrictions, nil
}

func (r *UserRepository) AddRestriction(ctx context.Context, restriction *domain.UserRestriction) (*domain.UserRestriction, error) {
	query := `
		INSERT INTO user_restrictions (user_id, type, "value") 
		VALUES ($1, $2, $3) 
		RETURNING id`
	err := r.db.QueryRowxContext(ctx, query, restriction.UserID, restriction.Type, restriction.Value).Scan(&restriction.ID)
	if err != nil {
		return nil, fmt.Errorf("error adding restriction: %w", err)
	}
	return restriction, nil
}
