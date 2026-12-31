package providers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBybitFetchPricesUsesOneBatchRequest(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.URL.Path != "/v5/market/tickers" || r.URL.Query().Get("category") != "spot" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"retCode":0,"retMsg":"OK","time":1767000000000,"result":{"category":"spot","list":[{"symbol":"BTCUSDT","lastPrice":"87500.10"},{"symbol":"ETHUSDT","lastPrice":"2950.25"},{"symbol":"SOLUSDT","lastPrice":"125.5"}]}}`))
	}))
	defer server.Close()

	p := &bybit{baseURL: server.URL, client: server.Client()}
	got, err := p.FetchPrices(context.Background(), []string{"BTCUSDT", "ETHUSDT", "SOLUSDT"})
	if err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("expected exactly one HTTP request, got %d", requests)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 quotes, got %d", len(got))
	}
	if got["BTCUSDT"].Decimal != "87500.10" {
		t.Fatalf("unexpected BTC decimal: %q", got["BTCUSDT"].Decimal)
	}
}

func TestBybitFetchPricesReportsMissingSymbols(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"retCode":0,"retMsg":"OK","time":1767000000000,"result":{"category":"spot","list":[{"symbol":"BTCUSDT","lastPrice":"87500"}]}}`))
	}))
	defer server.Close()
	p := &bybit{baseURL: server.URL, client: server.Client()}
	got, err := p.FetchPrices(context.Background(), []string{"BTCUSDT", "UNKNOWN"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected partial result, got %d", len(got))
	}
	if _, ok := got["BTCUSDT"]; !ok {
		t.Fatal("BTCUSDT missing")
	}
}

func TestBybitFetchPricesRejectsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"retCode":10001,"retMsg":"invalid category","result":{"category":"","list":[]}}`))
	}))
	defer server.Close()
	p := &bybit{baseURL: server.URL, client: server.Client()}
	_, err := p.FetchPrices(context.Background(), []string{"BTCUSDT"})
	if err == nil || !strings.Contains(err.Error(), "invalid category") {
		t.Fatalf("expected API error, got %v", err)
	}
}
