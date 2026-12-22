// genvectors writes spec/vectors.json. Run from the repo root:
//
//	go run ./oracle/cmd/genvectors > spec/vectors.json
//
// The output is normative test data for Go, TypeScript and Noir. The Go tests in
// internal/attest re-check every field; Noir checks digest + signature via nargo.
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

// TEST ONLY key. Never use outside test vectors.
const testSecretKey = "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"

type att struct {
	Version       uint8  `json:"version"`
	FeedID        string `json:"feed_id"`
	Value         string `json:"value"`
	Decimals      uint8  `json:"decimals"`
	ObservedAt    uint64 `json:"observed_at"`
	IssuedAt      uint64 `json:"issued_at"`
	ValidUntil    uint64 `json:"valid_until"`
	RoundID       uint64 `json:"round_id"`
	SourceCount   uint8  `json:"source_count"`
	SpreadBps     uint32 `json:"spread_bps"`
	OperatorSetID uint32 `json:"operator_set_id"`
}

type input struct {
	Feed      string `json:"feed"`
	Price     string `json:"price"`
	SpreadPct string `json:"spread_pct"`
}

type sig struct {
	S string `json:"s"`
	E string `json:"e"`
}

type validVec struct {
	Name        string `json:"name"`
	Input       input  `json:"input"`
	Attestation att    `json:"attestation"`
	PayloadHex  string `json:"payload_hex"`
	PayloadLen  int    `json:"payload_len"`
	DigestHex   string `json:"digest_hex"`
	Signature   sig    `json:"signature"`
}

type invalidVec struct {
	Name   string `json:"name"`
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

type out struct {
	Format         string        `json:"format"`
	DomainHex      string        `json:"domain_hex"`
	PayloadLen     int           `json:"payload_len"`
	TestKey        map[string]string `json:"test_key"`
	FeedIDs        []any         `json:"feed_ids"`
	PriceRounding  []any         `json:"price_rounding"`
	SpreadRounding []any         `json:"spread_rounding"`
	Valid          []validVec    `json:"valid"`
	Invalid        []invalidVec  `json:"invalid"`
}

func h32(x *big.Int) string { return fmt.Sprintf("0x%064x", x) }

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func pf(s string) float64 { return must(strconv.ParseFloat(s, 64)) }

func main() {
	sk, _ := new(big.Int).SetString(testSecretKey[2:], 16)
	pk := attest.SchnorrPublicKey(sk)

	type def struct {
		name, feed, price, spread string
		dec                       uint8
		mut                       func(*attest.Attestation)
	}
	defs := []def{
		{"eth_usd_basic", "ETH/USD", "3200.0", "0.12", 8, nil},
		{"btc_usd_basic", "BTC/USD", "97500.25", "0.05", 8, func(a *attest.Attestation) { a.RoundID = 10043 }},
		{"max_values", "ETH/USD", "3200.0", "0.12", 8, func(a *attest.Attestation) {
			a.SourceCount = 255
			a.ObservedAt, a.IssuedAt, a.ValidUntil = math.MaxUint64-2, math.MaxUint64-1, math.MaxUint64
			a.RoundID = math.MaxUint64
			a.OperatorSetID = math.MaxUint32
		}},
		{"zero_spread_one_source", "ETH/USD", "3200.0", "0.0", 8, func(a *attest.Attestation) { a.SourceCount = 1 }},
	}

	res := out{
		Format:     "vdi-attestation-v1",
		DomainHex:  "5644492d4154544553542d5631000000",
		PayloadLen: attest.PayloadLen,
		TestKey: map[string]string{
			"secret_key": testSecretKey + " (TEST ONLY)",
			"pub_x":      h32(pk.X),
			"pub_y":      h32(pk.Y),
		},
	}

	for _, f := range []string{"ETH/USD", "BTC/USD"} {
		id := attest.FeedID(f)
		res.FeedIDs = append(res.FeedIDs, map[string]string{"feed": f, "feed_id": "0x" + hex.EncodeToString(id[:])})
	}
	for _, r := range []struct {
		p string
		d uint8
	}{{"0.5", 0}, {"1.5", 0}, {"2.5", 0}, {"3.5", 0}, {"0.125", 2}, {"0.375", 2}, {"3200.0", 8}} {
		res.PriceRounding = append(res.PriceRounding, map[string]any{
			"price": r.p, "decimals": r.d, "value": must(attest.PriceToValue(pf(r.p), r.d)).String()})
	}
	for _, s := range []string{"0.0", "0.125", "0.12", "0.005", "0.015"} {
		res.SpreadRounding = append(res.SpreadRounding, map[string]any{
			"spread_pct": s, "spread_bps": must(attest.SpreadPctToBps(pf(s)))})
	}

	for _, d := range defs {
		a := attest.Attestation{
			Version: 1, FeedID: attest.FeedID(d.feed), Decimals: d.dec,
			ObservedAt: 1796640000, IssuedAt: 1796640003, ValidUntil: 1796640060,
			RoundID: 10042, SourceCount: 3, OperatorSetID: 1,
		}
		a.Value = must(attest.PriceToValue(pf(d.price), d.dec))
		a.SpreadBps = must(attest.SpreadPctToBps(pf(d.spread)))
		if d.mut != nil {
			d.mut(&a)
		}
		payload := must(a.Encode())
		digest := must(attest.Digest(payload))
		s, e, err := attest.SchnorrSign(sk, digest)
		if err != nil {
			panic(err)
		}
		res.Valid = append(res.Valid, validVec{
			Name:  d.name,
			Input: input{Feed: d.feed, Price: d.price, SpreadPct: d.spread},
			Attestation: att{
				Version: a.Version, FeedID: "0x" + hex.EncodeToString(a.FeedID[:]), Value: a.Value.String(),
				Decimals: a.Decimals, ObservedAt: a.ObservedAt, IssuedAt: a.IssuedAt, ValidUntil: a.ValidUntil,
				RoundID: a.RoundID, SourceCount: a.SourceCount, SpreadBps: a.SpreadBps, OperatorSetID: a.OperatorSetID,
			},
			PayloadHex: hex.EncodeToString(payload),
			PayloadLen: len(payload),
			DigestHex:  h32(digest),
			Signature:  sig{S: h32(s), E: h32(e)},
		})
	}

	res.Invalid = []invalidVec{
		{"value_overflow_u128", "value", "value >= 2^128"},
		{"version_not_1", "version", "version != 1"},
		{"valid_until_before_issued_at", "valid_until", "valid_until <= issued_at"},
		{"issued_at_before_observed_at", "issued_at", "issued_at < observed_at"},
		{"zero_value", "value", "value == 0"},
		{"zero_sources", "source_count", "source_count == 0"},
		{"negative_or_nan_price", "price", "price <= 0, NaN or Inf"},
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(res); err != nil {
		panic(err)
	}
}
