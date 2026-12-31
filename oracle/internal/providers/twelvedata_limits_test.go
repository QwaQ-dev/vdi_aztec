package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTwelveDataReportsNestedError(t *testing.T) {
	withTwelveDataKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"code":200,"status":"success","data":{"quote_0":{"status":"error","response":{"status":"error","code":429,"message":"You have run out of API credits for the current minute."}}}}`))
	}))
	defer server.Close()

	p := &twelveData{baseURL: server.URL, client: server.Client()}
	_, err := p.FetchPrices(context.Background(), []string{"EUR/USD"})
	if err == nil || !strings.Contains(err.Error(), "run out of API credits") || !strings.Contains(err.Error(), "code=429") {
		t.Fatalf("nested message lost: %v", err)
	}
}

func TestTwelveDataRespectsCreditsWithoutStaleCacheFallback(t *testing.T) {
	withTwelveDataKey(t)
	t.Setenv("TWELVE_DATA_CREDITS_PER_MINUTE", "2")
	var sizes []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		sizes = append(sizes, len(req))
		data := map[string]any{}
		for id := range req {
			data[id] = map[string]any{"status": "success", "response": map[string]string{"price": "1.5"}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": data})
	}))
	defer server.Close()

	clock := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	p := &twelveData{baseURL: server.URL, client: server.Client(), now: func() time.Time { return clock }}
	symbols := []string{"A", "B", "C"}
	fetch := func() map[string]Quote {
		t.Helper()
		got, err := p.FetchPrices(context.Background(), symbols)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	first := fetch()
	if len(first) != 2 || len(sizes) != 1 {
		t.Fatalf("budget not respected: %v", sizes)
	}
	if cached, err := p.FetchPrices(context.Background(), symbols); err == nil || len(cached) != 0 || len(sizes) != 1 {
		t.Fatalf("expected no current-cycle data and no extra request, got quotes=%v err=%v requests=%v", cached, err, sizes)
	}
	clock = clock.Add(time.Minute)
	second := fetch()
	if len(second) != 1 || len(sizes) != 2 || sizes[1] != 1 {
		t.Fatalf("expected only the newly fetched symbol, without cached quotes: %v %v", sizes, second)
	}
	if _, ok := second["A"]; ok {
		t.Fatal("cached quote must not be returned as a current-cycle observation")
	}
}

func TestTwelveDataStopsAfterDailyQuota(t *testing.T) {
	withTwelveDataKey(t)
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"status":"error","code":429,"message":"You have run out of API credits for the day."}`))
	}))
	defer server.Close()

	clock := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	p := &twelveData{baseURL: server.URL, client: server.Client(), now: func() time.Time { return clock }}
	for _, step := range []time.Duration{0, time.Hour, 12 * time.Hour} {
		clock = clock.Add(step)
		if _, err := p.FetchPrices(context.Background(), []string{"EUR/USD"}); err == nil {
			t.Fatal("expected error")
		}
	}
	if calls != 2 { // once before midnight UTC, once after
		t.Fatalf("calls=%d", calls)
	}
}

func TestTwelveDataRespectsDailyCreditBudget(t *testing.T) {
	withTwelveDataKey(t)
	t.Setenv("TWELVE_DATA_CREDITS_PER_MINUTE", "8")
	t.Setenv("TWELVE_DATA_CREDITS_PER_DAY", "2")
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		data := map[string]any{}
		for id := range req {
			data[id] = map[string]any{"status": "success", "response": map[string]string{"price": "1.5"}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": data})
	}))
	defer server.Close()

	clock := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	p := &twelveData{baseURL: server.URL, client: server.Client(), now: func() time.Time { return clock }}
	got, err := p.FetchPrices(context.Background(), []string{"A", "B", "C"})
	if err != nil || len(got) != 2 {
		t.Fatalf("first fetch: quotes=%v err=%v", got, err)
	}
	got, err = p.FetchPrices(context.Background(), []string{"A", "B", "C"})
	if err == nil || len(got) != 0 || calls != 1 {
		t.Fatalf("daily cap not respected: quotes=%v calls=%d err=%v", got, calls, err)
	}

	clock = clock.Add(13 * time.Hour) // next UTC day
	got, err = p.FetchPrices(context.Background(), []string{"A", "B", "C"})
	if err != nil || len(got) != 2 || calls != 2 {
		t.Fatalf("daily budget did not reset: quotes=%v calls=%d err=%v", got, calls, err)
	}
}

func TestTwelveDataPersistsDailyBudgetAcrossInstances(t *testing.T) {
	withTwelveDataKey(t)
	t.Setenv("TWELVE_DATA_CREDITS_PER_MINUTE", "8")
	t.Setenv("TWELVE_DATA_CREDITS_PER_DAY", "1")
	t.Setenv("TWELVE_DATA_USAGE_FILE", t.TempDir()+"/usage.json")
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		data := map[string]any{}
		for id := range req {
			data[id] = map[string]any{"status": "success", "response": map[string]string{"price": "1.5"}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": data})
	}))
	defer server.Close()

	clock := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	first := &twelveData{baseURL: server.URL, client: server.Client(), now: func() time.Time { return clock }}
	if _, err := first.FetchPrices(context.Background(), []string{"A"}); err != nil {
		t.Fatal(err)
	}

	// Simulate a container restart: the in-memory limiter is empty, but the
	// persisted per-node usage file must still enforce the daily budget.
	restarted := &twelveData{baseURL: server.URL, client: server.Client(), now: func() time.Time { return clock }}
	if got, err := restarted.FetchPrices(context.Background(), []string{"B"}); err == nil || len(got) != 0 {
		t.Fatalf("daily budget reset across instances: quotes=%v err=%v", got, err)
	}
	if calls != 1 {
		t.Fatalf("API calls=%d, want 1", calls)
	}
}

func TestTwelveDataDefaultRefreshFitsEightFXSymbolsWithinDailyQuota(t *testing.T) {
	t.Setenv("TWELVE_DATA_CREDITS_PER_MINUTE", "8")
	t.Setenv("TWELVE_DATA_CREDITS_PER_DAY", "800")
	t.Setenv("TWELVE_DATA_REFRESH", "15m")
	credits, daily, refresh, err := twelveDataLimits()
	if err != nil {
		t.Fatal(err)
	}
	if credits != 8 || daily != 800 || refresh != 15*time.Minute {
		t.Fatalf("unexpected limits: minute=%d day=%d refresh=%s", credits, daily, refresh)
	}

	symbols := []string{"EUR/USD", "GBP/USD", "AUD/USD", "NZD/USD", "JPY/USD", "CHF/USD", "CAD/USD", "CNY/USD"}
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	p := &twelveData{attempted: make(map[string]time.Time)}
	if got := p.due(symbols, now, credits, daily, refresh); len(got) != 8 {
		t.Fatalf("first refresh selected %d symbols, want all 8: %v", len(got), got)
	}
	for _, symbol := range symbols {
		p.attempted[symbol] = now
	}
	if got := p.due(symbols, now.Add(14*time.Minute), credits, daily, refresh); len(got) != 0 {
		t.Fatalf("refresh ran before 15m: %v", got)
	}
	if got := p.due(symbols, now.Add(15*time.Minute), credits, daily, refresh); len(got) != 8 {
		t.Fatalf("15m refresh selected %d symbols, want 8: %v", len(got), got)
	}
}

func TestAlignedFXDoesNotSkipQuarterAfterJitter(t *testing.T) {
	t.Setenv("VDI_ALIGNED_FX", "1")
	start := time.Unix(1800000000, 0)
	p := twelveData{attempted: map[string]time.Time{"EUR/USD": start.Add(7 * time.Second)}}
	for i := 1; i < 96; i++ {
		at := start.Add(time.Duration(i) * 15 * time.Minute)
		if len(p.due([]string{"EUR/USD"}, at, 8, 800, 15*time.Minute)) != 1 {
			t.Fatal(i)
		}
		p.attempted["EUR/USD"] = at.Add(7 * time.Second)
		if len(p.due([]string{"EUR/USD"}, at.Add(time.Minute), 8, 800, 15*time.Minute)) != 0 {
			t.Fatal("duplicate slot")
		}
	}
}
