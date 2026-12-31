package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type bybit struct {
	baseURL string
	client  *http.Client
}

func init() { Register(&bybit{baseURL: "https://api.bybit.com", client: httpClient}) }

func (*bybit) Name() string  { return "bybit" }
func (*bybit) Env() []string { return nil }

type bybitResponse struct {
	RetCode int    `json:"retCode"`
	RetMsg  string `json:"retMsg"`
	Time    int64  `json:"time"`
	Result  struct {
		Category string `json:"category"`
		List     []struct {
			Symbol    string `json:"symbol"`
			LastPrice string `json:"lastPrice"`
		} `json:"list"`
	} `json:"result"`
}

// FetchPrices uses Bybit's category-wide ticker endpoint. One request supplies
// all spot symbols, avoiding one request per feed and reducing rate-limit load.
func (p *bybit) FetchPrices(ctx context.Context, symbols []string) (map[string]Quote, error) {
	wanted := make(map[string]struct{}, len(symbols))
	for _, symbol := range symbols {
		if symbol = strings.ToUpper(strings.TrimSpace(symbol)); symbol != "" {
			wanted[symbol] = struct{}{}
		}
	}
	if len(wanted) == 0 {
		return map[string]Quote{}, nil
	}
	baseURL := strings.TrimRight(p.baseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.bybit.com"
	}
	client := p.client
	if client == nil {
		client = httpClient
	}
	q := url.Values{}
	q.Set("category", "spot")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/v5/market/tickers?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("bybit: create ticker request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	started := time.Now()
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("bybit: fetch spot tickers: %w", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("bybit: read spot tickers: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bybit: ticker endpoint status %d: %.500s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	var data bybitResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("bybit: decode spot tickers: %w", err)
	}
	if data.RetCode != 0 {
		return nil, fmt.Errorf("bybit: API error %d: %s", data.RetCode, data.RetMsg)
	}
	if data.Result.Category != "spot" {
		return nil, fmt.Errorf("bybit: unexpected ticker category %q", data.Result.Category)
	}

	out := make(map[string]Quote, len(wanted))
	for _, ticker := range data.Result.List {
		symbol := strings.ToUpper(strings.TrimSpace(ticker.Symbol))
		if _, ok := wanted[symbol]; !ok {
			continue
		}
		price, err := strconv.ParseFloat(strings.TrimSpace(ticker.LastPrice), 64)
		if err != nil || price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
			slog.Warn("provider symbol unavailable", "provider", "bybit", "symbol", symbol, "error", "invalid lastPrice", "raw_price", ticker.LastPrice)
			continue
		}
		out[symbol] = Quote{Price: price, Decimal: strings.TrimSpace(ticker.LastPrice), Timestamp: time.UnixMilli(data.Time).Unix()}
	}
	for symbol := range wanted {
		if _, ok := out[symbol]; !ok {
			slog.Warn("provider symbol unavailable", "provider", "bybit", "symbol", symbol, "error", "symbol missing from spot ticker response")
		}
	}
	slog.Debug("provider batch completed", "provider", "bybit", "requested", len(wanted), "received", len(out), "duration", time.Since(started))
	if len(out) == 0 {
		return nil, fmt.Errorf("bybit: no requested symbols found in spot ticker response (%d requested, %d returned)", len(wanted), len(data.Result.List))
	}
	return out, nil
}
