package vkusvill

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
)

func TestSearchAndQuote(t *testing.T) {
	for _, tc := range []struct {
		name, unit, product string
		amount, quantity    float64
		total               int64
		sse                 bool
	}{
		{"Помидор", "g", `{"id":101,"name":"Томаты сливовидные","unit":"кг","price":{"current":199.90,"old":220}}`, 350, 0.35, 6997, true},
		{"Творог", "g", `{"id":"101","name":"Творог 5%","unit":"шт","price":{"current":"103.25"},"weight":{"value":180,"unit":"г"}}`, 181, 2, 20650, false},
		{"Молоко", "ml", `{"id":101,"name":"Молоко 2,5%, 0,9 л","unit":"шт","price":{"current":98}}`, 1050, 2, 19600, true},
		{"Яблоко", "g", `{"id":101,"name":"Яблоки","unit":"кг","price":{"current":240},"available_quantity":0}`, 180, 0, 0, false},
		{"Яблоко", "g", `{"id":101,"name":"Яблоки","unit":"шт","price":{"current":90}}`, 200, 0, 0, false},
		{"Яблоко", "g", `{"id":101,"name":"Яблоки","unit":"шт","weight":{"value":1,"unit":"л"},"price":{"current":90}}`, 200, 0, 0, false},
		{"Молоко", "ml", `{"id":101,"name":"Молоко","unit":"кг","price":{"current":90}}`, 200, 0, 0, true},
		{"Молоко", "ml", `{"id":101,"name":"Молоко с бананом","unit":"л","price":{"current":90}}`, 200, 0, 0, false},
		{"Огурец", "g", `{"id":101,"name":"Салат из огурцов","unit":"кг","price":{"current":90}}`, 200, 0, 0, false},
		{"Огурец", "g", `{"id":101,"name":"Огурцы","unit":"кг","price":{"current":0}}`, 200, 0, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.Header.Get("MCP-Protocol-Version") == "" || r.Header.Get("Authorization") != "" {
					t.Error("wrong request headers")
				}
				var call struct {
					ID     int64
					Method string
					Params struct {
						Name      string
						Arguments struct{ Q, Mode string }
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&call); err != nil || call.Method != "tools/call" || call.Params.Name != "vkusvill_products_search" || call.Params.Arguments.Q != tc.name || call.Params.Arguments.Mode != "full" {
					t.Errorf("request: %+v", call)
				}
				data := `{"ok":true,"data":{"items":[{"id":2,"name":"Другой товар"},` + tc.product + `]}}`
				if tc.sse {
					w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
					fmt.Fprint(w, "event: message\ndata: {\"method\":\"notifications/progress\"}\n\nevent: message\ndata: ")
				}
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"content":[{"type":"text","text":%q}]}}`+"\n\n", call.ID, data)
			}))
			defer server.Close()
			c := New("test-only")
			c.endpoint = server.URL
			offer, err := c.Quote(context.Background(), tc.name, tc.unit, tc.amount)
			if err != nil {
				t.Fatal(err)
			}
			if tc.total == 0 {
				if offer != nil {
					t.Errorf("unexpected match %+v", offer)
				}
				return
			}
			if offer == nil || offer.ProductID != 101 || offer.TotalKopecks != tc.total || offer.Quantity != tc.quantity {
				t.Fatalf("incorrect price: %+v, want %d", offer, tc.total)
			}
		})
	}
}

func TestRateLimit(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(429)
	}))
	defer server.Close()
	c := New("")
	c.endpoint = server.URL
	for range 2 {
		if _, err := c.Quote(context.Background(), "Сыр", "g", 50); err == nil {
			t.Fatal("expected unavailable price")
		}
	}
	if calls.Load() != 1 {
		t.Fatal("Retry-After ignored")
	}
}

func TestSearchErrors(t *testing.T) {
	for _, s := range []string{`{"id":1,"error":{"code":-1}}`, `{"id":1,"result":{"isError":true}}`, `{"id":1,"result":{"structuredContent":{"ok":false}}}`, `{"id":2,"result":{"structuredContent":{"items":[]}}}`, "invalid"} {
		if _, err := products([]byte(s), 1); err == nil {
			t.Fatalf("accepted %s", s)
		}
	}
}

func TestLivePrice(t *testing.T) {
	if os.Getenv("VKUSVILL_LIVE") != "1" {
		t.Skip("opt in with VKUSVILL_LIVE=1")
	}
	offer, err := New(os.Getenv("VKUSVILL_TOKEN")).Quote(t.Context(), "Яблоко", "g", 500)
	if err != nil {
		t.Fatal(err)
	}
	if offer == nil || offer.UnitKopecks <= 0 {
		t.Fatal("no suitable priced product")
	}
	t.Logf("VkusVill product %d, %s: %d kopecks per %s", offer.ProductID, offer.Name, offer.UnitKopecks, offer.Unit)
}
