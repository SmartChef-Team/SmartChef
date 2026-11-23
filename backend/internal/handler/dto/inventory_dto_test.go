package dto

import (
	"encoding/json"
	"testing"
	"time"
)

func TestUpdateInventoryRequestExpirationPresence(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantPresent bool
		wantValue   bool
	}{
		{
			name: "omitted",
			body: `{}`,
		},
		{
			name:        "null clears value",
			body:        `{"expiration_date":null}`,
			wantPresent: true,
		},
		{
			name:        "timestamp sets value",
			body:        `{"expiration_date":"2026-11-25T10:30:00Z"}`,
			wantPresent: true,
			wantValue:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var request UpdateInventoryRequest
			if err := json.Unmarshal([]byte(test.body), &request); err != nil {
				t.Fatalf("unmarshal request: %v", err)
			}

			if request.ExpirationDate.Present != test.wantPresent {
				t.Fatalf(
					"Present = %v, want %v",
					request.ExpirationDate.Present,
					test.wantPresent,
				)
			}

			if gotValue := request.ExpirationDate.Value != nil; gotValue != test.wantValue {
				t.Fatalf("Value present = %v, want %v", gotValue, test.wantValue)
			}
			if test.wantValue {
				want, _ := time.Parse(time.RFC3339, "2026-11-25T10:30:00Z")
				if !request.ExpirationDate.Value.Equal(want) {
					t.Fatalf("Value = %v, want %v", *request.ExpirationDate.Value, want)
				}
			}
		})
	}
}
