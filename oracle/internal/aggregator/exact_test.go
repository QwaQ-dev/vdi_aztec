package aggregator

import (
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
	"testing"
	"time"
)

func TestAggregateExactKeepsSubFloatPrecisionAndMedianDeterministic(t *testing.T) {
	now := time.Unix(1800000000, 0)
	f := config.Feed{ID: "X/USD", Decimals: 12, MaxAge: time.Minute, MinSources: 3, MaxDeviationPct: 1}
	qs := []Labeled{
		{Provider: "a", Quote: providers.Quote{Price: 1, Decimal: "1.000000000001", Timestamp: now.Unix()}},
		{Provider: "b", Quote: providers.Quote{Price: 1, Decimal: "1.000000000002", Timestamp: now.Unix()}},
		{Provider: "c", Quote: providers.Quote{Price: 1, Decimal: "1.000000000003", Timestamp: now.Unix()}},
	}
	got := AggregateExact(f, qs, now)
	if got.Status != OK || got.Decimal != "1.000000000002" {
		t.Fatalf("got status=%s decimal=%q note=%s", got.Status, got.Decimal, got.Note)
	}
}

func TestAggregateExactRejectsMissingDecimalInsteadOfFloatFallback(t *testing.T) {
	now := time.Unix(1800000000, 0)
	f := config.Feed{ID: "X/USD", Decimals: 8, MaxAge: time.Minute, MinSources: 1}
	got := AggregateExact(f, []Labeled{{Provider: "missing", Quote: providers.Quote{Price: 12.5, Timestamp: now.Unix()}}}, now)
	if got.Status != NoData {
		t.Fatalf("status=%s, want no_data", got.Status)
	}
	if got.Note == "" {
		t.Fatal("missing exact decimal should be diagnosed")
	}
}

func TestAggregateExactFiltersOutlierUsingExactDecimal(t *testing.T) {
	now := time.Unix(1800000000, 0)
	f := config.Feed{ID: "X/USD", Decimals: 4, MaxAge: time.Minute, MinSources: 2, MaxDeviationPct: 2}
	qs := []Labeled{
		{Provider: "a", Quote: providers.Quote{Price: 100, Decimal: "100.00000000000000001", Timestamp: now.Unix()}},
		{Provider: "b", Quote: providers.Quote{Price: 100, Decimal: "100.00000000000000002", Timestamp: now.Unix()}},
		{Provider: "c", Quote: providers.Quote{Price: 1000, Decimal: "1000", Timestamp: now.Unix()}},
	}
	got := AggregateExact(f, qs, now)
	if got.Status != OK || got.Decimal != "100.0000" || len(got.Used) != 2 {
		t.Fatalf("got=%+v", got)
	}
}
