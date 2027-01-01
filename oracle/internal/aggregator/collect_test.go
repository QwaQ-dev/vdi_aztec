package aggregator

import (
	"errors"
	"testing"

	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
)

func TestRecordProviderResultPreservesPartialQuotesAndError(t *testing.T) {
	got := map[string]map[string]providers.Quote{}
	errs := map[string]error{}
	wantErr := errors.New("one symbol unavailable")
	wantQuote := providers.Quote{Price: 123.45, Timestamp: 1700000000}

	recordProviderResult(got, errs, "twelve-data", map[string]providers.Quote{
		"EUR/USD": wantQuote,
	}, wantErr)

	if quote, ok := got["twelve-data"]["EUR/USD"]; !ok || quote != wantQuote {
		t.Fatalf("partial quote lost: got=%v, want=%+v", quote, wantQuote)
	}
	if !errors.Is(errs["twelve-data"], wantErr) {
		t.Fatalf("provider error not preserved: got=%v, want=%v", errs["twelve-data"], wantErr)
	}
}

func TestRecordProviderResultDoesNotCreateEmptyQuoteSet(t *testing.T) {
	got := map[string]map[string]providers.Quote{}
	errs := map[string]error{}
	recordProviderResult(got, errs, "twelve-data", nil, errors.New("quota exhausted"))
	if _, ok := got["twelve-data"]; ok {
		t.Fatal("empty quote set must not be recorded")
	}
	if errs["twelve-data"] == nil {
		t.Fatal("provider error was lost")
	}
}
