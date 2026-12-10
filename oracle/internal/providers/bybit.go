package providers

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

type bybit struct{}

func init() { Register(&bybit{}) }

func (*bybit) Name() string  { return "bybit" }
func (*bybit) Env() []string { return nil }

type bybitResponse struct {
	RetCode int    `json:"retCode"`
	RetMsg  string `json:"retMsg"`
	Time    int64  `json:"time"`

	Result struct {
		Category string `json:"category"`
		List     []struct {
			Symbol    string `json:"symbol"`
			LastPrice string `json:"lastPrice"`
		} `json:"list"`
	} `json:"result"`
}

func (*bybit) FetchPrices(ctx context.Context, symbols []string) (map[string]Quote, error) {
	out := make(map[string]Quote, len(symbols))

	for _, symbol := range symbols {
		q := url.Values{}
		q.Set("category", "spot")
		q.Set("symbol", symbol)

		var data bybitResponse

		if err := getJson(ctx, "https://api.bybit.com/v5/market/tickers?"+q.Encode(), nil, &data); err != nil {
			return nil, fmt.Errorf("bybit fetch %s: %w", symbol, err)
		}

		if data.RetCode != 0 {
			return nil, fmt.Errorf("bybit API error: %s", data.RetMsg)
		}

		if len(data.Result.List) == 0 {
			return nil, fmt.Errorf("bybit: no ticker for %s", symbol)
		}

		price, err := strconv.ParseFloat(data.Result.List[0].LastPrice, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid price for %s: %w", symbol, err)
		}

		out[symbol] = Quote{
			Price:     price,
			Timestamp: time.UnixMilli(data.Time).Unix(),
		}

	}
	return out, nil

}
