package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
)

// finnhub supports US-stock quotes through /quote and FX rates through
// /forex/rates. Finnhub documents /quote as a US-stock endpoint; sending
// BASE/QUOTE FX symbols to /quote is not a valid Forex integration.
type finnhub struct {
	baseURL string
}

func init()                    { Register(&finnhub{baseURL: "https://finnhub.io/api/v1"}) }
func (*finnhub) Name() string  { return "finnhub" }
func (*finnhub) Env() []string { return []string{"FINNHUB_API_KEY"} }

func (p *finnhub) FetchPrices(ctx context.Context, symbols []string) (map[string]Quote, error) {
	key := providerAPIKey("FINNHUB_API_KEY")
	if key == "" {
		return nil, providerKeyError("finnhub", "FINNHUB_API_KEY")
	}
	baseURL := strings.TrimRight(p.baseURL, "/")
	if baseURL == "" {
		baseURL = "https://finnhub.io/api/v1"
	}

	out := make(map[string]Quote, len(symbols))
	var failures []error
	fxByBase := make(map[string][]string)
	for _, symbol := range symbols {
		base, quote, ok := splitFXSymbol(symbol)
		if ok {
			fxByBase[base] = append(fxByBase[base], quote)
			continue
		}
		q, err := fetchFinnhubStockQuote(ctx, baseURL, key, symbol)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", symbol, err))
			slog.Warn("provider symbol unavailable", "provider", "finnhub", "symbol", symbol, "error", err)
			continue
		}
		out[symbol] = q
	}

	// One /forex/rates request returns all quote currencies for a given base.
	// This avoids incorrectly calling /quote once per FX pair.
	for base, quoteCurrencies := range fxByBase {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		rates, fetchedAt, err := fetchFinnhubForexRates(ctx, baseURL, key, base)
		if err != nil {
			for _, quote := range quoteCurrencies {
				symbol := base + "/" + quote
				failures = append(failures, fmt.Errorf("%s: %w", symbol, err))
				slog.Warn("provider symbol unavailable", "provider", "finnhub", "symbol", symbol, "endpoint", "/forex/rates", "error", err)
			}
			continue
		}
		for _, quote := range quoteCurrencies {
			symbol := base + "/" + quote
			q, ok := rates[strings.ToUpper(quote)]
			if !ok || q.Price <= 0 {
				failures = append(failures, fmt.Errorf("%s: Finnhub forex/rates response has no quote currency %s", symbol, quote))
				slog.Warn("provider symbol unavailable", "provider", "finnhub", "symbol", symbol, "error", "quote currency missing from forex/rates response")
				continue
			}
			q.Timestamp = fetchedAt
			out[symbol] = q
			slog.Debug("provider quote parsed", "provider", "finnhub", "symbol", symbol, "price", q.Price, "timestamp", fetchedAt)
		}
	}

	if len(out) == 0 && len(failures) > 0 {
		return nil, fmt.Errorf("finnhub: all %d symbol requests failed: %w", len(failures), errors.Join(failures...))
	}
	return out, nil
}

func splitFXSymbol(symbol string) (base, quote string, ok bool) {
	parts := strings.Split(strings.TrimSpace(symbol), "/")
	if len(parts) != 2 {
		return "", "", false
	}
	base, quote = strings.ToUpper(strings.TrimSpace(parts[0])), strings.ToUpper(strings.TrimSpace(parts[1]))
	if len(base) != 3 || len(quote) != 3 || base == quote {
		return "", "", false
	}
	return base, quote, true
}

func fetchFinnhubStockQuote(ctx context.Context, baseURL, key, symbol string) (Quote, error) {
	q := url.Values{}
	q.Set("symbol", symbol)
	var data struct {
		Current   json.RawMessage `json:"c"`
		Timestamp int64           `json:"t"`
		Error     string          `json:"error"`
	}
	endpoint := baseURL + "/quote?" + q.Encode()
	started := time.Now()
	slog.Debug("provider request", "provider", "finnhub", "endpoint", "/quote", "symbol", symbol)
	if err := getJson(ctx, endpoint, map[string]string{"X-Finnhub-Token": key}, &data); err != nil {
		slog.Debug("provider response failed", "provider", "finnhub", "endpoint", "/quote", "symbol", symbol, "duration", time.Since(started), "error", err)
		return Quote{}, err
	}
	slog.Debug("provider response", "provider", "finnhub", "endpoint", "/quote", "symbol", symbol, "duration", time.Since(started), "timestamp", data.Timestamp)
	if data.Error != "" {
		return Quote{}, errors.New(data.Error)
	}
	price, decimal, parseErr := parseDecimalRaw(data.Current)
	if parseErr != nil || price <= 0 || data.Timestamp <= 0 {
		return Quote{}, errors.New("no valid current quote (market may be closed, symbol unsupported, or no entitlement)")
	}
	if time.Unix(data.Timestamp, 0).After(time.Now().Add(30 * time.Second)) {
		return Quote{}, errors.New("quote timestamp is in the future")
	}
	return Quote{Price: price, Decimal: decimal, Timestamp: data.Timestamp}, nil
}

func fetchFinnhubForexRates(ctx context.Context, baseURL, key, base string) (map[string]Quote, int64, error) {
	q := url.Values{}
	q.Set("base", base)
	endpoint := baseURL + "/forex/rates?" + q.Encode()
	var data struct {
		Base  string                     `json:"base"`
		Quote map[string]json.RawMessage `json:"quote"`
		Error string                     `json:"error"`
	}
	started := time.Now()
	slog.Debug("provider request", "provider", "finnhub", "endpoint", "/forex/rates", "base", base)
	if err := getJson(ctx, endpoint, map[string]string{"X-Finnhub-Token": key}, &data); err != nil {
		slog.Debug("provider response failed", "provider", "finnhub", "endpoint", "/forex/rates", "base", base, "duration", time.Since(started), "error", err)
		return nil, 0, err
	}
	slog.Debug("provider response", "provider", "finnhub", "endpoint", "/forex/rates", "base", base, "response_base", data.Base, "quote_count", len(data.Quote), "duration", time.Since(started))
	if data.Error != "" {
		return nil, 0, errors.New(data.Error)
	}
	if len(data.Quote) == 0 {
		return nil, 0, errors.New("empty forex/rates quote map (check Finnhub Forex entitlement)")
	}
	if data.Base != "" && !strings.EqualFold(data.Base, base) {
		return nil, 0, fmt.Errorf("unexpected response base %q, requested %q", data.Base, base)
	}
	out := make(map[string]Quote, len(data.Quote))
	for currency, raw := range data.Quote {
		price, decimal, err := parseDecimalRaw(raw)
		if err == nil && price > 0 {
			out[strings.ToUpper(currency)] = Quote{Price: price, Decimal: decimal}
		}
	}
	return out, time.Now().Unix(), nil
}
