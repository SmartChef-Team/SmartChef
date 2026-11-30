package handler

import "testing"

func TestParseShoppingListID(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  int64
		expectErr bool
	}{
		{
			name:     "valid id",
			input:    "12",
			expected: 12,
		},
		{
			name:      "zero id",
			input:     "0",
			expectErr: true,
		},
		{
			name:      "negative id",
			input:     "-5",
			expectErr: true,
		},
		{
			name:      "not a number",
			input:     "abc",
			expectErr: true,
		},
		{
			name:      "empty id",
			input:     "",
			expectErr: true,
		},
		{
			name:      "integer overflow",
			input:     "999999999999999999999999",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := parseShoppingListID(
				tt.input,
			)

			if tt.expectErr {
				if err == nil {
					t.Fatalf(
						"expected error for %q",
						tt.input,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf(
					"unexpected error: %v",
					err,
				)
			}

			if id != tt.expected {
				t.Fatalf(
					"expected %d, got %d",
					tt.expected,
					id,
				)
			}
		})
	}
}
