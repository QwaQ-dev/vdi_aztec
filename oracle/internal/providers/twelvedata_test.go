package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func withTwelveDataKey(t *testing.T) {
	t.Helper()
	old, had := os.LookupEnv("TWELVE_DATA_API_KEY")
	if err := os.Setenv("TWELVE_DATA_API_KEY", "test-key"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("TWELVE_DATA_API_KEY", old)
		} else {
			_ = os.Unsetenv("TWELVE_DATA_API_KEY")
		}
	})
}

func TestTwelveDataFetchPricesPartialBatch(t *testing.T) {
	withTwelveDataKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/batch" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "apikey test-key" {
			t.Errorf("unexpected auth header %q", got)
		}
		var requests map[string]struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&requests); err != nil {
			t.Fatal(err)
		}
		foundEUR, foundGBP := false, false
		for _, request := range requests {
			requestPath := request.URL
			foundEUR = foundEUR || strings.Contains(requestPath, "EUR%2FUSD")
			foundGBP = foundGBP || strings.Contains(requestPath, "GBP%2FUSD")
			if strings.Contains(requestPath, `"url"`) {
				t.Errorf("unexpected nested url property: %q", requestPath)
			}
		}
		if !foundEUR || !foundGBP {
			t.Errorf("batch did not contain escaped FX symbols: %#v", requests)
		}
		_, _ = w.Write([]byte(`{
			"code":200,"status":"success","data":{
				"quote_0":{"status":"success","response":{"price":"1.0842"}},
				"quote_1":{"status":"error","message":"symbol not available"}
			}
		}`))
	}))
	defer server.Close()

	got, err := (&twelveData{baseURL: server.URL, client: server.Client()}).FetchPrices(
		context.Background(), []string{"EUR/USD", "GBP/USD"},
	)
	if err != nil {
		t.Fatalf("partial batch should succeed: %v", err)
	}
	if len(got) != 1 || got["EUR/USD"].Price != 1.0842 || got["EUR/USD"].Decimal != "1.0842" {
		t.Fatalf("unexpected quotes: %#v", got)
	}
	if age := time.Since(time.Unix(got["EUR/USD"].Timestamp, 0)); age > 5*time.Second || age < -5*time.Second {
		t.Fatalf("expected retrieval timestamp, got %d", got["EUR/USD"].Timestamp)
	}
	if _, ok := got["GBP/USD"]; ok {
		t.Fatal("failed symbol must not be returned")
	}
}

func TestTwelveDataFetchPricesAllFail(t *testing.T) {
	withTwelveDataKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":200,"status":"success","data":{"quote_0":{"status":"error","message":"invalid symbol"}}}`))
	}))
	defer server.Close()

	got, err := (&twelveData{baseURL: server.URL, client: server.Client()}).FetchPrices(
		context.Background(), []string{"INVALID"},
	)
	if err == nil || got != nil {
		t.Fatalf("expected total failure, got quotes=%#v err=%v", got, err)
	}
}

func TestTwelveDataFetchPricesLegacyBatchEnvelope(t *testing.T) {
	withTwelveDataKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":200,"status":"success","data":{"quote_0":{"status":"ok","data":{"price":"1.0842"}},"quote_1":{"status":"error","message":"symbol not available","code":404}}}`))
	}))
	defer server.Close()
	got, err := (&twelveData{baseURL: server.URL, client: server.Client()}).FetchPrices(context.Background(), []string{"EUR/USD", "GBP/USD"})
	if err != nil {
		t.Fatalf("legacy item format should succeed partially: %v", err)
	}
	if len(got) != 1 || got["EUR/USD"].Price != 1.0842 || got["EUR/USD"].Decimal != "1.0842" {
		t.Fatalf("unexpected quotes: %#v", got)
	}
}

func TestTwelveDataFetchPricesFlatBatchEnvelope(t *testing.T) {
	withTwelveDataKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"quote_0":{"status":"ok","data":{"rate":149.25,"timestamp":1740160260}}}`))
	}))
	defer server.Close()
	got, err := (&twelveData{baseURL: server.URL, client: server.Client()}).FetchPrices(context.Background(), []string{"JPY/USD"})
	if err != nil {
		t.Fatalf("flat batch format should succeed: %v", err)
	}
	if got["JPY/USD"].Price != 149.25 || got["JPY/USD"].Timestamp != 1740160260 {
		t.Fatalf("unexpected quote: %#v", got["JPY/USD"])
	}
}

func TestTwelveDataRequiresAPIKey(t *testing.T) {
	old, had := os.LookupEnv("TWELVE_DATA_API_KEY")
	_ = os.Unsetenv("TWELVE_DATA_API_KEY")
	defer func() {
		if had {
			_ = os.Setenv("TWELVE_DATA_API_KEY", old)
		}
	}()
	got, err := (&twelveData{}).FetchPrices(context.Background(), []string{"EUR/USD"})
	if err == nil || got != nil {
		t.Fatalf("expected missing-key error, got quotes=%#v err=%v", got, err)
	}
}

func TestTwelveDataFetchPricesBatchRequestObjectAndDirectItem(t *testing.T) {
	withTwelveDataKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/batch" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body map[string]struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if got := body["quote_0"].URL; got != "/price?symbol=CHF%2FUSD" {
			t.Fatalf("expected request id -> object with API path url, got %#v", body)
		}
		w.Header().Set("api-credits-used", "1")
		w.Header().Set("api-credits-left", "7")
		_, _ = w.Write([]byte(`{"code":200,"status":"success","data":{"quote_0":{"price":"0.90123"}}}`))
	}))
	defer server.Close()
	p := &twelveData{baseURL: server.URL, client: server.Client()}
	got, err := p.FetchPrices(context.Background(), []string{"CHF/USD"})
	if err != nil {
		t.Fatalf("direct endpoint payload should parse: %v", err)
	}
	if got["CHF/USD"].Price != 0.90123 {
		t.Fatalf("unexpected quote: %#v", got)
	}
}
