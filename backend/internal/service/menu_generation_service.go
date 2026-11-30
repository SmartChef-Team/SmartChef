package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/repository"
)

const menuRecipePageSize = 100
const maxMenuCatalogRecipes = 500

type MenuRecipeCatalog interface {
	GetAll(
		ctx context.Context,
		limit int,
		offset int,
	) ([]domain.Recipe, error)
}

type GenerateMenuInput struct {
	DishCount         int
	MaxCookingMinutes int
	PreferInventory   bool
	MealTypes         []string
}

type MenuGenerationService struct {
	recipes  MenuRecipeCatalog
	menus    *repository.MenuRepository
	selector *RecipeSelectionService
}

func NewMenuGenerationService(
	recipes MenuRecipeCatalog,
	menus *repository.MenuRepository,
	selector *RecipeSelectionService,
) *MenuGenerationService {
	return &MenuGenerationService{
		recipes:  recipes,
		menus:    menus,
		selector: selector,
	}
}

func (s *MenuGenerationService) Generate(
	ctx context.Context,
	userID int64,
	input GenerateMenuInput,
) (*domain.Menu, error) {
	if userID <= 0 ||
		input.DishCount < 1 ||
		input.DishCount > 10 ||
		input.MaxCookingMinutes < 1 {
		return nil, ErrInvalidMenuSelection
	}

	// Получаем семейный профиль, ограничения
	// и доступные продукты пользователя.
	profile, err := s.menus.LoadUserContext(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load menu context: %w", err)
	}

	if profile.FamilySize <= 0 {
		return nil, fmt.Errorf(
			"invalid family size: %w",
			ErrInvalidMenuSelection,
		)
	}

	// Получаем опубликованные рецепты постранично.
	// Для MVP ограничиваем каталог 500 рецептами.
	allRecipes := make([]domain.Recipe, 0)

	for offset := 0; offset < maxMenuCatalogRecipes; offset += menuRecipePageSize {
		page, err := s.recipes.GetAll(
			ctx,
			menuRecipePageSize,
			offset,
		)
		if err != nil {
			return nil, fmt.Errorf("load recipe page: %w", err)
		}

		allRecipes = append(allRecipes, page...)

		if len(page) < menuRecipePageSize {
			break
		}
	}

	// Не игнорируем остальные рецепты молча.
	if len(allRecipes) == maxMenuCatalogRecipes {
		page, err := s.recipes.GetAll(
			ctx,
			1,
			maxMenuCatalogRecipes,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"check recipe catalog limit: %w",
				err,
			)
		}

		if len(page) != 0 {
			return nil, errors.New(
				"recipe catalog exceeds MVP selection limit",
			)
		}
	}

	// Получаем ID всех кандидатов.
	ids := make([]int64, 0, len(allRecipes))

	for _, recipe := range allRecipes {
		ids = append(ids, recipe.ID)
	}

	// Проверяем совместимость каждого рецепта
	// со всеми ограничениями пользователя.
	allowedIDs, err := s.menus.GetCompatibleRecipeIDs(
		ctx,
		userID,
		ids,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"check recipe restrictions: %w",
			err,
		)
	}

	// Оставляем только разрешённые рецепты.
	compatibleRecipes := make(
		[]domain.Recipe,
		0,
		len(allRecipes),
	)

	for _, recipe := range allRecipes {
		if allowedIDs[recipe.ID] {
			compatibleRecipes = append(
				compatibleRecipes,
				recipe,
			)
		}
	}

	// Если у пользователя есть ограничения,
	// но ни один рецепт не прошёл проверку,
	// сообщаем о необходимости подтверждения.
	if profile.RestrictionsCount > 0 &&
		len(compatibleRecipes) == 0 {
		return nil, ErrUnverifiedMenuRestrictions
	}

	allRecipes = compatibleRecipes

	// Обновляем список ID после фильтрации.
	ids = make([]int64, 0, len(allRecipes))

	for _, recipe := range allRecipes {
		ids = append(ids, recipe.ID)
	}

	// The list endpoint may return only recipe metadata. Always load
	// compositions explicitly: inventory coverage needs ingredient IDs,
	// quantities, and units for every candidate.
	ingredientsByRecipe, err := s.menus.GetRecipeIngredients(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load menu recipe ingredients: %w", err)
	}
	if err := attachMenuIngredients(allRecipes, ingredientsByRecipe); err != nil {
		return nil, err
	}

	mealTypes, err := s.menus.GetMealTypes(ctx, ids)
	if err != nil {
		return nil, err
	}

	// Загружаем шаги приготовления из PostgreSQL.
	stepsByRecipe, err := s.menus.GetRecipeSteps(ctx, ids)

	if err != nil {
		return nil, fmt.Errorf(
			"load menu recipe steps: %w",
			err,
		)
	}

	// Присоединяем инструкции к рецептам.
	attachMenuSteps(
		allRecipes,
		stepsByRecipe,
	)

	candidates := make(
		[]RecipeCandidate,
		0,
		len(allRecipes),
	)

	for _, recipe := range allRecipes {
		candidates = append(candidates, RecipeCandidate{
			Recipe:    recipe,
			MealTypes: mealTypes[recipe.ID],
		})
	}

	// Переводим продукты холодильника в формат
	// существующего RecipeSelectionService.
	inventory := make(
		[]IngredientStock,
		0,
		len(profile.Inventory),
	)

	for _, item := range profile.Inventory {
		inventory = append(inventory, IngredientStock{
			IngredientID:   item.IngredientID,
			Quantity:       item.Quantity,
			Unit:           item.Unit,
			ExpirationDate: item.ExpirationDate,
		})
	}

	// Запускаем уже протестированный алгоритм.
	selected, err := s.selector.Select(
		MenuSelectionRequest{
			DishCount:                 input.DishCount,
			Servings:                  profile.FamilySize,
			MaxCookingMinutes:         input.MaxCookingMinutes,
			PreferInventory:           input.PreferInventory,
			MealTypes:                 input.MealTypes,
			HasUnverifiedRestrictions: false,
		},
		candidates,
		inventory,
		time.Now(),
	)

	if err != nil {
		return nil, err
	}

	// Подготавливаем блюда к сохранению.
	items := make([]domain.MenuItem, 0, len(selected))

	for _, item := range selected {
		items = append(items, domain.MenuItem{
			RecipeID:          item.RecipeID,
			Title:             item.Title,
			Servings:          item.Servings,
			InventoryCoverage: item.InventoryCoverage,
		})
	}

	// Сохраняем всё меню одной транзакцией.
	return s.menus.Create(ctx, userID, items)
}

func (s *MenuGenerationService) GetByID(
	ctx context.Context,
	userID, menuID int64,
) (*domain.Menu, error) {
	return s.menus.GetByID(ctx, userID, menuID)
}

func attachMenuIngredients(
	recipes []domain.Recipe,
	byRecipe map[int64][]domain.RecipeIngredientDetail,
) error {
	for i := range recipes {
		composition := byRecipe[recipes[i].ID]
		if len(composition) == 0 {
			return fmt.Errorf("recipe %d has no ingredient composition", recipes[i].ID)
		}
		recipes[i].Ingredients = composition
	}
	return nil
}
