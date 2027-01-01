package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// twelveData implements Twelve Data's multi-request batch API. Each symbol is
// requested independently inside one HTTP batch so one unsupported symbol
// cannot discard successful quotes from the same batch.
//
// Every symbol costs one API credit, so quotes are cached and only as many
// symbols are refreshed per minute as the plan allows. A cached quote keeps the
// time it was retrieved: the aggregator's max_age still rejects stale data.
type twelveData struct {
	baseURL string
	client  *http.Client
	now     func() time.Time // nil means time.Now

	mu           sync.Mutex
	cache        map[string]Quote
	attempted    map[string]time.Time
	spent        []time.Time // one entry per credit used in the last minute
	spentToday   []time.Time // one entry per credit used since 00:00 UTC
	usageLoaded  bool
	blockedUntil time.Time // set after the API reports exhausted credits
	lastErr      error
}

const (
	twelveDataDefaultCredits      = 8   // free Basic plan
	twelveDataDefaultDailyCredits = 800 // free Basic plan
	twelveDataDefaultRefresh      = 15 * time.Minute
)

func twelveDataLimits() (credits, dailyCredits int, refresh time.Duration, err error) {
	credits, dailyCredits, refresh = twelveDataDefaultCredits, twelveDataDefaultDailyCredits, twelveDataDefaultRefresh
	if raw := strings.TrimSpace(os.Getenv("TWELVE_DATA_CREDITS_PER_MINUTE")); raw != "" {
		if credits, err = strconv.Atoi(raw); err != nil || credits <= 0 {
			return 0, 0, 0, fmt.Errorf("TWELVE_DATA_CREDITS_PER_MINUTE must be a positive integer, got %q", raw)
		}
	}
	if raw := strings.TrimSpace(os.Getenv("TWELVE_DATA_CREDITS_PER_DAY")); raw != "" {
		if dailyCredits, err = strconv.Atoi(raw); err != nil || dailyCredits <= 0 {
			return 0, 0, 0, fmt.Errorf("TWELVE_DATA_CREDITS_PER_DAY must be a positive integer, got %q", raw)
		}
	}
	if raw := strings.TrimSpace(os.Getenv("TWELVE_DATA_REFRESH")); raw != "" {
		if refresh, err = time.ParseDuration(raw); err != nil || refresh <= 0 {
			return 0, 0, 0, fmt.Errorf("TWELVE_DATA_REFRESH must be a positive duration, got %q", raw)
		}
	}
	return credits, dailyCredits, refresh, nil
}

// loadUsage restores this operator's daily budget after a container restart.
// In quorum deployments each operator has its own Twelve Data key slot and
// persistent /data volume, so counters are isolated per credential.
func (p *twelveData) loadUsage(now time.Time) error {
	if p.usageLoaded {
		return nil
	}
	path := strings.TrimSpace(os.Getenv("TWELVE_DATA_USAGE_FILE"))
	if path == "" {
		p.usageLoaded = true
		return nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		p.usageLoaded = true
		return nil
	}
	if err != nil {
		return fmt.Errorf("twelve-data: read usage file: %w", err)
	}
	var saved struct {
		SpentToday []int64 `json:"spent_today"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("twelve-data: decode usage file: %w", err)
	}
	dayStart := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	for _, unix := range saved.SpentToday {
		at := time.Unix(unix, 0)
		if !at.Before(dayStart) && !at.After(now) {
			p.spentToday = append(p.spentToday, at)
			if now.Sub(at) < time.Minute {
				p.spent = append(p.spent, at)
			}
		}
	}
	p.usageLoaded = true
	return nil
}

func (p *twelveData) persistUsage() error {
	path := strings.TrimSpace(os.Getenv("TWELVE_DATA_USAGE_FILE"))
	if path == "" {
		return nil
	}
	saved := struct {
		SpentToday []int64 `json:"spent_today"`
	}{SpentToday: make([]int64, 0, len(p.spentToday))}
	for _, at := range p.spentToday {
		saved.SpentToday = append(saved.SpentToday, at.Unix())
	}
	data, err := json.Marshal(saved)
	if err != nil {
		return fmt.Errorf("twelve-data: encode usage file: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("twelve-data: create usage directory: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return fmt.Errorf("twelve-data: write usage file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("twelve-data: replace usage file: %w", err)
	}
	return nil
}

// due picks the symbols to refresh now, least recently attempted first.
// The caller holds p.mu.
func (p *twelveData) due(symbols []string, now time.Time, credits, dailyCredits int, refresh time.Duration) []string {
	p.spent = slices.DeleteFunc(p.spent, func(t time.Time) bool { return now.Sub(t) >= time.Minute })
	dayStart := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	p.spentToday = slices.DeleteFunc(p.spentToday, func(t time.Time) bool { return t.Before(dayStart) })
	budget := min(credits-len(p.spent), dailyCredits-len(p.spentToday))
	if budget <= 0 || now.Before(p.blockedUntil) {
		return nil
	}
	var out []string
	for _, symbol := range symbols {
		at, seen := p.attempted[symbol]
		// Altare schedules fixed UTC slots. A slightly slower previous call
		// must not suppress the next quarter-hour batch.
		waiting := seen && now.Sub(at) < refresh
		if os.Getenv("VDI_ALIGNED_FX") == "1" && refresh == 15*time.Minute && seen {
			waiting = !now.UTC().Truncate(refresh).After(at.UTC().Truncate(refresh))
		}
		if strings.TrimSpace(symbol) == "" || slices.Contains(out, symbol) || waiting {
			continue
		}
		out = append(out, symbol)
	}
	slices.SortFunc(out, func(a, b string) int {
		if c := p.attempted[a].Compare(p.attempted[b]); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	return out[:min(budget, len(out))]
}

// backOff stops requests once the API says the credits are used up. The caller holds p.mu.
func (p *twelveData) backOff(code int, message string, now time.Time) {
	if code != http.StatusTooManyRequests && !strings.Contains(message, "run out of API credits") {
		return
	}
	until := now.Add(time.Minute)
	if strings.Contains(message, "for the day") {
		until = now.UTC().Truncate(24 * time.Hour).Add(24 * time.Hour) // quota resets at 00:00 UTC
	}
	if until.After(p.blockedUntil) {
		p.blockedUntil = until
	}
}

func init() {
	Register(&twelveData{
		baseURL: "https://api.twelvedata.com",
		client:  httpClient,
	})
}

func (*twelveData) Name() string  { return "twelve-data" }
func (*twelveData) Env() []string { return []string{"TWELVE_DATA_API_KEY"} }

type twelveDataBatchItem struct {
	Status   string          `json:"status"`
	Response json.RawMessage `json:"response"`
	Data     json.RawMessage `json:"data"`
	Message  string          `json:"message"`
	Code     int             `json:"code"`
}

type twelveDataPrice struct {
	Price     json.RawMessage `json:"price"`
	Rate      json.RawMessage `json:"rate"`
	Timestamp json.RawMessage `json:"timestamp"`
}

func (p *twelveData) FetchPrices(ctx context.Context, symbols []string) (map[string]Quote, error) {
	if providerAPIKey("TWELVE_DATA_API_KEY") == "" {
		return nil, providerKeyError("twelve-data", "TWELVE_DATA_API_KEY")
	}
	credits, dailyCredits, refresh, err := twelveDataLimits()
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cache == nil {
		p.cache, p.attempted = map[string]Quote{}, map[string]time.Time{}
	}
	clock := p.now
	if clock == nil {
		clock = time.Now
	}
	now := clock()
	if err := p.loadUsage(now); err != nil {
		return nil, err
	}

	fresh := make(map[string]Quote)
	if due := p.due(symbols, now, credits, dailyCredits, refresh); len(due) > 0 {
		for _, symbol := range due {
			p.attempted[symbol] = now
			p.spent = append(p.spent, now)
			p.spentToday = append(p.spentToday, now)
		}
		if err := p.persistUsage(); err != nil {
			return nil, err
		}
		var err error
		fresh, err = p.fetchBatch(ctx, due, now)
		p.lastErr = err
		for symbol, quote := range fresh {
			p.cache[symbol] = quote
		}
	}

	// Only observations fetched in this invocation may be returned to the
	// collector. The cache is retained for quota scheduling/diagnostics, but
	// must never silently turn an upstream miss into a successful observation
	// for a new attestation round. Aggregation applies its own freshness policy
	// to these current-cycle results.
	out := make(map[string]Quote, len(fresh))
	for symbol, quote := range fresh {
		out[symbol] = quote
	}
	if len(out) == 0 {
		if p.lastErr != nil {
			return nil, p.lastErr
		}
		return nil, fmt.Errorf("twelve-data: no current-cycle observations available (quota refresh not due or no symbols refreshed)")
	}
	return out, nil
}

func (p *twelveData) fetchBatch(ctx context.Context, symbols []string, now time.Time) (map[string]Quote, error) {
	key := providerAPIKey("TWELVE_DATA_API_KEY")
	baseURL := strings.TrimRight(p.baseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.twelvedata.com"
	}
	client := p.client
	if client == nil {
		client = httpClient
	}

	// The deployed /batch API expects each request ID to map to an object
	// containing the relative API path in its `url` field.
	type batchRequest struct {
		URL string `json:"url"`
	}
	requests := make(map[string]batchRequest, len(symbols))
	requestSymbols := make(map[string]string, len(symbols))
	for i, symbol := range symbols {
		if strings.TrimSpace(symbol) == "" {
			continue
		}
		id := fmt.Sprintf("quote_%d", i)
		q := url.Values{}
		q.Set("symbol", symbol)
		requests[id] = batchRequest{URL: "/price?" + q.Encode()}
		requestSymbols[id] = symbol
	}
	if len(requests) == 0 {
		return map[string]Quote{}, nil
	}

	body, err := json.Marshal(requests)
	if err != nil {
		return nil, fmt.Errorf("twelve-data: encode batch request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/batch", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("twelve-data: create batch request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "apikey "+key)
	slog.Debug("provider batch request", "provider", "twelve-data", "symbols", symbols, "subrequests", len(requests), "body", string(body))
	started := time.Now()
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("twelve-data: batch request: %w", err)
	}
	defer res.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("twelve-data: read batch response: %w", err)
	}
	slog.Debug("provider batch response", "provider", "twelve-data", "status", res.StatusCode, "duration", time.Since(started), "response_bytes", len(responseBody), "api_credits_used", res.Header.Get("api-credits-used"), "api_credits_left", res.Header.Get("api-credits-left"))
	if res.StatusCode != http.StatusOK {
		p.backOff(res.StatusCode, string(responseBody), now)
		return nil, fmt.Errorf("twelve-data: batch status %d: %s", res.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var batch struct {
		Status  string                     `json:"status"`
		Code    int                        `json:"code"`
		Message string                     `json:"message"`
		Data    map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(responseBody, &batch); err != nil {
		return nil, fmt.Errorf("twelve-data: decode batch response: %w", err)
	}
	if strings.EqualFold(batch.Status, "error") {
		p.backOff(batch.Code, batch.Message, now)
		return nil, fmt.Errorf("twelve-data API error %d: %s", batch.Code, batch.Message)
	}

	// Twelve Data documents both an envelope with top-level "data" and a
	// legacy response with request IDs directly at the top level.
	results := batch.Data
	if results == nil {
		var topLevel map[string]json.RawMessage
		if err := json.Unmarshal(responseBody, &topLevel); err != nil {
			return nil, fmt.Errorf("twelve-data: decode flat batch response: %w", err)
		}
		delete(topLevel, "code")
		delete(topLevel, "status")
		delete(topLevel, "message")
		results = topLevel
	}

	fetchedAt := now.Unix()
	out := make(map[string]Quote, len(requests))
	failures := make([]error, 0)
	for id, symbol := range requestSymbols {
		rawItem, ok := results[id]
		if !ok {
			failures = append(failures, fmt.Errorf("%s: missing batch result %s", symbol, id))
			slog.Warn("provider symbol unavailable", "provider", "twelve-data", "symbol", symbol, "error", "missing batch result")
			continue
		}
		var item twelveDataBatchItem
		if err := json.Unmarshal(rawItem, &item); err != nil {
			failures = append(failures, fmt.Errorf("%s: decode batch item: %w", symbol, err))
			slog.Warn("provider symbol unavailable", "provider", "twelve-data", "symbol", symbol, "error", err)
			continue
		}
		// Current batch responses use status="success" + response. Some
		// deployed/API-documented variants use status="ok" + data.
		payloadRaw := item.Response
		if len(payloadRaw) == 0 || string(payloadRaw) == "null" {
			payloadRaw = item.Data
		}
		// Some batch variants wrap each item in status/response or status/data;
		// others return the endpoint payload directly. Support both documented
		// shapes without treating a direct {price: ...} object as empty.
		if len(payloadRaw) == 0 || string(payloadRaw) == "null" {
			var shape map[string]json.RawMessage
			if err := json.Unmarshal(rawItem, &shape); err == nil {
				if _, hasPrice := shape["price"]; hasPrice {
					payloadRaw = rawItem
				}
				if _, hasRate := shape["rate"]; hasRate {
					payloadRaw = rawItem
				}
			}
		}
		var nested twelveDataBatchItem
		_ = json.Unmarshal(payloadRaw, &nested)
		empty := len(payloadRaw) == 0 || string(payloadRaw) == "null"
		if empty || strings.EqualFold(item.Status, "error") || strings.EqualFold(nested.Status, "error") || item.Code >= 400 || nested.Code >= 400 {
			message, code := item.Message, item.Code
			if message == "" {
				message = nested.Message
			}
			if code == 0 {
				code = nested.Code
			}
			if message == "" {
				message = fmt.Sprintf("upstream returned no error message: %.300s", rawItem)
			}
			p.backOff(code, message, now)
			failures = append(failures, fmt.Errorf("%s: %s (code=%d)", symbol, message, code))
			slog.Warn("provider symbol unavailable", "provider", "twelve-data", "symbol", symbol, "error", message, "code", code)
			continue
		}

		var payload twelveDataPrice
		if err := json.Unmarshal(payloadRaw, &payload); err != nil {
			failures = append(failures, fmt.Errorf("%s: decode price: %w", symbol, err))
			slog.Warn("provider symbol unavailable", "provider", "twelve-data", "symbol", symbol, "error", err)
			continue
		}

		rawPrice := payload.Price
		if len(rawPrice) == 0 || string(rawPrice) == "null" {
			rawPrice = payload.Rate
		}
		price, err := parseJSONNumber(rawPrice)
		if err != nil || price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
			if err == nil {
				err = errors.New("price must be a finite positive number")
			}
			failures = append(failures, fmt.Errorf("%s: %w", symbol, err))
			slog.Warn("provider symbol unavailable", "provider", "twelve-data", "symbol", symbol, "error", err)
			continue
		}

		// /price returns the current price but does not include a source timestamp.
		// Record retrieval time; max_age therefore measures time since observation.
		timestamp := fetchedAt
		if len(payload.Timestamp) > 0 && string(payload.Timestamp) != "null" {
			if ts, e := parseJSONNumber(payload.Timestamp); e == nil && ts > 0 {
				timestamp = int64(ts)
			}
		}
		decimal := strings.TrimSpace(string(rawPrice))
		if len(decimal) > 1 && decimal[0] == '"' {
			_ = json.Unmarshal(rawPrice, &decimal)
		}
		out[symbol] = Quote{Price: price, Decimal: decimal, Timestamp: timestamp}
		slog.Debug("provider quote parsed", "provider", "twelve-data", "symbol", symbol, "price", price, "timestamp", timestamp)
	}

	if len(out) == 0 && len(failures) > 0 {
		return nil, fmt.Errorf("twelve-data: all %d symbol requests failed: %w", len(failures), errors.Join(failures...))
	}
	return out, nil
}

func parseJSONNumber(raw json.RawMessage) (float64, error) {
	if len(raw) == 0 {
		return 0, errors.New("missing numeric field")
	}
	var number float64
	if err := json.Unmarshal(raw, &number); err == nil {
		return number, nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return 0, fmt.Errorf("expected numeric string/number: %w", err)
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0, fmt.Errorf("parse numeric value %q: %w", text, err)
	}
	return value, nil
}
