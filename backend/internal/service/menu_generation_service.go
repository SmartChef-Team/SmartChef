package service

import (
	"context"
	"fmt"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/repository"
)

const menuRecipePageSize = 100

type MenuRecipeCatalog interface {
	MenuPage(ctx context.Context, userID, after int64, limit int) ([]domain.Recipe, error)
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

	candidates := []RecipeCandidate{}
	var after int64
	for {
		page, err := s.recipes.MenuPage(ctx, userID, after, menuRecipePageSize)
		if err != nil {
			return nil, fmt.Errorf("read menu candidates: %w", err)
		}
		if len(page) == 0 {
			break
		}
		ids := make([]int64, 0, len(page))
		for _, recipe := range page {
			ids = append(ids, recipe.ID)
		}
		ingredients, err := s.menus.GetRecipeIngredients(ctx, ids)
		if err != nil {
			return nil, err
		}
		if err = attachMenuIngredients(page, ingredients); err != nil {
			return nil, repository.ErrMenuRequiresRegeneration
		}
		steps, err := s.menus.GetRecipeSteps(ctx, ids)
		if err != nil {
			return nil, err
		}
		attachMenuSteps(page, steps)
		types, err := s.menus.GetMealTypes(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, recipe := range page {
			candidates = append(candidates, RecipeCandidate{Recipe: recipe, MealTypes: types[recipe.ID]})
		}
		if len(page) < menuRecipePageSize {
			break
		}
		after = page[len(page)-1].ID
	}
	if profile.RestrictionsCount > 0 && len(candidates) == 0 {
		return nil, ErrUnverifiedMenuRestrictions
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
			DishCount:         input.DishCount,
			Servings:          profile.FamilySize,
			MaxCookingMinutes: input.MaxCookingMinutes,
			PreferInventory:   input.PreferInventory,
			MealTypes:         input.MealTypes,
			Favorites:         profile.Favorites,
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
			Revision:          item.Revision,
			CookingTime:       item.CookingTimeMinutes,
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

func (s *MenuGenerationService) Latest(ctx context.Context, userID int64) (*domain.Menu, error) {
	return s.menus.Latest(ctx, userID)
}
