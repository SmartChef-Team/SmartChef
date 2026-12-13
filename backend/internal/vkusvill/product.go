package vkusvill

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"

	"smartchef/internal/domain"
)

type product struct {
	ID         json.Number
	Name, Unit string
	Price      struct{ Current json.Number }
	Weight     struct {
		Value json.Number
		Unit  string
	}
	Available *json.Number `json:"available_quantity"`
}

var alternatives = map[string][]string{
	"помидор":            {"томаты", "томат", "помидоры"},
	"огурец":             {"огурцы"},
	"яблоко":             {"яблоки"},
	"банан":              {"бананы"},
	"овсяные хлопья":     {"хлопья овсяные"},
	"гречка":             {"крупа гречневая", "гречневая крупа"},
	"йогурт натуральный": {"йогурт греческий натуральный"},
}

func normalize(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.ToLower(s), "ё", "е")), " ")
}

func matches(query, title string) bool {
	q := normalize(query)
	t := normalize(title)
	if q == "" {
		return false
	}
	// Avoid common prepared variants of fresh ingredients.
	for _, modifier := range []string{" с ", " со ", " маринован", " солен", " сушен", " вялен", " консервирован", " сгущен", " в сиропе", " в масле"} {
		if strings.Contains(t, modifier) && !strings.Contains(q, modifier) {
			return false
		}
	}
	for _, key := range append([]string{q}, alternatives[q]...) {
		if t == key || strings.HasPrefix(t, key+" ") || strings.HasPrefix(t, key+",") {
			return true
		}
	}
	return false
}

// Convert weights and volumes independently. Never infer milk volume from mass.
func measure(unit string) (string, float64) {
	switch normalize(strings.TrimSuffix(unit, ".")) {
	case "kg", "кг":
		return "g", 1000
	case "g", "г", "гр":
		return "g", 1
	case "l", "л":
		return "ml", 1000
	case "ml", "мл":
		return "ml", 1
	case "шт", "pcs", "pc", "piece":
		return "pcs", 1
	}
	return "", 0
}

var packSuffix = regexp.MustCompile(`(?i)([0-9]+(?:[.,][0-9]+)?)\s*(мл|л|г|кг|шт)\.?\s*$`)

func (p product) match(name, unit string, amount float64) *domain.Offer {
	id, err := p.ID.Int64()
	if err != nil || id < 1 || !matches(name, p.Name) {
		return nil
	}
	price, err := p.Price.Current.Float64()
	if err != nil || price < 0.01 || price > 1000000 || amount <= 0 {
		return nil
	}
	wanted, scale := measure(unit)
	sold, size := measure(p.Unit)
	if wanted == "" || sold == "" {
		return nil
	}
	if sold == "pcs" {
		pack, weightScale := measure(p.Weight.Unit)
		weight, _ := p.Weight.Value.Float64()
		if pack == wanted && weight > 0 {
			size = weight * weightScale
		} else if m := packSuffix.FindStringSubmatch(p.Name); m != nil {
			kind, k := measure(m[2])
			if kind != wanted {
				return nil
			}
			n, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
			size = n * k
		} else if wanted != "pcs" {
			return nil
		}
	} else if sold != wanted {
		return nil
	}
	if size <= 0 {
		return nil
	}
	qty := amount * scale / size
	if sold == "pcs" {
		qty = math.Ceil(qty - 1e-10)
	} else {
		qty = math.Ceil(qty*1000-1e-10) / 1000
	}
	if !(qty > 0 && qty <= 1e9) {
		return nil
	}
	if p.Available != nil {
		available, err := p.Available.Float64()
		if err != nil || available < qty {
			return nil
		}
	}
	cents := int64(math.Round(price * 100))
	// Quantity has at most three decimals. Use integer rounding for fractional kopecks.
	milli := int64(math.Round(qty * 1000))
	total := (milli/1000)*cents + ((milli%1000)*cents+500)/1000
	return &domain.Offer{ProductID: id, Name: p.Name, Unit: p.Unit, Quantity: qty, UnitKopecks: cents, TotalKopecks: total}
}
