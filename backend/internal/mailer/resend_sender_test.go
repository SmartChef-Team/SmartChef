package mailer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResendSender(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost ||
				r.URL.Path != "/emails" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			}

			if r.Header.Get("Authorization") != "Bearer re_test" {
				t.Error("authorization header missing")
			}

			var req struct {
				From string   `json:"from"`
				To   []string `json:"to"`
				Text string   `json:"text"`
				HTML string   `json:"html"`
			}

			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode request: %v", err)
			}

			if len(req.To) != 1 ||
				req.To[0] != "user@example.com" {
				t.Error("incorrect recipient")
			}

			if !strings.Contains(req.Text, "001234") ||
				!strings.Contains(req.HTML, "001234") {
				t.Error("verification code missing from email")
			}

			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"id":"test-message-id"}`))
		}),
	)
	defer server.Close()

	sender, err := NewResendSender(
		"re_test",
		"SmartChef <onboarding@resend.dev>",
	)
	if err != nil {
		t.Fatal(err)
	}

	sender.endpoint = server.URL + "/emails"

	err = sender.SendVerificationCode(
		context.Background(),
		"user@example.com",
		"001234",
	)

	if err != nil {
		t.Fatal(err)
	}
}

func TestResendSenderProviderFailure(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}),
	)
	defer server.Close()

	sender, err := NewResendSender(
		"re_test",
		"SmartChef <onboarding@resend.dev>",
	)
	if err != nil {
		t.Fatal(err)
	}

	sender.endpoint = server.URL

	err = sender.SendVerificationCode(
		context.Background(),
		"user@example.com",
		"001234",
	)

	if err == nil {
		t.Fatal("expected email provider error")
	}
}
