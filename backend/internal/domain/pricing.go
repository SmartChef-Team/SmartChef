package domain

import "time"

type Offer struct {
	ProductID    int64   `json:"product_id"`
	Name         string  `json:"name"`
	Unit         string  `json:"unit"`
	Quantity     float64 `json:"quantity"`
	UnitKopecks  int64   `json:"unit_kopecks"`
	TotalKopecks int64   `json:"total_kopecks"`
}

type Pricing struct {
	Source    string          `json:"source"`
	Status    string          `json:"status"`
	CheckedAt time.Time       `json:"checked_at"`
	Offers    map[int64]Offer `json:"offers"` // by ingredient_id
	Subtotal  int64           `json:"subtotal_kopecks"`
}
