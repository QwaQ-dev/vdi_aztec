package attest

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/big"
)

const (
	Version    = 1
	PayloadLen = 107
)

// domain tag "VDI-ATTEST-V1" zero-padded to 16 bytes
var domain = [16]byte{'V', 'D', 'I', '-', 'A', 'T', 'T', 'E', 'S', 'T', '-', 'V', '1'}

type Attestation struct {
	Version       uint8
	FeedID        [32]byte
	Value         *big.Int // u128
	Decimals      uint8
	ObservedAt    uint64
	IssuedAt      uint64
	ValidUntil    uint64
	RoundID       uint64
	SourceCount   uint8
	SpreadBps     uint32
	OperatorSetID uint32
}

// FeedID = first 31 bytes of SHA-256(name), left-padded with one zero byte to 32.
func FeedID(name string) [32]byte {
	h := sha256.Sum256([]byte(name))
	var id [32]byte
	copy(id[1:], h[:31])
	return id
}

var maxU128 = new(big.Int).Lsh(big.NewInt(1), 128)

// Validate enforces the encoder rules of attestation-v1.
func (a *Attestation) Validate() error {
	switch {
	case a.Version != Version:
		return errors.New("attest: version != 1")
	case a.Value == nil || a.Value.Sign() <= 0:
		return errors.New("attest: value must be > 0")
	case a.Value.Cmp(maxU128) >= 0:
		return errors.New("attest: value >= 2^128")
	case a.SourceCount == 0:
		return errors.New("attest: source_count == 0")
	case a.IssuedAt < a.ObservedAt:
		return errors.New("attest: issued_at < observed_at")
	case a.ValidUntil <= a.IssuedAt:
		return errors.New("attest: valid_until <= issued_at")
	}
	return nil
}

// Encode returns the canonical 107-byte payload.
func (a *Attestation) Encode() ([]byte, error) {
	if err := a.Validate(); err != nil {
		return nil, err
	}
	b := make([]byte, 0, PayloadLen)
	b = append(b, domain[:]...)
	b = append(b, a.Version)
	b = append(b, a.FeedID[:]...)
	v := make([]byte, 16)
	a.Value.FillBytes(v)
	b = append(b, v...)
	b = append(b, a.Decimals)
	b = binary.BigEndian.AppendUint64(b, a.ObservedAt)
	b = binary.BigEndian.AppendUint64(b, a.IssuedAt)
	b = binary.BigEndian.AppendUint64(b, a.ValidUntil)
	b = binary.BigEndian.AppendUint64(b, a.RoundID)
	b = append(b, a.SourceCount)
	b = binary.BigEndian.AppendUint32(b, a.SpreadBps)
	b = binary.BigEndian.AppendUint32(b, a.OperatorSetID)
	if len(b) != PayloadLen {
		return nil, fmt.Errorf("attest: internal error, payload len %d", len(b))
	}
	return b, nil
}

// Pack31 splits the payload into big-endian chunks of up to 31 bytes (3x31 + 14 = 4 fields).
func Pack31(payload []byte) []*big.Int {
	var out []*big.Int
	for i := 0; i < len(payload); i += 31 {
		end := i + 31
		if end > len(payload) {
			end = len(payload)
		}
		out = append(out, new(big.Int).SetBytes(payload[i:end]))
	}
	return out
}

// Digest is the message signed by Schnorr: Poseidon2 over the 4 packed fields.
func Digest(payload []byte) (*big.Int, error) {
	if len(payload) != PayloadLen {
		return nil, fmt.Errorf("attest: payload len %d, want %d", len(payload), PayloadLen)
	}
	return Poseidon2Hash(Pack31(payload)), nil
}

// roundHalfEven rounds the exact rational to the nearest integer, ties to even.
func roundHalfEven(r *big.Rat) *big.Int {
	q, rem := new(big.Int).DivMod(r.Num(), r.Denom(), new(big.Int)) // floor division, denom > 0
	twice := new(big.Int).Lsh(rem, 1)
	switch twice.Cmp(r.Denom()) {
	case 1:
		q.Add(q, big.NewInt(1))
	case 0:
		if q.Bit(0) == 1 {
			q.Add(q, big.NewInt(1))
		}
	}
	return q
}

// PriceToValue = round_half_even(price * 10^decimals), exact on the float64's binary value.
func PriceToValue(price float64, decimals uint8) (*big.Int, error) {
	if math.IsNaN(price) || math.IsInf(price, 0) || price <= 0 {
		return nil, errors.New("attest: price must be finite and > 0")
	}
	r := new(big.Rat).SetFloat64(price)
	r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)))
	return roundHalfEven(r), nil
}

// SpreadPctToBps = round_half_even(spreadPct * 100), exact on the float64's binary value.
func SpreadPctToBps(pct float64) (uint32, error) {
	if math.IsNaN(pct) || math.IsInf(pct, 0) || pct < 0 {
		return 0, errors.New("attest: spread must be finite and >= 0")
	}
	r := new(big.Rat).SetFloat64(pct)
	r.Mul(r, big.NewRat(100, 1))
	v := roundHalfEven(r)
	if !v.IsUint64() || v.Uint64() > math.MaxUint32 {
		return 0, errors.New("attest: spread_bps overflows u32")
	}
	return uint32(v.Uint64()), nil
}
