package service

import (
	"context"
	"time"

	"smartchef/internal/repository"
)

type ShoppingListGenerationService struct {
	prices     PriceProvider
	repo       *repository.ShoppingListRepository
	calculator *ShoppingListService
}

func NewShoppingListGenerationService(
	repo *repository.ShoppingListRepository, prices PriceProvider,
) *ShoppingListGenerationService {

	return &ShoppingListGenerationService{
		repo: repo, prices: prices,
		calculator: NewShoppingListService(),
	}
}

// Generate создаёт список покупок для меню
// авторизованного пользователя.
func (s *ShoppingListGenerationService) Generate(
	ctx context.Context,
	userID, menuID int64,
) (*repository.ShoppingListRecord, error) {

	// 1. Загружаем данные из PostgreSQL.
	source, err := s.repo.LoadSource(
		ctx,
		userID,
		menuID,
	)

	if err != nil {
		return nil, err
	}

	// 2. Преобразуем холодильник в формат
	// существующего ShoppingListService.
	stock := make(
		[]IngredientStock,
		0,
		len(source.Inventory),
	)

	for _, item := range source.Inventory {
		stock = append(
			stock,
			IngredientStock{
				IngredientID:   item.IngredientID,
				Quantity:       item.Quantity,
				Unit:           item.Unit,
				ExpirationDate: item.ExpirationDate,
			},
		)
	}

	// 3. Вычисляем недостающие количества.
	lines, err := s.calculator.Calculate(
		source.MenuItems,
		source.Recipes,
		stock,
		time.Now(),
	)

	if err != nil {
		return nil, err
	}

	// 4. Формируем позиции для сохранения.
	needed := make(
		[]repository.ShoppingItemInput,
		0,
		len(lines),
	)

	for _, line := range lines {
		if line.ToBuyQuantity <= 0 {
			continue
		}

		needed = append(
			needed,
			repository.ShoppingItemInput{
				IngredientID: line.IngredientID,
				Unit:         line.Unit,
				Required:     line.RequiredQuantity,
				Available:    line.AvailableQuantity,
				ToBuy:        line.ToBuyQuantity,
			},
		)
	}

	// 5. Сохраняем список одной транзакцией.
	// Пустой список означает, что всё уже есть.
	list, err := s.repo.Create(
		ctx,
		userID,
		menuID,
		needed,
	)
	if err != nil {
		return nil, err
	}
	return s.priceList(ctx, list)
}

// GetByID возвращает сохранённый список покупок.
func (s *ShoppingListGenerationService) GetByID(
	ctx context.Context,
	userID, listID int64,
) (*repository.ShoppingListRecord, error) {

	return s.repo.GetByID(
		ctx,
		userID,
		listID,
	)
}
