package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"smartchef/internal/domain"

	"github.com/jmoiron/sqlx"
	"github.com/jmoiron/sqlx/types"
	"github.com/lib/pq"
)

var (
	ErrShoppingMenuNotFound = errors.New(
		"menu not found",
	)

	ErrShoppingListNotFound = errors.New(
		"shopping list not found",
	)

	ErrShoppingListAlreadyExists = errors.New(
		"shopping list for this menu already exists",
	)
)

type ShoppingInventoryItem struct {
	IngredientID   int64      `db:"ingredient_id"`
	Quantity       float64    `db:"quantity"`
	Unit           string     `db:"unit"`
	ExpirationDate *time.Time `db:"expiration_date"`
}

type ShoppingCalculationSource struct {
	MenuItems []domain.MenuItem
	Recipes   map[int64]domain.Recipe
	Inventory []ShoppingInventoryItem
}

type ShoppingItemInput struct {
	IngredientID int64
	Unit         string
	Required     float64
	Available    float64
	ToBuy        float64
}

type ShoppingListItemRecord struct {
	ID           int64   `db:"id" json:"id"`
	IngredientID int64   `db:"ingredient_id" json:"ingredient_id"`
	Name         string  `db:"name" json:"name"`
	Unit         string  `db:"unit" json:"unit"`
	Required     float64 `db:"required_quantity" json:"required_quantity"`
	Available    float64 `db:"available_quantity" json:"available_quantity"`
	ToBuy        float64 `db:"quantity_to_buy" json:"quantity_to_buy"`
	IsBought     bool    `db:"is_bought" json:"is_bought"`
}

type ShoppingListRecord struct {
	Pricing   types.JSONText           `json:"pricing" db:"pricing"`
	ID        int64                    `db:"id" json:"id"`
	UserID    int64                    `db:"user_id" json:"user_id"`
	MenuID    int64                    `db:"menu_id" json:"menu_id"`
	Status    string                   `db:"status" json:"status"`
	CreatedAt time.Time                `db:"created_at" json:"created_at"`
	Items     []ShoppingListItemRecord `db:"-" json:"items"`
}

type ShoppingListRepository struct {
	db    *sqlx.DB
	menus *MenuRepository
}

func NewShoppingListRepository(
	db *sqlx.DB,
) *ShoppingListRepository {
	return &ShoppingListRepository{
		db:    db,
		menus: NewMenuRepository(db),
	}
}

// LoadSource загружает данные для расчёта покупок.
// Доступ к меню проверяется по user_id.
func (r *ShoppingListRepository) LoadSource(
	ctx context.Context,
	userID, menuID int64,
) (*ShoppingCalculationSource, error) {

	if userID <= 0 || menuID <= 0 {
		return nil, ErrShoppingMenuNotFound
	}

	// Используем уже существующую проверку
	// владельца меню и пищевых ограничений.
	menu, err := r.menus.GetByID(
		ctx,
		userID,
		menuID,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrShoppingMenuNotFound
		}

		return nil, fmt.Errorf(
			"get source menu: %w",
			err,
		)
	}

	if len(menu.Items) == 0 {
		return nil, errors.New("menu has no items")
	}

	ids := make([]int64, 0, len(menu.Items))

	result := &ShoppingCalculationSource{
		MenuItems: menu.Items,
		Recipes: make(
			map[int64]domain.Recipe,
			len(menu.Items),
		),
		Inventory: make([]ShoppingInventoryItem, 0),
	}

	// Собираем ID рецептов.
	for _, item := range menu.Items {
		if item.Servings <= 0 || item.RecipeID <= 0 {
			return nil, errors.New("invalid menu item")
		}

		if _, exists := result.Recipes[item.RecipeID]; !exists {
			result.Recipes[item.RecipeID] = domain.Recipe{
				ID: item.RecipeID,
			}

			ids = append(ids, item.RecipeID)
		}
	}

	// Загружаем базовое количество порций.
	var recipeRows []struct {
		ID           int64  `db:"id"`
		BasePortions int    `db:"base_portions"`
		ReviewStatus string `db:"review_status"`
	}

	err = r.db.SelectContext(
		ctx,
		&recipeRows,
		`
			SELECT id, base_portions, review_status
			FROM recipes
			WHERE id = ANY($1::bigint[])
		`,
		pq.Array(ids),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"load source recipes: %w",
			err,
		)
	}

	if len(recipeRows) != len(ids) {
		return nil, errors.New(
			"menu contains missing recipes",
		)
	}

	for _, row := range recipeRows {
		if row.ReviewStatus != "approved" ||
			row.BasePortions <= 0 {
			return nil, errors.New(
				"menu contains unavailable recipe",
			)
		}

		recipe := result.Recipes[row.ID]
		recipe.BasePortions = row.BasePortions

		result.Recipes[row.ID] = recipe
	}

	// Загружаем ингредиенты всех рецептов.
	var ingredientRows []struct {
		RecipeID     int64   `db:"recipe_id"`
		IngredientID int64   `db:"ingredient_id"`
		Name         string  `db:"name"`
		Quantity     float64 `db:"quantity"`
		Unit         string  `db:"unit"`
		BaseUnit     string  `db:"base_unit"`
	}

	err = r.db.SelectContext(
		ctx,
		&ingredientRows,
		`
			SELECT
				ri.recipe_id,
				ri.ingredient_id,
				i.name,
				ri.quantity::double precision
					AS quantity,
				ri.unit,
				i.base_unit
			FROM recipe_ingredients ri
			JOIN ingredients i
				ON i.id = ri.ingredient_id
			WHERE ri.recipe_id = ANY($1::bigint[])
			ORDER BY ri.recipe_id, ri.id
		`,
		pq.Array(ids),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"load recipe ingredients: %w",
			err,
		)
	}

	for _, row := range ingredientRows {
		// Для MVP допускаем только совпадение
		// с базовой единицей ингредиента.
		if row.Unit != row.BaseUnit {
			return nil, fmt.Errorf(
				"ingredient %d: recipe unit %q differs from base unit %q",
				row.IngredientID,
				row.Unit,
				row.BaseUnit,
			)
		}

		recipe := result.Recipes[row.RecipeID]

		recipe.Ingredients = append(
			recipe.Ingredients,
			domain.RecipeIngredientDetail{
				RecipeID:     row.RecipeID,
				IngredientID: row.IngredientID,
				Name:         row.Name,
				Quantity:     row.Quantity,
				Unit:         row.Unit,
			},
		)

		result.Recipes[row.RecipeID] = recipe
	}

	for _, recipe := range result.Recipes {
		if len(recipe.Ingredients) == 0 {
			return nil, fmt.Errorf(
				"recipe %d has no ingredients",
				recipe.ID,
			)
		}
	}

	// Загружаем холодильник пользователя.
	// Просроченные партии отфильтрует
	// ShoppingListService при расчёте.
	err = r.db.SelectContext(
		ctx,
		&result.Inventory,
		`
			SELECT
				ingredient_id,
				quantity,
				unit,
				expiration_date
			FROM user_inventory
			WHERE user_id = $1
		`,
		userID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"load user inventory: %w",
			err,
		)
	}

	return result, nil
}

// Create сохраняет рассчитанный список покупок
// одной транзакцией.
func (r *ShoppingListRepository) Create(
	ctx context.Context,
	userID, menuID int64,
	items []ShoppingItemInput,
) (*ShoppingListRecord, error) {

	if userID <= 0 || menuID <= 0 {
		return nil, ErrShoppingMenuNotFound
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf(
			"begin shopping transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	var listID int64

	err = tx.QueryRowxContext(
		ctx,
		`
			INSERT INTO shopping_lists (
				user_id,
				menu_id,
				status
			)
			SELECT
				m.user_id,
				m.id,
				'draft'
			FROM menus m
			WHERE m.id = $1
			  AND m.user_id = $2
			RETURNING id
		`,
		menuID,
		userID,
	).Scan(&listID)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrShoppingMenuNotFound
	}

	if err != nil {
		var pgErr *pq.Error

		if errors.As(err, &pgErr) &&
			string(pgErr.Code) == "23505" {
			return nil, ErrShoppingListAlreadyExists
		}

		return nil, fmt.Errorf(
			"create shopping list: %w",
			err,
		)
	}

	// Сохраняем только недостающие продукты.
	for _, item := range items {
		if item.ToBuy <= 0 {
			continue
		}

		if item.IngredientID <= 0 ||
			item.Unit == "" ||
			item.Required <= 0 ||
			item.Available < 0 {
			return nil, errors.New(
				"invalid shopping list item",
			)
		}

		_, err := tx.ExecContext(
			ctx,
			`
				INSERT INTO shopping_list_items (
					shopping_list_id,
					ingredient_id,
					required_quantity,
					available_quantity,
					quantity_to_buy,
					unit
				)
				VALUES ($1, $2, $3, $4, $5, $6)
			`,
			listID,
			item.IngredientID,
			item.Required,
			item.Available,
			item.ToBuy,
			item.Unit,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"insert shopping item %d: %w",
				item.IngredientID,
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"commit shopping list: %w",
			err,
		)
	}

	return r.GetByID(ctx, userID, listID)
}

// GetByID возвращает только список владельца.
func (r *ShoppingListRepository) GetByID(
	ctx context.Context,
	userID, listID int64,
) (*ShoppingListRecord, error) {

	var result ShoppingListRecord

	err := r.db.GetContext(
		ctx,
		&result,
		`
			SELECT
				id,
				user_id,
				menu_id,
				status,
				created_at, COALESCE(pricing,'null'::jsonb) AS pricing
			FROM shopping_lists
			WHERE id = $1
			  AND user_id = $2
		`,
		listID,
		userID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrShoppingListNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find shopping list: %w",
			err,
		)
	}

	if _, err = r.menus.GetByID(ctx, userID, result.MenuID); err != nil {
		return nil, err
	}
	result.Items = make([]ShoppingListItemRecord, 0)

	err = r.db.SelectContext(
		ctx,
		&result.Items,
		`
			SELECT
				sli.id,
				sli.ingredient_id,
				i.name,
				sli.unit,
				sli.required_quantity::double precision
					AS required_quantity,
				sli.available_quantity::double precision
					AS available_quantity,
				sli.quantity_to_buy::double precision
					AS quantity_to_buy,
				sli.is_bought
			FROM shopping_list_items sli
			JOIN ingredients i
				ON i.id = sli.ingredient_id
			WHERE sli.shopping_list_id = $1
			ORDER BY i.name, sli.id
		`,
		listID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"load shopping items: %w",
			err,
		)
	}

	return &result, nil
}

func (r *ShoppingListRepository) SavePricing(ctx context.Context, userID, listID int64, pricing domain.Pricing) error {
	data, err := json.Marshal(pricing)
	if err != nil {
		return err
	}
	var updated int64
	err = r.db.QueryRowContext(ctx, `UPDATE shopping_lists SET pricing=$3::jsonb, updated_at=now()
 WHERE user_id=$1 AND id=$2 RETURNING id`, userID, listID, string(data)).Scan(&updated)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrShoppingListNotFound
	}
	return err
}
