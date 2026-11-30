package service

import (
	"testing"

	"smartchef/internal/domain"
)

func TestAttachMenuSteps(t *testing.T) {
	recipes := []domain.Recipe{
		{
			ID:    101,
			Title: "Яблочные дольки",
		},
		{
			ID:    102,
			Title: "Огуречная нарезка",
		},
	}

	steps := map[int64][]domain.Step{
		101: {
			{
				Number: 1,
				Text:   "Вымыть яблоко",
			},
			{
				Number: 2,
				Text:   "Нарезать дольками",
			},
		},
		102: {
			{
				Number: 1,
				Text:   "Нарезать огурец",
			},
		},
	}

	attachMenuSteps(recipes, steps)

	if len(recipes[0].Instructions) != 2 {
		t.Fatalf(
			"expected 2 steps for apple recipe, got %d",
			len(recipes[0].Instructions),
		)
	}

	if recipes[0].Instructions[1].Number != 2 {
		t.Errorf(
			"incorrect apple step number: %d",
			recipes[0].Instructions[1].Number,
		)
	}

	if recipes[0].Instructions[1].Text != "Нарезать дольками" {
		t.Errorf(
			"incorrect apple instruction: %s",
			recipes[0].Instructions[1].Text,
		)
	}

	if len(recipes[1].Instructions) != 1 {
		t.Fatalf(
			"expected 1 step for cucumber recipe, got %d",
			len(recipes[1].Instructions),
		)
	}

	if recipes[1].Instructions[0].Text != "Нарезать огурец" {
		t.Errorf(
			"incorrect cucumber instruction: %s",
			recipes[1].Instructions[0].Text,
		)
	}
}

func TestAttachMenuStepsLeavesMissingStepsEmpty(t *testing.T) {
	recipes := []domain.Recipe{
		{
			ID:    103,
			Title: "Рецепт без инструкции",
		},
	}

	attachMenuSteps(recipes, nil)

	if len(recipes[0].Instructions) != 0 {
		t.Fatalf(
			"expected empty instructions, got %+v",
			recipes[0].Instructions,
		)
	}
}
