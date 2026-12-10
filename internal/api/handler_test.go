package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testHandler() http.Handler {
	return NewHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func request(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHealthEndpoints(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"/healthz", "/readyz"} {
		rec := request(t, testHandler(), http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: got status %d, want %d", path, rec.Code, http.StatusOK)
		}
	}
}

func TestListInventory(t *testing.T) {
	t.Parallel()

	rec := request(t, testHandler(), http.MethodGet, "/inventory", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	var body struct {
		Items []struct {
			SKU string `json:"sku"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(body.Items))
	}
}

func TestReserveInventory(t *testing.T) {
	t.Parallel()

	rec := request(t, testHandler(), http.MethodPost, "/inventory/reserve", `{"sku":"sku-001","quantity":2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body struct {
		Item struct {
			SKU      string `json:"sku"`
			Quantity int    `json:"quantity"`
			Reserved int    `json:"reserved"`
		} `json:"item"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Item.SKU != "sku-001" || body.Item.Quantity != 8 || body.Item.Reserved != 2 {
		t.Fatalf("unexpected item: %+v", body.Item)
	}
}

func TestReserveInventoryErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		body   string
		status int
	}{
		{name: "invalid JSON", body: `{`, status: http.StatusBadRequest},
		{name: "missing sku", body: `{"quantity":1}`, status: http.StatusBadRequest},
		{name: "invalid quantity", body: `{"sku":"sku-001","quantity":0}`, status: http.StatusBadRequest},
		{name: "unknown sku", body: `{"sku":"sku-999","quantity":1}`, status: http.StatusNotFound},
		{name: "insufficient stock", body: `{"sku":"sku-001","quantity":99}`, status: http.StatusConflict},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := request(t, testHandler(), http.MethodPost, "/inventory/reserve", tc.body)
			if rec.Code != tc.status {
				t.Fatalf("got status %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestInventoryRejectsUnsupportedMethods(t *testing.T) {
	t.Parallel()

	rec := request(t, testHandler(), http.MethodDelete, "/inventory", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
