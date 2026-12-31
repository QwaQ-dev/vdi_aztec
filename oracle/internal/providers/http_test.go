package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetJSONDoesNotRetryRateLimit(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":"rate limited"}`))
	}))
	defer server.Close()

	oldClient := httpClient
	httpClient = &http.Client{Timeout: time.Second}
	defer func() { httpClient = oldClient }()

	var response map[string]any
	err := getJson(context.Background(), server.URL, nil, &response)
	if err == nil {
		t.Fatal("expected rate-limit error")
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("request count = %d, want 1 (429 must not be retried)", got)
	}
	if !json.Valid([]byte(`{"error":"rate limited"}`)) {
		t.Fatal("test response fixture is invalid JSON")
	}
}
