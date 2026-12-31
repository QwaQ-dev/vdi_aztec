// Package typedfeeds contains non-price observations. These values must use
// Attestation V2 typed schemas and must never be forced through the legacy
// numeric-price aggregator.
package typedfeeds

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type MarketStatus string

const (
	PreMarket  MarketStatus = "pre_market"
	Open       MarketStatus = "open"
	PostMarket MarketStatus = "post_market"
	Closed     MarketStatus = "closed"
	Halted     MarketStatus = "halted"
	Unknown    MarketStatus = "unknown"
)

type MarketObservation struct {
	FeedID     string       `json:"feed_id"`
	Status     MarketStatus `json:"status"`
	ObservedAt uint64       `json:"observed_at"`
	Source     string       `json:"source"`
	RawStatus  string       `json:"raw_status"`
}

type marketResponse struct {
	Exchanges  json.RawMessage `json:"exchanges"`
	Currencies json.RawMessage `json:"currencies"`
}

// lookupStatus accepts both historical object responses and the array response
// now emitted by the provider. Array records are matched by their explicit
// exchange identifier; positional matching is deliberately forbidden.
func lookupStatus(raw json.RawMessage, key string) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	key = strings.ToLower(strings.TrimSpace(key))

	// The provider currently returns an array of exchange objects. Decode each
	// object as raw fields so optional/new fields (such as `mic`) cannot make
	// the whole record incompatible with our DTO.
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entries); err == nil {
		for _, entry := range entries {
			matches := false
			for _, field := range []string{"id", "name", "code", "mic", "exchange", "symbol"} {
				var value string
				if err := json.Unmarshal(entry[field], &value); err != nil {
					continue
				}
				value = strings.ToLower(strings.TrimSpace(value))
				if value == key || (key == "nyse" && value == "xnys") || (key == "nasdaq" && value == "xnas") || (key == "lse" && value == "xlon") {
					matches = true
					break
				}
			}
			if !matches {
				continue
			}
			var status string
			if err := json.Unmarshal(entry["status"], &status); err == nil && strings.TrimSpace(status) != "" {
				return strings.ToLower(strings.TrimSpace(status))
			}
			var isOpen bool
			if err := json.Unmarshal(entry["isOpen"], &isOpen); err == nil {
				if isOpen {
					return "open"
				}
				return "closed"
			}
			if err := json.Unmarshal(entry["is_open"], &isOpen); err == nil {
				if isOpen {
					return "open"
				}
				return "closed"
			}
		}
		return ""
	}

	// Retain compatibility with the provider's older keyed-object response.
	var byKey map[string]json.RawMessage
	if err := json.Unmarshal(raw, &byKey); err != nil {
		return ""
	}
	for name, value := range byKey {
		if strings.ToLower(strings.TrimSpace(name)) != key {
			continue
		}
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(value, &entry); err != nil {
			return ""
		}
		var status string
		if err := json.Unmarshal(entry["status"], &status); err == nil && status != "" {
			return strings.ToLower(strings.TrimSpace(status))
		}
		var isOpen bool
		if err := json.Unmarshal(entry["isOpen"], &isOpen); err == nil {
			if isOpen {
				return "open"
			}
			return "closed"
		}
	}
	return ""
}

// FetchMarketStatus reads the provider's explicit live session status. It does
// not infer a halt from a missing price or from the calendar being open.
func FetchMarketStatus(ctx context.Context, feedID string) (MarketObservation, error) {
	var exchange string
	switch feedID {
	case "NYSE/MARKET_STATUS":
		exchange = "nyse"
	case "NASDAQ/MARKET_STATUS":
		exchange = "nasdaq"
	case "LSE/MARKET_STATUS":
		exchange = "lse"
	case "FOREX/MARKET_STATUS":
		exchange = "fx"
	default:
		return MarketObservation{}, fmt.Errorf("unknown market-status feed %q", feedID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.isthemarketopen.com/api/v1/status.json?exchange="+exchange, nil)
	if err != nil {
		return MarketObservation{}, fmt.Errorf("market status request: %w", err)
	}
	req.Header.Set("User-Agent", "VDI-Oracle/0.3.0 (+https://github.com/QwaQ-dev/vdi_aztec)")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return MarketObservation{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return MarketObservation{}, fmt.Errorf("market status HTTP %d", resp.StatusCode)
	}
	responseBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return MarketObservation{}, fmt.Errorf("read market status response: %w", err)
	}
	var body marketResponse
	if err := json.Unmarshal(responseBytes, &body); err != nil {
		return MarketObservation{}, fmt.Errorf("decode market status response: %w; body=%s", err, truncateMarketBody(responseBytes))
	}
	raw := ""
	if exchange == "fx" {
		raw = lookupStatus(body.Currencies, "fx")
	} else {
		raw = lookupStatus(body.Exchanges, exchange)
	}
	if raw == "" {
		return MarketObservation{}, fmt.Errorf("provider did not return status for %s; response=%s", exchange, truncateMarketBody(responseBytes))
	}
	var status MarketStatus
	switch strings.ToLower(raw) {
	case "open":
		status = Open
	case "pre":
		status = PreMarket
	case "post":
		status = PostMarket
	case "lunch":
		status = Open
	case "overnight":
		status = PostMarket
	case "halt", "halted":
		status = Halted
	case "closed", "pause":
		status = Closed
	default:
		status = Unknown
	}
	return MarketObservation{FeedID: feedID, Status: status, ObservedAt: uint64(time.Now().Unix()), Source: "isthemarketopen.com", RawStatus: raw}, nil
}

// truncateMarketBody keeps diagnostics useful without allowing an upstream
// response to flood operator logs. The endpoint is public, but the bound is
// retained as a general defensive measure.
func truncateMarketBody(body []byte) string {
	const max = 2048
	if len(body) > max {
		return string(body[:max]) + "…"
	}
	return string(body)
}
