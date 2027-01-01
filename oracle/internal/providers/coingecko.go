package providers

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
)

type coingecko struct{}

func init() { Register(&coingecko{}) }

func (*coingecko) Name() string  { return "coingecko" }
func (*coingecko) Env() []string { return []string{"COINGECKO_API_KEY"} }

type cgItem struct {
	USD           json.RawMessage `json:"usd"`
	LastUpdatedAt int64           `json:"last_updated_at"`
}

func (*coingecko) FetchPrices(ctx context.Context, ids []string) (map[string]Quote, error) {
	key, err := requireEnv("COINGECKO_API_KEY")
	if err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Set("ids", strings.Join(ids, ","))
	q.Set("vs_currencies", "usd")
	q.Set("include_last_updated_at", "true")

	var data map[string]cgItem
	err = getJson(ctx, "https://api.coingecko.com/api/v3/simple/price?"+q.Encode(), map[string]string{"x-cg-demo-api-key": key}, &data)
	if err != nil {
		return nil, err
	}

	out := make(map[string]Quote, len(data))
	for id, v := range data {
		price, decimal, err := parseDecimalRaw(v.USD)
		if err != nil || price <= 0 {
			continue
		}
		out[id] = Quote{Price: price, Decimal: decimal, Timestamp: v.LastUpdatedAt}
	}

	return out, nil
}
