package providers

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"strings"
	"time"
)

type coinmarketcap struct{}

func init() { Register(&coinmarketcap{}) }

func (*coinmarketcap) Name() string  { return "coinmarketcap" }
func (*coinmarketcap) Env() []string { return []string{"COINMARKETCAP_API_KEY"} }

type cmcEntry struct {
	Cmcrank *int `json:"cmc_rank"`
	Quote   struct {
		USD struct {
			Price       json.RawMessage `json:"price"`
			LastUpdated string          `json:"last_updated"`
		} `json:"USD"`
	} `json:"quote"`
}

func (*coinmarketcap) FetchPrices(ctx context.Context, symbols []string) (map[string]Quote, error) {
	key, err := requireEnv("COINMARKETCAP_API_KEY")
	if err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Set("symbol", strings.Join(symbols, ","))
	q.Set("convert", "USD")

	var resp struct {
		Data map[string]json.RawMessage `json:"data"`
	}

	err = getJson(ctx, "https://pro-api.coinmarketcap.com/v2/cryptocurrency/quotes/latest?"+q.Encode(), map[string]string{"X-CMC_PRO_API_KEY": key}, &resp)
	if err != nil {
		return nil, err
	}

	out := make(map[string]Quote, len(resp.Data))

	for symbol, raw := range resp.Data {
		var list []cmcEntry
		if err := json.Unmarshal(raw, &list); err != nil {
			var one cmcEntry
			if err := json.Unmarshal(raw, &one); err != nil {
				continue
			}

			list = []cmcEntry{one}
		}

		var best *cmcEntry
		bestRank := math.MaxInt

		for i := range list {
			e := &list[i]
			price, _, parseErr := parseDecimalRaw(e.Quote.USD.Price)
			if parseErr != nil || price <= 0 {
				continue
			}
			rank := math.MaxInt
			if e.Cmcrank != nil {
				rank = *e.Cmcrank
			}
			if best == nil || rank < bestRank {
				best, bestRank = e, rank
			}
		}

		if best == nil {
			continue
		}

		t, err := time.Parse(time.RFC3339, best.Quote.USD.LastUpdated)
		if err != nil {
			continue
		}
		price, decimal, parseErr := parseDecimalRaw(best.Quote.USD.Price)
		if parseErr != nil || price <= 0 {
			continue
		}
		out[symbol] = Quote{Price: price, Decimal: decimal, Timestamp: t.Unix()}
	}

	return out, nil
}
