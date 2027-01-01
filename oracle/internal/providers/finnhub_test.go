package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"
)

func setFinnhubTestKey(t *testing.T) {
	t.Helper()
	t.Setenv("VDI_PROVIDER_KEY_SLOT", "")
	t.Setenv("FINNHUB_API_KEY", "test-key")
}

func TestFinnhubFetchPricesKeepsPartialStockSuccess(t *testing.T) {
	setFinnhubTestKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Finnhub-Token") != "test-key" {
			t.Errorf("missing Finnhub auth header")
		}
		switch r.URL.Path {
		case "/quote":
			switch r.URL.Query().Get("symbol") {
			case "AAPL":
				_, _ = w.Write([]byte(`{"c":190.5,"t":` + strconv.FormatInt(time.Now().Unix(), 10) + `}`))
			case "DELISTED":
				_, _ = w.Write([]byte(`{"c":0,"t":0}`))
			default:
				http.Error(w, "unexpected symbol", http.StatusBadRequest)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	got, err := (&finnhub{baseURL: server.URL}).FetchPrices(context.Background(), []string{"AAPL", "DELISTED"})
	if err != nil {
		t.Fatalf("partial batch should succeed, got error: %v", err)
	}
	if len(got) != 1 || got["AAPL"].Price != 190.5 || got["AAPL"].Decimal != "190.5" {
		t.Fatalf("unexpected partial result: %#v", got)
	}
}

func TestFinnhubForexRatesUsesOneRequestPerBaseAndMapsQuotes(t *testing.T) {
	setFinnhubTestKey(t)
	calls := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Finnhub-Token") != "test-key" {
			t.Errorf("missing Finnhub auth header")
		}
		if r.URL.Path != "/forex/rates" {
			t.Errorf("FX symbols must not use /quote: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		base := r.URL.Query().Get("base")
		calls[base]++
		var quotes map[string]float64
		switch base {
		case "JPY":
			quotes = map[string]float64{"USD": 0.0066556}
		case "CHF":
			quotes = map[string]float64{"USD": 1.1235955}
		case "EUR":
			quotes = map[string]float64{"USD": 1.08}
		default:
			http.Error(w, "unknown base", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"base": base, "quote": quotes})
	}))
	defer server.Close()
	got, err := (&finnhub{baseURL: server.URL}).FetchPrices(context.Background(), []string{"JPY/USD", "CHF/USD", "EUR/USD"})
	if err != nil {
		t.Fatalf("FetchPrices: %v", err)
	}
	if got["JPY/USD"].Price != 0.0066556 || got["CHF/USD"].Price != 1.1235955 || got["EUR/USD"].Price != 1.08 {
		t.Fatalf("unexpected rates: %#v", got)
	}
	if calls["JPY"] != 1 || calls["CHF"] != 1 || calls["EUR"] != 1 {
		t.Fatalf("expected one request per distinct base, got %#v", calls)
	}
}

func TestFinnhubForexRatesReportsEntitlementError(t *testing.T) {
	setFinnhubTestKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"You do not have access to this resource"}`, http.StatusForbidden)
	}))
	defer server.Close()
	got, err := (&finnhub{baseURL: server.URL}).FetchPrices(context.Background(), []string{"CHF/USD"})
	if err == nil || got != nil {
		t.Fatalf("expected entitlement failure, got %#v, %v", got, err)
	}
}

func TestFinnhubRequiresAPIKey(t *testing.T) {
	old, had := os.LookupEnv("FINNHUB_API_KEY")
	_ = os.Unsetenv("FINNHUB_API_KEY")
	t.Setenv("VDI_PROVIDER_KEY_SLOT", "")
	defer func() {
		if had {
			_ = os.Setenv("FINNHUB_API_KEY", old)
		}
	}()
	if _, err := (&finnhub{}).FetchPrices(context.Background(), []string{"AAPL"}); err == nil {
		t.Fatal("expected missing API key error")
	}
}
