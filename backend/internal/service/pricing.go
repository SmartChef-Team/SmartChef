package service

import (
	"context"
	"log"
	"sync"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/repository"
)

type PriceProvider interface {
	Quote(context.Context, string, string, float64) (*domain.Offer, error)
}

func (s *ShoppingListGenerationService) RefreshPrices(ctx context.Context, userID, id int64) (*repository.ShoppingListRecord, error) {
	list, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return s.priceList(ctx, list)
}

// The list is committed before the network call. Catalog downtime must never
// discard a menu or an ingredient. A plain GET reads the saved snapshot.
func (s *ShoppingListGenerationService) priceList(ctx context.Context, list *repository.ShoppingListRecord) (*repository.ShoppingListRecord, error) {
	snapshot := quoteItems(ctx, s.prices, list.Items)
	if err := s.repo.SavePricing(ctx, list.UserID, list.ID, snapshot); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, list.UserID, list.ID)
}

func quoteItems(parent context.Context, provider PriceProvider, items []repository.ShoppingListItemRecord) domain.Pricing {
	result := domain.Pricing{Source: "vkusvill", CheckedAt: time.Now().UTC(), Offers: make(map[int64]domain.Offer)}
	if len(items) == 0 {
		result.Status = "empty"
		return result
	}
	if provider == nil {
		result.Status = "disabled"
		return result
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	jobs := make(chan repository.ShoppingListItemRecord)
	for range min(3, len(items)) {
		wg.Go(func() {
			for item := range jobs {
				offer, err := provider.Quote(ctx, item.Name, item.Unit, item.ToBuy)
				mu.Lock()
				if err != nil {
					if firstErr == nil {
						firstErr = err
					}
				} else if offer != nil {
					result.Offers[item.IngredientID] = *offer
					result.Subtotal += offer.TotalKopecks
				}
				mu.Unlock()
			}
		})
	}
dispatch:
	for _, item := range items {
		select {
		case jobs <- item:
		case <-ctx.Done():
			break dispatch
		}
	}
	close(jobs)
	wg.Wait()
	if firstErr != nil {
		log.Printf("VkusVill price lookup: %v", firstErr)
	}
	switch {
	case len(result.Offers) == len(items):
		result.Status = "complete"
	case len(result.Offers) > 0:
		result.Status = "partial"
	case firstErr != nil || ctx.Err() != nil:
		result.Status = "unavailable"
	default:
		result.Status = "no_match"
	}
	return result
}
