// Package vkusvill implements the public, stateless MCP catalog call used by
// VkusVill's own CLI. No user address, inventory, restrictions or JWT is sent.
package vkusvill

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"smartchef/internal/domain"
)

const Endpoint = "https://mcp.vkusvill.ru/mcp"
const maxResponse = 4 << 20

type Client struct {
	endpoint, token string
	http            *http.Client
	seq             atomic.Int64
	mu              sync.Mutex
	calls           []time.Time
	pauseUntil      time.Time
	slots           chan struct{}
}

func New(token string) *Client {
	return &Client{endpoint: Endpoint, token: token, slots: make(chan struct{}, 3),
		http: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) allow(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for len(c.calls) > 0 && now.Sub(c.calls[0]) >= time.Minute {
		c.calls = c.calls[1:]
	}
	if now.Before(c.pauseUntil) || len(c.calls) >= 55 {
		return false
	}
	c.calls = append(c.calls, now)
	return true
}
func (c *Client) pause(retry string) {
	until, err := http.ParseTime(retry)
	if err != nil {
		secs, err := strconv.Atoi(retry)
		if err != nil || secs < 1 {
			secs = 60
		}
		until = time.Now().Add(time.Duration(secs) * time.Second)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if until.After(c.pauseUntil) {
		c.pauseUntil = until
	}
}

func (c *Client) Quote(ctx context.Context, name, unit string, amount float64) (*domain.Offer, error) {
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if !c.allow(time.Now()) {
		return nil, errors.New("VkusVill temporarily unavailable")
	}
	id := c.seq.Add(1)
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": "vkusvill_products_search", "arguments": map[string]any{
			"q": name, "page": 1, "limit": 10, "sort": "popularity", "mode": "full", "vvonly": 1, "category_id": 0,
		}},
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "SmartChef/1.0")
	req.Header.Set("MCP-Protocol-Version", "2025-06-18")
	if c.token != "" && c.endpoint == Endpoint {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		switch res.StatusCode {
		case 429, 503:
			c.pause(res.Header.Get("Retry-After"))
		case 401, 403:
			c.pause("60")
		}
		return nil, fmt.Errorf("VkusVill MCP HTTP %d", res.StatusCode)
	}
	raw, err := readRPC(res, id)
	if err != nil {
		return nil, err
	}
	items, err := products(raw, id)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if offer := item.match(name, unit, amount); offer != nil {
			return offer, nil
		}
	}
	return nil, nil
}

// Stop at the matching SSE event even if the server keeps the stream open.
func readRPC(res *http.Response, id int64) ([]byte, error) {
	r := io.LimitReader(res.Body, maxResponse+1)
	if !strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		data, err := io.ReadAll(r)
		if len(data) > maxResponse {
			return nil, errors.New("MCP response too large")
		}
		return data, err
	}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), maxResponse)
	var event []byte
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			event = nil
			continue
		}
		if !bytes.HasPrefix(line, []byte("data:")) {
			continue
		}
		event = append(event, bytes.TrimSpace(line[5:])...)
		var msg struct{ ID int64 }
		if json.Unmarshal(event, &msg) == nil && msg.ID == id {
			return event, nil
		}
	}
	return nil, errors.New("missing MCP event")
}

func products(raw []byte, id int64) ([]product, error) {
	var msg struct {
		ID     int64
		Error  json.RawMessage
		Result struct {
			IsError           bool
			Content           []struct{ Text string }
			StructuredContent json.RawMessage
		}
	}
	if err := json.Unmarshal(raw, &msg); err != nil || msg.ID != id || msg.Result.IsError || len(msg.Error) > 0 {
		return nil, errors.New("invalid VkusVill MCP response")
	}
	payload := msg.Result.StructuredContent
	if len(payload) == 0 && len(msg.Result.Content) > 0 {
		payload = []byte(msg.Result.Content[0].Text)
	}
	var out struct {
		OK   *bool
		Data json.RawMessage
	}
	if err := json.Unmarshal(payload, &out); err != nil || (out.OK != nil && !*out.OK) {
		return nil, errors.New("VkusVill search error")
	}
	if len(out.Data) > 0 {
		payload = out.Data
	}
	var data struct{ Items []json.RawMessage }
	if err := json.Unmarshal(payload, &data); err != nil || data.Items == nil {
		return nil, errors.New("VkusVill search items missing")
	}
	var result []product
	for _, row := range data.Items {
		var item product
		if json.Unmarshal(row, &item) == nil {
			result = append(result, item)
		}
	}
	return result, nil
}
