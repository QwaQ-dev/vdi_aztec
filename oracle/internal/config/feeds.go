package config

import "time"

type Group string

const (
	Crypto Group = "crypto"
	Stock  Group = "stock"
	ETF    Group = "etf"
	Forex  Group = "forex"
)

type Feed struct {
	ID              string
	Group           Group
	Sources         map[string]string
	Decimals        int
	DeviationPct    float64
	Heartbeat       time.Duration
	MaxAge          time.Duration
	MaxDeviationPct float64
	MinSources      int
}

func CryptoFeed(id, coingeckoID, cmcSymbol, bybitSymbol string) Feed {
	return Feed{
		ID:       id,
		Group:    Crypto,
		Decimals: 8,
		Sources: map[string]string{
			"coingecko":     coingeckoID,
			"coinmarketcap": cmcSymbol,
			"bybit":         bybitSymbol,
		},
		DeviationPct:    0.5,
		Heartbeat:       time.Hour,
		MaxAge:          10 * time.Minute,
		MaxDeviationPct: 3,
		MinSources:      2,
	}
}

var Feeds = []Feed{
	CryptoFeed("BTC/USD", "bitcoin", "BTC", "BTCUSDT"),
	CryptoFeed("ETH/USD", "ethereum", "ETH", "ETHUSDT"),
}
