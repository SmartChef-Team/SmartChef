package repository

import (
	"context"
	"fmt"
	"github.com/jmoiron/sqlx"
	"smartchef/internal/domain"
	"time"
)

type CategoryRepository struct{ db *sqlx.DB }

func NewCategoryRepository(db *sqlx.DB) *CategoryRepository { return &CategoryRepository{db: db} }

func (r *CategoryRepository) GetAll(ctx context.Context, search string) ([]domain.Category, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	categories := make([]domain.Category, 0)
	err := r.db.SelectContext(ctx, &categories,
		`SELECT id, name FROM categories WHERE strpos(lower(name), lower($1)) > 0 ORDER BY id`, search)
	if err != nil {
		return nil, fmt.Errorf("get categories: %w", err)
	}
	return categories, nil
}
