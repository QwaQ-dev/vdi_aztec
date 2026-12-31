package config

import (
	"os"
	"testing"
)

func TestLoadFeeds(t *testing.T) {
	path := t.TempDir() + "/feeds.yaml"
	data := []byte("feeds:\n  - id: BTC/USD\n    group: crypto\n    decimals: 8\n    min_sources: 2\n    max_age: 5m\n    sources:\n      - provider: bybit\n        symbol: BTCUSDT\n      - provider: coingecko\n        symbol: bitcoin\n")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	feeds, err := LoadFeeds(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(feeds) != 1 || feeds[0].Sources["bybit"] != "BTCUSDT" || feeds[0].MaxAge.String() != "5m0s" {
		t.Fatalf("unexpected feeds: %+v", feeds)
	}
}
func TestLoadFeedsRejectDuplicateID(t *testing.T) {
	path := t.TempDir() + "/feeds.yaml"
	data := []byte("feeds:\n  - id: BTC\n    decimals: 8\n    sources: [{provider: bybit, symbol: BTC}]\n  - id: BTC\n    decimals: 8\n    sources: [{provider: bybit, symbol: BTC}]\n")
	_ = os.WriteFile(path, data, 0600)
	if _, err := LoadFeeds(path); err == nil {
		t.Fatal("expected duplicate feed id error")
	}
}
