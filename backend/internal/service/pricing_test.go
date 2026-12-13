package service

import (
	"context"
	"errors"
	"testing"

	"smartchef/internal/domain"
	"smartchef/internal/repository"
)

type catalogStub struct{}

func (catalogStub) Quote(_ context.Context, name, unit string, qty float64) (*domain.Offer, error) {
	switch name {
	case "ok":
		return &domain.Offer{TotalKopecks: 9275}, nil
	case "offline":
		return nil, errors.New("offline")
	}
	return nil, nil
}

func TestQuoteStatuses(t *testing.T) {
	items := []repository.ShoppingListItemRecord{
		{IngredientID: 1, Name: "ok"},
		{IngredientID: 2, Name: "missing"},
		{IngredientID: 3, Name: "offline"},
	}
	for _, tc := range []struct {
		provider PriceProvider
		items    []repository.ShoppingListItemRecord
		status   string
		total    int64
	}{
		{catalogStub{}, nil, "empty", 0},
		{nil, items, "disabled", 0},
		{catalogStub{}, items, "partial", 9275},
		{catalogStub{}, items[1:2], "no_match", 0},
		{catalogStub{}, items[2:], "unavailable", 0},
		{catalogStub{}, items[:1], "complete", 9275},
	} {
		got := quoteItems(context.Background(), tc.provider, tc.items)
		if got.Status != tc.status || got.Subtotal != tc.total {
			t.Errorf("expected %s (%d), got %+v", tc.status, tc.total, got)
		}
	}
}
