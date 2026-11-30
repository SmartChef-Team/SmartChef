package service

import (
	"context"
	"fmt"

	"smartchef/internal/repository"
)

type IngredientMappingService struct {
	repo *repository.IngredientMappingRepository
}

func NewIngredientMappingService(
	repo *repository.IngredientMappingRepository,
) *IngredientMappingService {
	return &IngredientMappingService{repo: repo}
}

type IngredientMappingOutcome struct {
	SourceName   string
	RussianName  string
	Status       string
	IngredientID int64
	Error        string
}

type IngredientMappingSummary struct {
	Total   int
	Applied int
	Created int
	Failed  int
	Items   []IngredientMappingOutcome
}

// Process поддерживает два режима:
//
// apply=false: только предварительный просмотр.
// apply=true:  сохранение подтверждённых соответствий.
func (s *IngredientMappingService) Process(
	ctx context.Context,
	limit int,
	apply bool,
) (*IngredientMappingSummary, error) {
	if limit < 1 || limit > 500 {
		return nil, fmt.Errorf("invalid mapping limit")
	}

	candidates, err := s.repo.ListReviewed(ctx, limit)
	if err != nil {
		return nil, err
	}

	summary := &IngredientMappingSummary{
		Total: len(candidates),
		Items: make(
			[]IngredientMappingOutcome,
			0,
			len(candidates),
		),
	}

	for _, candidate := range candidates {
		outcome := IngredientMappingOutcome{
			SourceName:  candidate.SourceName,
			RussianName: candidate.SuggestedName.String,
		}

		if !apply {
			if candidate.TargetID.Valid {
				outcome.Status = "preview: existing"
				outcome.IngredientID = candidate.TargetID.Int64
			} else {
				outcome.Status = "preview: new"
			}

			summary.Items = append(summary.Items, outcome)
			continue
		}

		result, err := s.repo.ApplyOne(
			ctx,
			candidate.Provider,
			candidate.SourceName,
		)

		if err != nil {
			if ctx.Err() != nil {
				return summary, ctx.Err()
			}

			summary.Failed++
			outcome.Status = "failed"
			outcome.Error = err.Error()

			summary.Items = append(
				summary.Items,
				outcome,
			)

			continue
		}

		summary.Applied++

		if result.Status == "created" {
			summary.Created++
		}

		outcome.Status = result.Status
		outcome.IngredientID = result.IngredientID

		summary.Items = append(
			summary.Items,
			outcome,
		)
	}

	return summary, nil
}
