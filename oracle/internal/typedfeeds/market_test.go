package typedfeeds

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
)

func TestLookupStatusSupportsObjectAndArrayPayloads(t *testing.T) {
	tests := []struct {
		name     string
		exchange string
		raw      string
		want     string
	}{
		{name: "legacy object", exchange: "nyse", raw: `{"nyse":{"status":"open"}}`, want: "open"},
		{name: "array exchange id", exchange: "nyse", raw: `[{"id":"nyse","status":"pre"}]`, want: "pre"},
		{name: "array MIC", exchange: "nyse", raw: `[{"code":"XNYS","isOpen":true}]`, want: "open"},
		{name: "array named exchange", exchange: "nyse", raw: `[{"name":"NYSE","isOpen":false}]`, want: "closed"},
		{name: "actual provider NYSE payload", exchange: "nyse", raw: `[{"id":"nyse","name":"New York Stock Exchange","mic":"XNYS","status":"open","isOpen":true,"isTradingExtended":false,"nextSessionChange":"2026-12-30T20:00:00-05:00"}]`, want: "open"},
		{name: "actual provider NASDAQ payload", exchange: "nasdaq", raw: `[{"id":"nasdaq","name":"Nasdaq Stock Market","mic":"XNAS","status":"open","isOpen":true}]`, want: "open"},
		{name: "explicit false is closed", exchange: "nyse", raw: `[{"id":"nyse","isOpen":false}]`, want: "closed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lookupStatus(json.RawMessage(tt.raw), tt.exchange); got != tt.want {
				t.Fatalf("lookupStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateNumericProposalAppliesQuorumTolerance(t *testing.T) {
	local, err := DecimalV2At("BTC/USD", "USD", "100.20", 2, 1_800_000_000)
	if err != nil {
		t.Fatal(err)
	}
	local.SourceCount = 2
	local.AggregationID = 1
	local.Manifest = map[string]any{"sources": []string{"bybit", "coingecko"}, "source_count": 2, "aggregation": "vdi_median_deviation_v1"}
	definition := FeedDefinition{ID: "BTC/USD", Category: CategoryNumeric, Decimals: 2, MinSources: 2, QuorumToleranceBPS: 50}
	proposal := NumericProposal{Scale: 2, Value: 10_000, Sources: []string{"bybit", "coingecko"}, SourceCount: 2, Aggregation: "vdi_median_deviation_v1"}
	valueCBOR, err := attestv2.EncodeCanonicalCBOR(map[string]any{"scale": uint8(2), "value": uint64(10_000)})
	if err != nil {
		t.Fatal(err)
	}
	schemaHash, err := attestv2.SchemaHash(local.Schema)
	if err != nil {
		t.Fatal(err)
	}
	valueHash, err := attestv2.ValueHash(schemaHash, valueCBOR)
	if err != nil {
		t.Fatal(err)
	}
	manifestCBOR, err := attestv2.EncodeCanonicalCBOR(map[string]any{"sources": proposal.Sources, "source_count": 2, "aggregation": proposal.Aggregation})
	if err != nil {
		t.Fatal(err)
	}
	sourceCommitment, err := attestv2.SourceCommitment(manifestCBOR)
	if err != nil {
		t.Fatal(err)
	}
	header := attestv2.Header{SchemaHash: schemaHash, ValueHash: valueHash, SourceCommitment: sourceCommitment, SourceCount: 2, AggregationID: 1, ObservedAt: 1_800_000_000}
	if err := validateNumericProposal(definition, local, header, proposal, 2*time.Minute); err != nil {
		t.Fatalf("within-tolerance observation rejected: %v", err)
	}
	local.ObservedAt = header.ObservedAt + 90
	if err := validateNumericProposal(definition, local, header, proposal, 2*time.Minute); err != nil {
		t.Fatalf("independent observations within max-age skew rejected: %v", err)
	}
	local.ObservedAt = header.ObservedAt + 121
	if err := validateNumericProposal(definition, local, header, proposal, 2*time.Minute); err == nil {
		t.Fatal("observation timestamp skew beyond max-age was accepted")
	}
	local.ObservedAt = header.ObservedAt
	local.Value = map[string]any{"scale": uint8(2), "value": uint64(10_100)}
	if err := validateNumericProposal(definition, local, header, proposal, 2*time.Minute); err == nil {
		t.Fatal("observation outside tolerance was accepted")
	}
}

func TestDrandRoundContextPinsPeerObservation(t *testing.T) {
	ctx := withDrandRound(context.Background(), 12345)
	if got := drandRoundFromContext(ctx); got != 12345 {
		t.Fatalf("drandRoundFromContext() = %d, want 12345", got)
	}
	if got := drandRoundFromContext(context.Background()); got != 0 {
		t.Fatalf("missing drand round = %d, want 0", got)
	}
}

func TestDefaultRegistryPreservesForexUnitAndFeedSpecificMaxAge(t *testing.T) {
	registry, err := NewDefaultRegistry([]config.Feed{{
		ID: "CHF/USD", Group: config.Forex, Decimals: 8, MinSources: 1,
		MaxAge: 20 * time.Minute, MaxDeviationPct: 2, DeviationPct: 0.25,
		Sources: map[string]string{"twelve-data": "CHF/USD"},
	}}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	definition, _, ok := registry.Resolve("CHF/USD")
	if !ok {
		t.Fatal("CHF/USD was not registered")
	}
	if definition.Unit != "USD" {
		t.Fatalf("CHF/USD unit = %q, want USD per CHF", definition.Unit)
	}
	if definition.MaxAgeSeconds != uint64((20*time.Minute)/time.Second) {
		t.Fatalf("CHF/USD max age = %d seconds, want 1200", definition.MaxAgeSeconds)
	}
}
