package providers

import (
	"context"
	"net/url"
	"strings"
)

type coingecko struct{}

func init() { Register(&coingecko{}) }

func (*coingecko) Name() string  { return "coingecko" }
func (*coingecko) Env() []string { return []string{"COINGECKO_API"} }

type cgItem struct {
	USD           *float64 `json:"usd"`
	LastUpdatedAt int64    `json:"last_updated_at"`
}

func (*coingecko) FetchPrices(ctx context.Context, ids []string) (map[string]Quote, error) {
	key, err := requireEnv("COINGECKO_API")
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
		if v.USD == nil {
			continue
		}

		out[id] = Quote{Price: *v.USD, Timestamp: v.LastUpdatedAt}
	}

	return out, nil
}
