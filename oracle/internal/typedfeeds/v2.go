package typedfeeds

// V2 helpers bind live typed-feed observations to the existing Attestation V2
// canonical CBOR/header/signature format. They deliberately do not coerce enum
// or randomness values into the legacy numeric price report format.

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
)

type V2Value struct {
	FeedID         string
	ValueType      string
	SchemaName     string
	SchemaVersion  uint8
	Schema         []byte // canonical deterministic CBOR schema document
	Value          any    // canonical deterministic CBOR value
	Manifest       any    // canonical deterministic CBOR provenance manifest
	ObservedAt     uint64
	IssuedAt       uint64
	ValidUntil     uint64
	RoundID        uint64
	OperatorSetID  uint32
	SourceCount    uint16
	AggregationID  uint8
	SourceVerified bool
}

// NewV2Value is the common constructor for custom typed feeds. It validates the
// feed identity and canonical-encodes schema, value and provenance before the
// runtime is allowed to build or sign a header.
func NewV2Value(feedID, valueType, schemaName string, schemaVersion uint8, schema, value any, observedAt uint64, sourceCount uint16, aggregationID uint8, manifest any) (V2Value, error) {
	if _, err := attestv2.FeedID(feedID); err != nil {
		return V2Value{}, err
	}
	if valueType == "" || schemaName == "" || schemaVersion == 0 || observedAt == 0 || sourceCount == 0 {
		return V2Value{}, errors.New("typedfeeds: incomplete V2 value metadata")
	}
	schemaCBOR, err := attestv2.EncodeCanonicalCBOR(schema)
	if err != nil {
		return V2Value{}, fmt.Errorf("typedfeeds: encode schema: %w", err)
	}
	if _, err := attestv2.EncodeCanonicalCBOR(value); err != nil {
		return V2Value{}, fmt.Errorf("typedfeeds: encode value: %w", err)
	}
	if _, err := attestv2.EncodeCanonicalCBOR(manifest); err != nil {
		return V2Value{}, fmt.Errorf("typedfeeds: encode manifest: %w", err)
	}
	return V2Value{FeedID: feedID, ValueType: valueType, SchemaName: schemaName, SchemaVersion: schemaVersion, Schema: schemaCBOR, Value: value, ObservedAt: observedAt, SourceCount: sourceCount, AggregationID: aggregationID, Manifest: manifest}, nil
}

// MarketStatusV2 produces a normalized enum value, never a numeric surrogate.
func MarketStatusV2(o MarketObservation) (V2Value, error) {
	allowed := map[MarketStatus]bool{PreMarket: true, Open: true, PostMarket: true, Closed: true, Halted: true, Unknown: true}
	if !allowed[o.Status] {
		return V2Value{}, fmt.Errorf("typedfeeds: invalid market status %q", o.Status)
	}
	schema := map[string]any{"feed_id": o.FeedID, "schema": "market_status", "schema_version": uint8(1), "type": "enum", "values": []string{"pre_market", "open", "post_market", "closed", "halted", "unknown"}}
	return NewV2Value(o.FeedID, ValueEnum, "market_status", 1, schema, string(o.Status), o.ObservedAt, 1, 0, map[string]any{"source": o.Source})
}

// DrandV2 preserves randomness bytes and the beacon proof metadata in the
// committed value. It refuses malformed hex and unverified beacons by default.
func DrandV2(o DrandObservation, requireVerified bool) (V2Value, error) {
	if o.Round == 0 || o.ChainHash == "" || o.Signature == "" {
		return V2Value{}, errors.New("typedfeeds: incomplete drand beacon")
	}
	if requireVerified && !o.Verified {
		return V2Value{}, errors.New("typedfeeds: drand beacon has not passed BLS verification")
	}
	randomness, err := hex.DecodeString(strings.TrimPrefix(o.Randomness, "0x"))
	if err != nil || len(randomness) == 0 {
		return V2Value{}, errors.New("typedfeeds: invalid drand randomness hex")
	}
	signature, err := hex.DecodeString(strings.TrimPrefix(o.Signature, "0x"))
	if err != nil || len(signature) == 0 {
		return V2Value{}, errors.New("typedfeeds: invalid drand signature hex")
	}
	prev := []byte{}
	if o.PreviousSignature != "" {
		prev, err = hex.DecodeString(strings.TrimPrefix(o.PreviousSignature, "0x"))
		if err != nil {
			return V2Value{}, errors.New("typedfeeds: invalid previous signature hex")
		}
	}
	schema := map[string]any{"feed_id": o.FeedID, "schema": "drand_beacon", "schema_version": uint8(1), "type": "object", "fields": []string{"randomness", "chain_hash", "round", "signature", "previous_signature", "verified"}}
	value := map[string]any{"randomness": randomness, "chain_hash": o.ChainHash, "round": o.Round, "signature": signature, "previous_signature": prev, "verified": o.Verified}
	manifest := map[string]any{"source": o.Source, "network": o.Network, "chain_hash": o.ChainHash, "round": o.Round}
	v, err := NewV2Value(o.FeedID, ValueObject, "drand_beacon", 1, schema, value, o.ObservedAt, 1, 0, manifest)
	if err != nil {
		return V2Value{}, err
	}
	v.SourceVerified = o.Verified
	return v, nil
}

// BuildHeader hashes schema/value/provenance exactly as V2 defines. The caller
// supplies issuance/expiry/round/operator-set metadata after feed validation.
func BuildHeader(v V2Value, network string, suite uint8) (attestv2.Header, error) {
	var h attestv2.Header
	if v.FeedID == "" || v.SourceCount == 0 || v.ObservedAt == 0 || v.ValidUntil <= v.IssuedAt || v.IssuedAt < v.ObservedAt {
		return h, errors.New("typedfeeds: invalid V2 observation/header metadata")
	}
	networkID, err := attestv2.NetworkID(network)
	if err != nil {
		return h, err
	}
	feedID, err := attestv2.FeedID(v.FeedID)
	if err != nil {
		return h, err
	}
	schemaHash, err := attestv2.SchemaHash(v.Schema)
	if err != nil {
		return h, err
	}
	valueCBOR, err := attestv2.EncodeCanonicalCBOR(v.Value)
	if err != nil {
		return h, err
	}
	valueHash, err := attestv2.ValueHash(schemaHash, valueCBOR)
	if err != nil {
		return h, err
	}
	manifestCBOR, err := attestv2.EncodeCanonicalCBOR(v.Manifest)
	if err != nil {
		return h, err
	}
	sourceCommitment, err := attestv2.SourceCommitment(manifestCBOR)
	if err != nil {
		return h, err
	}
	h = attestv2.Header{SuiteID: suite, NetworkID: networkID, FeedID: feedID, SchemaHash: schemaHash, ValueHash: valueHash,
		ObservedAt: v.ObservedAt, IssuedAt: v.IssuedAt, ValidUntil: v.ValidUntil, RoundID: v.RoundID,
		OperatorSetID: v.OperatorSetID, SourceCount: v.SourceCount, AggregationID: v.AggregationID, SourceCommitment: sourceCommitment}
	if _, err = h.Encode(); err != nil {
		return attestv2.Header{}, err
	}
	return h, nil
}

// SignHeader signs the common V2 header digest using the V2 domain-separated
// Grumpkin Schnorr profile. Every operator in a certificate signs this same header.
func SignHeader(secret *big.Int, h attestv2.Header) (attestv2.Signature, error) {
	digest, err := attestv2.HeaderDigest(h)
	if err != nil {
		return attestv2.Signature{}, err
	}
	return attestv2.SignDigest(secret, digest)
}

// MakeCertificate assembles signatures in stable operator-index order and runs
// the existing certificate verifier/encoder before returning wire bytes.
func MakeCertificate(set attestv2.OperatorSet, h attestv2.Header, signatures map[int]attestv2.Signature) ([]byte, error) {
	bitmap := make([]byte, (len(set.Operators)+7)/8)
	ordered := make([]attestv2.Signature, 0, len(signatures))
	indices := make([]int, 0, len(signatures))
	for i := range signatures {
		indices = append(indices, i)
	}
	for i := 0; i < len(indices); i++ {
		for j := i + 1; j < len(indices); j++ {
			if indices[j] < indices[i] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}
	for _, i := range indices {
		if i < 0 || i >= len(set.Operators) {
			return nil, fmt.Errorf("typedfeeds: signer index %d outside operator set", i)
		}
		bitmap[i/8] |= 1 << uint(i%8)
		ordered = append(ordered, signatures[i])
	}
	return attestv2.EncodeCertificate(set, attestv2.QuorumCertificate{Header: h, SignerBitmap: bitmap, Signatures: ordered})
}

// DecimalV2 returns a deterministic fixed-point integer schema/value. Price
// providers should supply a decimal string, never a float for protocol encoding.
func DecimalV2(feed, unit, decimalString string, decimals uint8) (V2Value, error) {
	return DecimalV2At(feed, unit, decimalString, decimals, 1)
}

func DecimalV2At(feed, unit, decimalString string, decimals uint8, observedAt uint64) (V2Value, error) {
	raw := strings.TrimSpace(decimalString)
	if strings.HasPrefix(raw, "-") || strings.HasPrefix(raw, "+") {
		return V2Value{}, errors.New("typedfeeds: decimal must be unsigned")
	}
	parts := strings.Split(raw, ".")
	if len(parts) > 2 || parts[0] == "" {
		return V2Value{}, errors.New("typedfeeds: invalid decimal format")
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	if len(frac) > int(decimals) {
		return V2Value{}, errors.New("typedfeeds: decimal precision exceeds schema")
	}
	for len(frac) < int(decimals) {
		frac += "0"
	}
	digits := parts[0] + frac
	for _, r := range digits {
		if r < '0' || r > '9' {
			return V2Value{}, errors.New("typedfeeds: invalid decimal digits")
		}
	}
	x, ok := new(big.Int).SetString(digits, 10)
	if !ok || x.Sign() <= 0 {
		return V2Value{}, errors.New("typedfeeds: invalid positive decimal")
	}
	if x.BitLen() > 64 {
		return V2Value{}, errors.New("typedfeeds: fixed-point value exceeds the V2 CBOR uint64 range")
	}
	schema := map[string]any{"type": "uint", "unit": unit, "scale": decimals}
	value := map[string]any{"scale": decimals, "value": x.Uint64()}
	return NewV2Value(feed, ValueDecimal, "uint", 1, schema, value, observedAt, 1, 0, nil)
}
