package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"

	"smartchef/internal/repository"
)

type RecipeImportNormalizationService struct {
	repo *repository.RecipeImportRepository
}

func NewRecipeImportNormalizationService(
	repo *repository.RecipeImportRepository,
) *RecipeImportNormalizationService {
	return &RecipeImportNormalizationService{
		repo: repo,
	}
}

type NormalizationSummary struct {
	Recipes           int
	Ingredients       int
	Matched           int
	UnknownIngredient int
	UnknownMeasure    int
	UnitMismatch      int
	ReadyForReview    int
}

type matchedIngredient struct {
	ID       int64
	BaseUnit string
}

func normalizeIngredientName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func (s *RecipeImportNormalizationService) Prepare(
	ctx context.Context,
	limit int,
	importID int64,
) (*NormalizationSummary, error) {
	if limit < 1 || limit > 200 || importID < 0 {
		return nil, errors.New("invalid normalization parameters")
	}

	const provider = "themealdb"

	imports, err := s.repo.GetPendingImports(
		ctx,
		provider,
		limit,
		importID,
	)
	if err != nil {
		return nil, err
	}

	if len(imports) == 0 {
		return nil, errors.New(
			"no pending recipe imports found",
		)
	}

	catalog, err := s.repo.GetIngredientCatalog(ctx)
	if err != nil {
		return nil, err
	}

	aliases, err := s.repo.GetImportAliases(ctx, provider)
	if err != nil {
		return nil, err
	}

	// Создаём словарь точных названий.
	// Если названия в каталоге повторяются,
	// не выбираем произвольный ingredient_id.
	known := make(map[string]matchedIngredient)
	ambiguous := make(map[string]bool)

	for _, item := range catalog {
		name := normalizeIngredientName(item.Name)

		if name == "" {
			continue
		}

		if _, exists := known[name]; exists {
			ambiguous[name] = true
		}

		known[name] = matchedIngredient{
			ID:       item.ID,
			BaseUnit: item.BaseUnit,
		}
	}

	for name := range ambiguous {
		delete(known, name)
	}

	// Подтверждённые алиасы имеют приоритет.
	for _, alias := range aliases {
		name := normalizeIngredientName(alias.SourceName)

		known[name] = matchedIngredient{
			ID:       alias.IngredientID,
			BaseUnit: alias.BaseUnit,
		}
	}

	summary := &NormalizationSummary{}

	for _, imported := range imports {
		var payload struct {
			Ingredients []struct {
				Name    string `json:"name"`
				Measure string `json:"measure"`
			} `json:"ingredients"`
		}

		if err := json.Unmarshal(
			imported.Payload,
			&payload,
		); err != nil {
			return nil, fmt.Errorf(
				"decode import %d: %w",
				imported.ID,
				err,
			)
		}

		if len(payload.Ingredients) == 0 ||
			len(payload.Ingredients) > 20 {
			return nil, fmt.Errorf(
				"import %d has invalid ingredient count",
				imported.ID,
			)
		}

		summary.Recipes++

		for index, item := range payload.Ingredients {
			name := strings.TrimSpace(item.Name)
			measure := strings.TrimSpace(item.Measure)

			if name == "" {
				continue
			}

			summary.Ingredients++

			draft := repository.RecipeIngredientDraft{
				ImportID:      imported.ID,
				Position:      index + 1,
				SourceName:    name,
				SourceMeasure: measure,
			}

			match, found := known[normalizeIngredientName(name)]

			if found {
				id := match.ID
				draft.IngredientID = &id
				summary.Matched++
			} else {
				summary.UnknownIngredient++
			}

			quantity, unit, parsed := normalizeMeasure(measure)

			if !parsed {
				summary.UnknownMeasure++
			} else {
				// Если ингредиент найден, предлагаем
				// количество только при совпадении
				// с его базовой единицей.
				if found && match.BaseUnit != unit {
					summary.UnitMismatch++
				} else {
					draft.Quantity = &quantity
					draft.Unit = &unit
				}
			}

			if draft.IngredientID != nil &&
				draft.Quantity != nil &&
				draft.Unit != nil {
				summary.ReadyForReview++
			}

			if err := s.repo.SaveIngredientDraft(
				ctx,
				draft,
			); err != nil {
				return nil, err
			}
		}
	}

	return summary, nil
}

var measurePattern = regexp.MustCompile(
	`(?i)^\s*([0-9]+[ ]+[0-9]+/[0-9]+|[0-9]+/[0-9]+|[0-9]+(?:[.,][0-9]+)?)\s*(kg|g|ml|l|pcs?|pieces?)\.?\s*$`,
)

// normalizeMeasure преобразует только однозначные меры.
//
// Например:
// 250 g  -> 250.000 g
// 0.5 kg -> 500.000 g
// 1 l    -> 1000.000 ml
//
// Ложки, стаканы и меры "по вкусу"
// намеренно остаются непроверенными.
func normalizeMeasure(
	measure string,
) (string, string, bool) {
	matches := measurePattern.FindStringSubmatch(measure)

	if matches == nil {
		return "", "", false
	}

	numberText := strings.ReplaceAll(
		strings.TrimSpace(matches[1]),
		",",
		".",
	)

	amount := new(big.Rat)

	parts := strings.Fields(numberText)

	if len(parts) == 2 {
		whole := new(big.Rat)
		fraction := new(big.Rat)

		if _, ok := whole.SetString(parts[0]); !ok {
			return "", "", false
		}

		if _, ok := fraction.SetString(parts[1]); !ok {
			return "", "", false
		}

		amount.Add(whole, fraction)
	} else {
		if _, ok := amount.SetString(numberText); !ok {
			return "", "", false
		}
	}

	unit := strings.ToLower(matches[2])

	switch unit {
	case "kg":
		amount.Mul(amount, big.NewRat(1000, 1))
		unit = "g"

	case "l":
		amount.Mul(amount, big.NewRat(1000, 1))
		unit = "ml"

	case "pc", "pcs", "piece", "pieces":
		unit = "pcs"

	case "g", "ml":
		// Уже нормализовано.

	default:
		return "", "", false
	}

	if amount.Sign() <= 0 {
		return "", "", false
	}

	if unit == "pcs" && !amount.IsInt() {
		return "", "", false
	}

	// Защищаем диапазон NUMERIC(12,3)
	// и не округляем очень маленькие количества в ноль.
	if amount.Cmp(big.NewRat(1, 1000)) < 0 ||
		amount.Cmp(big.NewRat(999999999, 1)) > 0 {
		return "", "", false
	}

	return amount.FloatString(3), unit, true
}
