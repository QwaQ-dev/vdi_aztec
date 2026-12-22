package explorer

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

const (
	payloadLen = 107
	domainText = "VDI-ATTEST-V1"
	domainHex  = "5644492d4154544553542d5631000000"
)

// Decoded is the 107-byte Attestation v1 payload, field by field. The layout is the one in
// the single-signer spec and in internal/attest: domain(16) version(1) feed_id(32)
// value(16) decimals(1) observed_at(8) issued_at(8) valid_until(8) round_id(8)
// source_count(1) spread_bps(4) operator_set_id(4).
type Decoded struct {
	OK     bool           `json:"ok"`
	Errors []string       `json:"errors"`
	Length int            `json:"length,omitempty"`
	Fields *DecodedFields `json:"fields,omitempty"`
}

type DecodedFields struct {
	DomainAscii   string `json:"domainAscii"`
	DomainHex     string `json:"domainHex"`
	Version       int    `json:"version"`
	FeedID        string `json:"feedId"`
	ValueRaw      string `json:"valueRaw"`
	Decimals      int    `json:"decimals"`
	ObservedAt    uint64 `json:"observedAt"`
	IssuedAt      uint64 `json:"issuedAt"`
	ValidUntil    uint64 `json:"validUntil"`
	RoundID       string `json:"roundId"`
	SourceCount   int    `json:"sourceCount"`
	SpreadBps     uint32 `json:"spreadBps"`
	OperatorSetID uint32 `json:"operatorSetId"`
}

// DecodePayload applies exactly the rules of the Explorer's client-side decoder, so the
// server and the browser can never disagree about what a payload says.
func DecodePayload(h string) Decoded {
	clean := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(h), "0x"), "0X")
	b, err := hex.DecodeString(clean)
	if clean == "" || err != nil {
		return Decoded{Errors: []string{"Input is not valid hexadecimal (must be even-length hex chars, optional 0x prefix)."}}
	}
	if len(b) != payloadLen {
		return Decoded{Errors: []string{fmt.Sprintf("Invalid payload length: got %d bytes, expected exactly %d bytes.", len(b), payloadLen)}}
	}
	var errs []string
	f := &DecodedFields{
		DomainHex: hex.EncodeToString(b[:16]),
		Version:   int(b[16]),
		FeedID:    "0x" + hex.EncodeToString(b[17:49]),
	}
	for _, c := range b[:16] {
		if c != 0 {
			f.DomainAscii += string(rune(c))
		}
	}
	if f.DomainHex != domainHex {
		errs = append(errs, fmt.Sprintf("Invalid domain separator: expected %s (%s), got %s.", domainHex, domainText, f.DomainHex))
	}
	if f.Version != 1 {
		errs = append(errs, fmt.Sprintf("Unsupported version: expected 1, got %d.", f.Version))
	}
	value := new(big.Int).SetBytes(b[49:65])
	f.ValueRaw = value.String()
	if value.Sign() == 0 {
		errs = append(errs, "Encoder rule violation: value must be > 0.")
	}
	f.Decimals = int(b[65])
	f.ObservedAt = binary.BigEndian.Uint64(b[66:74])
	f.IssuedAt = binary.BigEndian.Uint64(b[74:82])
	f.ValidUntil = binary.BigEndian.Uint64(b[82:90])
	f.RoundID = new(big.Int).SetBytes(b[90:98]).String()
	f.SourceCount = int(b[98])
	f.SpreadBps = binary.BigEndian.Uint32(b[99:103])
	f.OperatorSetID = binary.BigEndian.Uint32(b[103:107])
	if f.SourceCount == 0 {
		errs = append(errs, "Encoder rule violation: source_count must be >= 1.")
	}
	if f.IssuedAt < f.ObservedAt {
		errs = append(errs, "Timestamp rule violation: issued_at < observed_at.")
	}
	if f.ValidUntil <= f.IssuedAt {
		errs = append(errs, "Timestamp rule violation: valid_until <= issued_at.")
	}
	return Decoded{OK: len(errs) == 0, Errors: errs, Length: len(b), Fields: f}
}
