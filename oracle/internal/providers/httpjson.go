package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// httpJSON is a configurable adapter for simple REST/JSON price endpoints.
// Configuration is supplied through environment variables to keep secrets out
// of the feed definition:
//
//	VDI_HTTPJSON_URL       endpoint URL (may contain {symbol})
//	VDI_HTTPJSON_PATH      dot-separated JSON path to numeric price
//	VDI_HTTPJSON_SYMBOLS   optional comma-separated symbol=endpointSymbol map
//	VDI_HTTPJSON_HEADERS   optional comma-separated Header=Value pairs
//	VDI_HTTPJSON_TIMESTAMP optional dot-separated path to Unix timestamp
//
// If timestamp is absent, the fetch time is used (operators should prefer
// source timestamps whenever the API provides them).
type httpJSON struct {
	endpoint      string
	path          string
	symbols       map[string]string
	headers       map[string]string
	timestampPath string
}

func init()                     { Register(&httpJSON{}) }
func (*httpJSON) Name() string  { return "http-json" }
func (*httpJSON) Env() []string { return []string{"VDI_HTTPJSON_URL", "VDI_HTTPJSON_PATH"} }

func (p *httpJSON) FetchPrices(ctx context.Context, symbols []string) (map[string]Quote, error) {
	endpoint := os.Getenv("VDI_HTTPJSON_URL")
	path := os.Getenv("VDI_HTTPJSON_PATH")
	if endpoint == "" || path == "" {
		return nil, fmt.Errorf("http-json requires VDI_HTTPJSON_URL and VDI_HTTPJSON_PATH")
	}
	mapping := parsePairs(os.Getenv("VDI_HTTPJSON_SYMBOLS"))
	headers := parsePairs(os.Getenv("VDI_HTTPJSON_HEADERS"))
	tsPath := os.Getenv("VDI_HTTPJSON_TIMESTAMP")
	out := make(map[string]Quote, len(symbols))
	var failures []error
	for _, symbol := range symbols {
		remote := mapping[symbol]
		if remote == "" {
			remote = symbol
		}
		u := strings.ReplaceAll(endpoint, "{symbol}", url.PathEscape(remote))
		var payload any
		if err := getJson(ctx, u, headers, &payload); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", symbol, err))
			slog.Warn("provider symbol unavailable", "provider", "http-json", "symbol", symbol, "error", err)
			continue
		}
		v, err := jsonPath(payload, strings.ReplaceAll(path, "{symbol}", symbol))
		if err != nil {
			failures = append(failures, fmt.Errorf("%s price: %w", symbol, err))
			slog.Warn("provider symbol unavailable", "provider", "http-json", "symbol", symbol, "error", err)
			continue
		}
		price, err := asFloat(v)
		if err != nil || price <= 0 {
			if err == nil {
				err = fmt.Errorf("price must be positive, got %v", price)
			}
			failures = append(failures, fmt.Errorf("%s price: %w", symbol, err))
			slog.Warn("provider symbol unavailable", "provider", "http-json", "symbol", symbol, "error", err)
			continue
		}
		timestamp := time.Now().Unix()
		if tsPath != "" {
			tv, err := jsonPath(payload, tsPath)
			if err != nil {
				failures = append(failures, fmt.Errorf("%s timestamp: %w", symbol, err))
				continue
			}
			timestamp, err = strconv.ParseInt(asDecimal(tv), 10, 64)
			if err != nil || timestamp <= 0 {
				failures = append(failures, fmt.Errorf("%s: invalid Unix timestamp", symbol))
				continue
			}
		}
		out[symbol] = Quote{Price: price, Decimal: asDecimal(v), Timestamp: timestamp}
	}
	if len(out) == 0 && len(failures) > 0 {
		return nil, fmt.Errorf("http-json: all %d symbol requests failed: %w", len(failures), errors.Join(failures...))
	}
	return out, nil
}

func parsePairs(raw string) map[string]string {
	out := map[string]string{}
	for _, part := range strings.Split(raw, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok && k != "" {
			out[k] = v
		}
	}
	return out
}

func jsonPath(root any, path string) (any, error) {
	cur := root
	for _, part := range strings.Split(strings.Trim(path, "."), ".") {
		if part == "" {
			continue
		}
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("path segment %q: expected object", part)
		}
		cur, ok = m[part]
		if !ok {
			return nil, fmt.Errorf("path segment %q not found", part)
		}
	}
	return cur, nil
}

func asFloat(v any) (float64, error) {
	switch x := v.(type) {
	case float64:
		return x, nil
	case json.Number:
		return x.Float64()
	case string:
		return strconv.ParseFloat(x, 64)
	default:
		return 0, fmt.Errorf("expected number/string, got %T", v)
	}
}

// asDecimal preserves the JSON/string representation where possible. Float64
// fallback is explicitly a compatibility path for custom endpoints.
func asDecimal(v any) string {
	switch x := v.(type) {
	case json.Number:
		return x.String()
	case string:
		return strings.TrimSpace(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return ""
	}
}
