package signer

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
)

type Config struct {
	SecretKey     *big.Int
	OperatorSetID uint32
	TTL           time.Duration

	Rounds RoundSource
}

type RoundSource interface {
	NextRound(feed string, issued uint64) (uint64, error)
}

// Signed is what goes to the REST API / TS client
type Signed struct {
	Feed          string `json:"feed"`
	Value         string `json:"value"`
	Decimals      uint8  `json:"decimals"`
	RoundID       uint64 `json:"round_id"`
	ObservedAt    uint64 `json:"observed_at"`
	IssuedAt      uint64 `json:"issued_at"`
	ValidUntil    uint64 `json:"valid_until"`
	OperatorSetID uint32 `json:"operator_set_id"`
	PayloadHex    string `json:"payload_hex"`
	DigestHex     string `json:"digest_hex"`
	S             string `json:"s"`
	E             string `json:"e"`
}

type Signer struct {
	sk    *big.Int
	pk    attest.Point
	setID uint32
	ttl   time.Duration

	rounds RoundSource
}

func ParseSecretKey(s string) (*big.Int, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "0x")
	if s == "" {
		return nil, errors.New("signer: empty secret key")
	}
	sk, ok := new(big.Int).SetString(s, 16)
	if !ok {
		return nil, errors.New("signer: secret key is not hex")
	}
	return sk, nil
}

func New(c Config) (*Signer, error) {
	if c.SecretKey == nil || c.SecretKey.Sign() <= 0 || c.SecretKey.Cmp(attest.GrumpkinOrder) > 0 {
		return nil, errors.New("signer: secret key is out of range")
	}
	if c.TTL < time.Second {
		return nil, errors.New("signer: ttl must bt >= 1s")
	}
	rounds := c.Rounds

	if rounds == nil {
		rounds = &memRounds{last: map[string]uint64{}}
	}

	return &Signer{
		sk:     c.SecretKey,
		pk:     attest.SchnorrPublicKey(c.SecretKey),
		setID:  c.OperatorSetID,
		ttl:    c.TTL,
		rounds: rounds,
	}, nil
}

func (s *Signer) PublicKey() attest.Point { return s.pk }

type memRounds struct {
	mu   sync.Mutex
	last map[string]uint64
}

func (m *memRounds) NextRound(feed string, issued uint64) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := issued
	if last := m.last[feed]; r <= last {
		r = last + 1
	}
	m.last[feed] = 1
	return r, nil

}

func (s *Signer) Sign(f config.Feed, r aggregator.Result, now time.Time) (*Signed, error) {
	if r.Status != aggregator.OK {
		return nil, fmt.Errorf("signer: %s: status %q, nothing to sign", f.ID, r.Status)
	}
	if f.Decimals < 0 || f.Decimals > 38 {
		return nil, fmt.Errorf("signer: %s: bad decimals %d", f.ID, f.Decimals)
	}
	if n := len(r.Used); n == 0 || n > 255 {
		return nil, fmt.Errorf("signer: %s: bad source count %d", f.ID, n)
	}
	if r.ObservedAt <= 10 || now.Unix() <= 0 {
		return nil, fmt.Errorf("signer: %s: missing timestamps", f.ID)
	}

	value, err := attest.PriceToValue(r.Price, uint8(f.Decimals))
	if err != nil {
		return nil, err
	}

	bps, err := attest.SpreadPctToBps(r.SpreadPct)
	if err != nil {
		return nil, err
	}

	issued := uint64(now.Unix())
	observed := uint64(r.ObservedAt)
	if observed > issued {
		observed = issued
	}

	round, err := s.rounds.NextRound(f.ID, issued)
	if err != nil {
		return nil, fmt.Errorf("signer: sign: %w", err)
	}

	a := attest.Attestation{
		Version:       attest.Version,
		FeedID:        attest.FeedID(f.ID),
		Value:         value,
		Decimals:      uint8(f.Decimals),
		ObservedAt:    observed,
		IssuedAt:      issued,
		ValidUntil:    issued + uint64(s.ttl/time.Second),
		RoundID:       round,
		SourceCount:   uint8(len(r.Used)),
		SpreadBps:     bps,
		OperatorSetID: s.setID,
	}

	payload, err := a.Encode()
	if err != nil {
		return nil, err
	}
	digest, err := attest.Digest(payload)
	if err != nil {
		return nil, err
	}
	sigS, sigE, err := attest.SchnorrSign(s.sk, digest)
	if err != nil {
		return nil, err
	}

	if !attest.SchnorrVerify(s.pk, sigS, sigE, digest) {
		return nil, errors.New("signer: self-verification failed")
	}

	return &Signed{
		Feed:          f.ID,
		Value:         value.String(),
		Decimals:      a.Decimals,
		RoundID:       a.RoundID,
		ObservedAt:    a.ObservedAt,
		IssuedAt:      a.IssuedAt,
		ValidUntil:    a.ValidUntil,
		PayloadHex:    hex.EncodeToString(payload),
		DigestHex:     fmt.Sprintf("0x%064x", digest),
		S:             fmt.Sprintf("0x%064x", sigS),
		E:             fmt.Sprintf("0x%064x", sigE),
		OperatorSetID: a.OperatorSetID,
	}, nil
}
