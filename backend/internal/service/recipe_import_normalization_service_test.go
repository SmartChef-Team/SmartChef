package service

import "testing"

func TestNormalizeMeasure(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		quantity string
		unit     string
		ok       bool
	}{
		{
			name:     "grams",
			input:    "250 g",
			quantity: "250.000",
			unit:     "g",
			ok:       true,
		},
		{
			name:     "kilograms",
			input:    "0.5 kg",
			quantity: "500.000",
			unit:     "g",
			ok:       true,
		},
		{
			name:     "fraction",
			input:    "1/2 kg",
			quantity: "500.000",
			unit:     "g",
			ok:       true,
		},
		{
			name:     "mixed fraction",
			input:    "1 1/2 l",
			quantity: "1500.000",
			unit:     "ml",
			ok:       true,
		},
		{
			name:     "milliliters",
			input:    "250 ml",
			quantity: "250.000",
			unit:     "ml",
			ok:       true,
		},
		{
			name:     "pieces",
			input:    "3 pieces",
			quantity: "3.000",
			unit:     "pcs",
			ok:       true,
		},
		{
			name:  "spoons",
			input: "2 tbsp",
			ok:    false,
		},
		{
			name:  "cups",
			input: "1 cup",
			ok:    false,
		},
		{
			name:  "taste",
			input: "To taste",
			ok:    false,
		},
		{
			name:  "zero",
			input: "0 g",
			ok:    false,
		},
		{
			name:  "invalid fraction",
			input: "1/0 kg",
			ok:    false,
		},
		{
			name:  "fractional piece",
			input: "1/2 pcs",
			ok:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quantity, unit, ok := normalizeMeasure(tt.input)

			if ok != tt.ok {
				t.Fatalf(
					"expected ok=%v, got %v",
					tt.ok,
					ok,
				)
			}

			if quantity != tt.quantity || unit != tt.unit {
				t.Fatalf(
					"expected %q %q, got %q %q",
					tt.quantity,
					tt.unit,
					quantity,
					unit,
				)
			}
		})
	}
}
