package vdiclient

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

type env struct {
	set *quorum.Set
	sks map[uint8]*big.Int
	now time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{sks: map[uint8]*big.Int{}, now: time.Unix(1_800_000_000, 0)}
	var ops []quorum.Operator
	for id := uint8(1); id <= 5; id++ {
		sk := big.NewInt(4000 + int64(id))
		e.sks[id] = sk
		ops = append(ops, quorum.Operator{ID: id, PK: attest.SchnorrPublicKey(sk)})
	}
	set, err := quorum.NewSet(7, 3, ops)
	if err != nil {
		t.Fatal(err)
	}
	e.set = set
	return e
}

// cert builds a genuinely signed certificate for the given round and signers.
func (e *env) cert(t *testing.T, feed string, round uint64, value int64, signers ...uint8) *quorum.Certificate {
	t.Helper()
	issued := uint64(e.now.Unix())
	a := attest.Attestation{
		Version: attest.Version, FeedID: attest.FeedID(feed), Value: new(big.Int).Mul(big.NewInt(value), big.NewInt(1e8)),
		Decimals: 8, ObservedAt: issued - 5, IssuedAt: issued, ValidUntil: issued + 1200, RoundID: round,
		SourceCount: 5, SpreadBps: 11, OperatorSetID: e.set.ID,
	}
	payload, err := a.Encode()
	if err != nil {
		t.Fatal(err)
	}
	d, err := attest.Digest(payload)
	if err != nil {
		t.Fatal(err)
	}
	c := &quorum.Certificate{Attestation: a}
	for _, id := range signers {
		s, ee, err := attest.SchnorrSign(e.sks[id], d)
		if err != nil {
			t.Fatal(err)
		}
		c.Signatures = append(c.Signatures, quorum.Signature{Operator: id, S: s, E: ee})
	}
	return c
}

func (e *env) api(t *testing.T, feed string, round uint64, value int64, signers ...uint8) *Attestation {
	t.Helper()
	a, err := FromCertificate(feed, "crypto", 3, e.cert(t, feed, round, value, signers...))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestVerifyAcceptsAValidCertificate(t *testing.T) {
	e := newEnv(t)
	a := e.api(t, "BTC/USD", 10, 90000, 1, 3, 4)
	if err := a.Verify(e.set); err != nil {
		t.Fatal(err)
	}
	if a.S != a.Signatures[0].S || a.E != a.Signatures[0].E {
		t.Fatal("legacy s/e must mirror the first signature")
	}
	// the legacy field set is still all there for old JSON parsers
	raw, _ := json.Marshal(a)
	for _, k := range []string{"feed", "value", "decimals", "round_id", "observed_at", "issued_at", "valid_until", "operator_set_id", "payload_hex", "digest_hex", "s", "e"} {
		if !strings.Contains(string(raw), `"`+k+`"`) {
			t.Fatalf("legacy field %q missing", k)
		}
	}
}

func TestVerifyRejects(t *testing.T) {
	e := newEnv(t)
	good := func() *Attestation { return e.api(t, "BTC/USD", 10, 90000, 1, 3, 4) }

	cases := []struct {
		name string
		mut  func(a *Attestation)
		want error
	}{
		{"value changed, payload kept", func(a *Attestation) { a.Value = "1" }, ErrMismatch},
		{"round changed, payload kept", func(a *Attestation) { a.RoundID++ }, ErrMismatch},
		{"digest replaced", func(a *Attestation) { a.DigestHex = hexInt(big.NewInt(5)) }, ErrMismatch},
		{"payload and fields changed together", func(a *Attestation) {
			o := e.api(t, "BTC/USD", 10, 1, 1, 3, 4)
			a.Value, a.PayloadHex, a.DigestHex = o.Value, o.PayloadHex, o.DigestHex
		}, quorum.ErrBadSignature},
		{"below threshold", func(a *Attestation) { a.Signatures = a.Signatures[:2] }, quorum.ErrBelowThreshold},
		{"duplicate signer", func(a *Attestation) { a.Signatures = []Signature{a.Signatures[0], a.Signatures[0], a.Signatures[0]} }, quorum.ErrDuplicateSignature},
		{"unknown signer", func(a *Attestation) { a.Signatures[0].SignerID = 9 }, quorum.ErrUnknownOperator},
		{"signature moved to another signer", func(a *Attestation) { a.Signatures[0].SignerID = 2 }, quorum.ErrBadSignature},
		{"other operator set", func(a *Attestation) { a.OperatorSetID = 8 }, ErrMismatch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := good()
			tc.mut(a)
			if err := a.Verify(e.set); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}

	// the same certificate against a DIFFERENT trusted set (other keys) must not verify
	other := newEnv(t)
	other.sks[1] = big.NewInt(99)
	var ops []quorum.Operator
	for id, sk := range other.sks {
		ops = append(ops, quorum.Operator{ID: id, PK: attest.SchnorrPublicKey(sk)})
	}
	otherSet, _ := quorum.NewSet(7, 3, ops)
	if err := good().Verify(otherSet); !errors.Is(err, quorum.ErrBadSignature) {
		t.Fatalf("got %v", err)
	}
}

func TestCheckFresh(t *testing.T) {
	e := newEnv(t)
	a := e.api(t, "BTC/USD", 10, 90000, 1, 2, 3)
	if err := a.CheckFresh(e.now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := a.CheckFresh(e.now.Add(21 * time.Minute)); !errors.Is(err, ErrExpired) {
		t.Fatalf("got %v", err)
	}
}

func serve(t *testing.T, a *Attestation) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/latest") {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(a)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestClientPicksTheFreshestVerifiedAnswer(t *testing.T) {
	e := newEnv(t)
	honestOld := serve(t, e.api(t, "BTC/USD", 10, 90000, 1, 2, 3))
	honestNew := serve(t, e.api(t, "BTC/USD", 11, 90100, 2, 4, 5))

	// a malicious operator serves a newer round with a made-up value and too few signatures
	forged := e.api(t, "BTC/USD", 99, 1_000_000, 1, 2)
	evil := serve(t, forged)
	// another one claims a newer round but signs it with a key that is not in the set
	badKey := e.cert(t, "BTC/USD", 98, 5, 1, 2, 3)
	e.sks[3] = big.NewInt(12345)
	badKey2 := e.cert(t, "BTC/USD", 98, 5, 1, 2, 3) // signer 3 now signs with the wrong key
	_ = badKey
	apiBad, _ := FromCertificate("BTC/USD", "", 3, badKey2)
	evil2 := serve(t, apiBad)
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()

	c := &Client{
		Set: e.set, Now: func() time.Time { return e.now },
		Endpoints: []string{evil.URL, honestOld.URL, evil2.URL, dead.URL, honestNew.URL},
	}
	got, err := c.Latest(context.Background(), "BTC/USD")
	if err != nil {
		t.Fatal(err)
	}
	if got.RoundID != 11 || got.Value != "9010000000000" {
		t.Fatalf("got round %d value %s", got.RoundID, got.Value)
	}
}

func TestClientFailsClosed(t *testing.T) {
	e := newEnv(t)
	forged := serve(t, e.api(t, "BTC/USD", 99, 1_000_000, 1, 2)) // below threshold
	c := &Client{Set: e.set, Now: func() time.Time { return e.now }, Endpoints: []string{forged.URL}}
	if _, err := c.Latest(context.Background(), "BTC/USD"); !errors.Is(err, ErrNoResult) || !errors.Is(err, quorum.ErrBelowThreshold) {
		t.Fatalf("got %v", err)
	}

	// expired answers are not returned either
	old := serve(t, e.api(t, "BTC/USD", 10, 90000, 1, 2, 3))
	c = &Client{Set: e.set, Now: func() time.Time { return e.now.Add(time.Hour) }, Endpoints: []string{old.URL}}
	if _, err := c.Latest(context.Background(), "BTC/USD"); !errors.Is(err, ErrExpired) {
		t.Fatalf("got %v", err)
	}

	// an operator answering for another feed is rejected
	other := serve(t, e.api(t, "ETH/USD", 10, 3000, 1, 2, 3))
	c = &Client{Set: e.set, Now: func() time.Time { return e.now }, Endpoints: []string{other.URL}}
	if _, err := c.Latest(context.Background(), "BTC/USD"); !errors.Is(err, ErrNoResult) {
		t.Fatalf("got %v", err)
	}
}

func TestCapsuleFieldsFromAResponse(t *testing.T) {
	e := newEnv(t)
	a := e.api(t, "BTC/USD", 10, 90000, 2, 3, 5) // signers at set positions 1, 2, 4
	f, err := a.CapsuleFields(e.set)
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != quorum.CapsuleLen {
		t.Fatalf("got %d fields", len(f))
	}
	// the three signer indices sit right after payload (107) + keys (10)
	for k, want := range []string{"0x1", "0x2", "0x4"} {
		got, _ := parseHexInt(f[117+k])
		if got.String() != new(big.Int).SetInt64(map[string]int64{"0x1": 1, "0x2": 2, "0x4": 4}[want]).String() {
			t.Fatalf("signer index %d: %s", k, f[117+k])
		}
	}
	// a response that does not verify never becomes a capsule
	a.Signatures = a.Signatures[:2]
	if _, err := a.CapsuleFields(e.set); err == nil {
		t.Fatal("capsule built from an under-signed response")
	}
}
