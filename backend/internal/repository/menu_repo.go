package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"smartchef/internal/domain"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type MenuInventoryItem struct {
	IngredientID   int64      `db:"ingredient_id"`
	Quantity       float64    `db:"quantity"`
	Unit           string     `db:"unit"`
	ExpirationDate *time.Time `db:"expiration_date"`
}

type MenuUserContext struct {
	FamilySize        int
	RestrictionsCount int
	Favorites         []int64
	Inventory         []MenuInventoryItem
}

type MenuRepository struct {
	db *sqlx.DB
}

func NewMenuRepository(db *sqlx.DB) *MenuRepository {
	return &MenuRepository{db: db}
}

func (r *MenuRepository) LoadUserContext(
	ctx context.Context,
	userID int64,
) (MenuUserContext, error) {
	var result MenuUserContext

	if err := r.db.GetContext(
		ctx,
		&result.FamilySize,
		`SELECT COALESCE(family_size, 1) FROM users WHERE id = $1`,
		userID,
	); err != nil {
		return result, fmt.Errorf("load family size: %w", err)
	}

	if err := r.db.GetContext(
		ctx,
		&result.RestrictionsCount,
		`SELECT COUNT(*) FROM user_restrictions WHERE user_id = $1`,
		userID,
	); err != nil {
		return result, fmt.Errorf("check restrictions: %w", err)
	}

	favorites, err := NewPreferencesRepository(r.db).Favorites(ctx, userID)
	if err != nil {
		return result, fmt.Errorf("read menu favorites: %w", err)
	}
	result.Favorites = favorites
	result.Inventory = make([]MenuInventoryItem, 0)

	const query = `
		SELECT ingredient_id, quantity, unit, expiration_date
		FROM user_inventory
		WHERE user_id = $1
		  AND (
		      expiration_date IS NULL
		      OR expiration_date >= NOW()
		  )
	`

	if err := r.db.SelectContext(
		ctx,
		&result.Inventory,
		query,
		userID,
	); err != nil {
		return result, fmt.Errorf("load inventory: %w", err)
	}

	return result, nil
}

func (r *MenuRepository) GetMealTypes(
	ctx context.Context,
	ids []int64,
) (map[int64][]string, error) {
	result := make(map[int64][]string, len(ids))

	if len(ids) == 0 {
		return result, nil
	}

	var rows []struct {
		RecipeID int64  `db:"recipe_id"`
		MealType string `db:"meal_type"`
	}

	const query = `
		SELECT recipe_id, meal_type
		FROM recipe_meal_types
		WHERE recipe_id = ANY($1::bigint[])
		ORDER BY recipe_id, meal_type
	`

	if err := r.db.SelectContext(
		ctx,
		&rows,
		query,
		pq.Array(ids),
	); err != nil {
		return nil, fmt.Errorf("get recipe meal types: %w", err)
	}

	for _, row := range rows {
		result[row.RecipeID] = append(
			result[row.RecipeID],
			row.MealType,
		)
	}

	return result, nil
}

func (r *MenuRepository) Create(
	ctx context.Context,
	userID int64,
	items []domain.MenuItem,
) (*domain.Menu, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("create menu: empty items")
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin menu transaction: %w", err)
	}
	defer tx.Rollback()

	menu := &domain.Menu{
		UserID:         userID,
		RequestedCount: len(items),
		Status:         "generated",
		Items:          make([]domain.MenuItem, 0, len(items)),
	}

	const insertMenu = `
		INSERT INTO menus (user_id, requested_count, status)
		VALUES ($1, $2, 'generated')
		RETURNING id, created_at
	`

	err = tx.QueryRowxContext(
		ctx,
		insertMenu,
		userID,
		len(items),
	).Scan(&menu.ID, &menu.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("insert menu: %w", err)
	}

	const insertItem = `
 INSERT INTO menu_items (menu_id,recipe_id,position,servings,inventory_coverage,recipe_revision)
 SELECT $1,r.id,$3,$4,$5,r.revision FROM recipes r
 WHERE r.id=$2 AND r.review_status='approved' AND r.revision=$7
 AND recipe_allowed(r.id,r.revision,$6)
 RETURNING id`

	for i, item := range items {
		item.Position = i + 1

		err := tx.QueryRowxContext(
			ctx,
			insertItem,
			menu.ID,
			item.RecipeID,
			item.Position,
			item.Servings,
			item.InventoryCoverage,
			userID, item.Revision,
		).Scan(&item.ID)

		if err != nil {
			if err == sql.ErrNoRows {
				return nil, ErrMenuRequiresRegeneration
			}

			return nil, fmt.Errorf(
				"insert menu item: %w",
				err,
			)
		}

		menu.Items = append(menu.Items, item)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit menu: %w", err)
	}

	return menu, nil
}

func (r *MenuRepository) GetByID(
	ctx context.Context,
	userID, menuID int64,
) (*domain.Menu, error) {
	var menu domain.Menu

	const getMenu = `
		SELECT
			id,
			user_id,
			requested_count,
			status,
			created_at,
 (SELECT sl.id FROM shopping_lists sl WHERE sl.menu_id=menus.id AND sl.user_id=menus.user_id) AS shopping_list_id
		FROM menus
		WHERE id = $1
		  AND user_id = $2
	`

	if err := r.db.GetContext(
		ctx,
		&menu,
		getMenu,
		menuID,
		userID,
	); err != nil {
		return nil, fmt.Errorf("find menu: %w", err)
	}

	menu.Items = make([]domain.MenuItem, 0)

	const getItems = `
		SELECT
			mi.id,
			mi.recipe_id,mi.recipe_revision,r.cooking_time_minutes AS cooking_time,
			r.title,
			mi.position,
			mi.servings,
			mi.inventory_coverage
		FROM menu_items mi
		JOIN recipes r
			ON r.id = mi.recipe_id
		WHERE mi.menu_id = $1 AND r.review_status='approved' AND r.revision=mi.recipe_revision AND recipe_allowed(r.id,r.revision,$2)
		ORDER BY mi.position
	`

	if err := r.db.SelectContext(
		ctx,
		&menu.Items,
		getItems,
		menuID, userID,
	); err != nil {
		return nil, fmt.Errorf("load menu items: %w", err)
	}

	// A stale or inaccessible dish invalidates the entire saved menu.
	if len(menu.Items) != menu.RequestedCount {
		return nil, ErrMenuRequiresRegeneration
	}
	return &menu, nil
}
