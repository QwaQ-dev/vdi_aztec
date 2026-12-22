package attest

import (
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"strings"
	"testing"
)

func bi(h string) *big.Int {
	v, ok := new(big.Int).SetString(strings.TrimPrefix(h, "0x"), 16)
	if !ok {
		panic(h)
	}
	return v
}

type vectorsFile struct {
	DomainHex string `json:"domain_hex"`
	TestKey   struct {
		SecretKey string `json:"secret_key"`
		PubX      string `json:"pub_x"`
		PubY      string `json:"pub_y"`
	} `json:"test_key"`
	FeedIDs   []struct {
		Feed   string `json:"feed"`
		FeedID string `json:"feed_id"`
	} `json:"feed_ids"`
	PriceRounding []struct {
		Price    string `json:"price"`
		Decimals uint8  `json:"decimals"`
		Value    string `json:"value"`
	} `json:"price_rounding"`
	SpreadRounding []struct {
		SpreadPct string `json:"spread_pct"`
		SpreadBps uint32 `json:"spread_bps"`
	} `json:"spread_rounding"`
	Valid []struct {
		Name        string `json:"name"`
		Input       struct {
			Feed      string `json:"feed"`
			Price     string `json:"price"`
			SpreadPct string `json:"spread_pct"`
		} `json:"input"`
		Attestation struct {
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
		} `json:"attestation"`
		PayloadHex string `json:"payload_hex"`
		DigestHex  string `json:"digest_hex"`
		Signature  struct {
			S string `json:"s"`
			E string `json:"e"`
		} `json:"signature"`
	} `json:"valid"`
}

func loadVectors(t *testing.T) vectorsFile {
	t.Helper()
	raw, err := os.ReadFile("../../../spec/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectorsFile
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func parseFloat(t *testing.T, s string) float64 {
	t.Helper()
	var f float64
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestFeedIDs(t *testing.T) {
	for _, f := range loadVectors(t).FeedIDs {
		id := FeedID(f.Feed)
		if "0x"+hex.EncodeToString(id[:]) != f.FeedID {
			t.Errorf("%s: got 0x%x want %s", f.Feed, id, f.FeedID)
		}
	}
}

func TestRounding(t *testing.T) {
	v := loadVectors(t)
	for _, r := range v.PriceRounding {
		got, err := PriceToValue(parseFloat(t, r.Price), r.Decimals)
		if err != nil || got.String() != r.Value {
			t.Errorf("price %s dec %d: got %v err %v want %s", r.Price, r.Decimals, got, err, r.Value)
		}
	}
	for _, r := range v.SpreadRounding {
		got, err := SpreadPctToBps(parseFloat(t, r.SpreadPct))
		if err != nil || got != r.SpreadBps {
			t.Errorf("spread %s: got %d err %v want %d", r.SpreadPct, got, err, r.SpreadBps)
		}
	}
}

func TestEncodeMatchesVectors(t *testing.T) {
	for _, v := range loadVectors(t).Valid {
		a := Attestation{
			Version:       v.Attestation.Version,
			FeedID:        FeedID(v.Input.Feed),
			Decimals:      v.Attestation.Decimals,
			ObservedAt:    v.Attestation.ObservedAt,
			IssuedAt:      v.Attestation.IssuedAt,
			ValidUntil:    v.Attestation.ValidUntil,
			RoundID:       v.Attestation.RoundID,
			SourceCount:   v.Attestation.SourceCount,
			OperatorSetID: v.Attestation.OperatorSetID,
		}
		var err error
		a.Value, err = PriceToValue(parseFloat(t, v.Input.Price), a.Decimals)
		if err != nil {
			t.Fatal(err)
		}
		a.SpreadBps, err = SpreadPctToBps(parseFloat(t, v.Input.SpreadPct))
		if err != nil {
			t.Fatal(err)
		}
		if a.Value.String() != v.Attestation.Value || a.SpreadBps != v.Attestation.SpreadBps {
			t.Errorf("%s: value/spread mismatch %v/%d", v.Name, a.Value, a.SpreadBps)
		}
		p, err := a.Encode()
		if err != nil {
			t.Fatalf("%s: %v", v.Name, err)
		}
		if hex.EncodeToString(p) != v.PayloadHex {
			t.Errorf("%s: payload mismatch\n got %x\nwant %s", v.Name, p, v.PayloadHex)
		}
	}
}

func TestEncoderRejects(t *testing.T) {
	base := func() Attestation {
		return Attestation{Version: 1, FeedID: FeedID("ETH/USD"), Value: big.NewInt(1), Decimals: 8,
			ObservedAt: 10, IssuedAt: 11, ValidUntil: 12, SourceCount: 1}
	}
	cases := map[string]func(a *Attestation){
		"version":      func(a *Attestation) { a.Version = 2 },
		"zero value":   func(a *Attestation) { a.Value = big.NewInt(0) },
		"u128 overflow": func(a *Attestation) { a.Value = new(big.Int).Lsh(big.NewInt(1), 128) },
		"sources":      func(a *Attestation) { a.SourceCount = 0 },
		"issued<obs":   func(a *Attestation) { a.IssuedAt = 9 },
		"valid<=issued": func(a *Attestation) { a.ValidUntil = 11 },
	}
	for name, mut := range cases {
		a := base()
		mut(&a)
		if _, err := a.Encode(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := PriceToValue(-1, 8); err == nil {
		t.Error("negative price accepted")
	}
}

// Value printed by the Noir `poseidon_pack` bench for vector eth_usd_basic.
func TestPoseidonDigestMatchesNoir(t *testing.T) {
	v := loadVectors(t).Valid[0]
	p, _ := hex.DecodeString(v.PayloadHex)
	d, err := Digest(p)
	if err != nil {
		t.Fatal(err)
	}
	want := bi("0x05b1abd35274e8c53cbd93b3ebfccbd94a8b26e427ce9ec817dbabf60f1e4b9b")
	if d.Cmp(want) != 0 {
		t.Fatalf("poseidon digest mismatch:\n got 0x%064x\nwant 0x%064x", d, want)
	}
}

// DST must equal Poseidon2([packed "schnorr_grumpkin_poseidon2" little-endian]).
func TestSchnorrDST(t *testing.T) {
	src := []byte("schnorr_grumpkin_poseidon2")
	packed := new(big.Int)
	mul := big.NewInt(1)
	for _, c := range src {
		packed.Add(packed, new(big.Int).Mul(big.NewInt(int64(c)), mul))
		mul.Mul(mul, big.NewInt(256))
	}
	if got := Poseidon2Hash([]*big.Int{packed}); got.Cmp(SchnorrDST) != 0 {
		t.Fatalf("DST mismatch: got 0x%064x", got)
	}
}

func TestGeneratorOnCurveAndOrder(t *testing.T) {
	g := Generator()
	if !g.OnCurve() {
		t.Fatal("generator not on curve")
	}
	if !g.Mul(GrumpkinOrder).Inf {
		t.Fatal("order * G != infinity")
	}
}

// Pinned vectors copied from noir-lang/schnorr v0.4.0 (mirroring the C++ tests).
func TestSchnorrPinnedVectors(t *testing.T) {
	two128 := new(big.Int).Lsh(big.NewInt(1), 128)
	lohi := func(lo, hi string) *big.Int {
		return new(big.Int).Add(bi(lo), new(big.Int).Mul(bi(hi), two128))
	}
	cases := []struct {
		name         string
		px, py       string
		slo, shi     string
		elo, ehi     string
		msg          string
	}{
		{"small",
			"0x2c39bbbde2d0ffcb5c4317dcbfa1771cf554a2f33c647446632fa707a5bf5f3f",
			"0x2b9c81935298af5ebe22f1a7279bb76781e6cadba3fb6c5c41ed942392dc687c",
			"0x5fd1ac0ad411110674830c54cb506212", "0x281906862cdb4e0efec7226d757fe803",
			"0x6c368959f958e525d761d06c47fd2ad6", "0x013f6a902c6c0efafdadbd4de409690d",
			"0x2bc"},
		{"large",
			"0x065812e335a97c2108ea8cf4ccfe2f9dd6b117a0714f5e18461575be93f61da6",
			"0x1a915003e8ec534f9a15d926a7ded478e178468ccc4f28e236e67450a55ac622",
			"0xf3bc3b7147acb9c621fd9f72dbf15ffa", "0x08599f379f0301dfefdbd0272554454d",
			"0x97065383ebbbd76620398792bd259bc2", "0x2ceaee87f45b7a417f0ffb05451a8c92",
			"0x0123456789abcdef0fedcba9876543210123456789abcdef0fedcba987654321"},
	}
	for _, c := range cases {
		pk := Point{X: bi(c.px), Y: bi(c.py)}
		s, e, msg := lohi(c.slo, c.shi), lohi(c.elo, c.ehi), bi(c.msg)
		if !SchnorrVerify(pk, s, e, msg) {
			t.Errorf("%s: pinned vector failed to verify", c.name)
		}
		if SchnorrVerify(pk, s, e, new(big.Int).Add(msg, big.NewInt(1))) {
			t.Errorf("%s: verified a wrong message", c.name)
		}
	}
}

func TestSignVerifyRoundTrip(t *testing.T) {
	sk := bi("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")
	pk := SchnorrPublicKey(sk)
	v := loadVectors(t).Valid[0]
	p, _ := hex.DecodeString(v.PayloadHex)
	msg, _ := Digest(p)
	s, e, err := SchnorrSign(sk, msg)
	if err != nil {
		t.Fatal(err)
	}
	if !SchnorrVerify(pk, s, e, msg) {
		t.Fatal("own signature did not verify")
	}
	// determinism
	s2, e2, _ := SchnorrSign(sk, msg)
	if s.Cmp(s2) != 0 || e.Cmp(e2) != 0 {
		t.Fatal("signing is not deterministic")
	}
	// tamper: flip one payload byte
	p[40] ^= 1
	bad, _ := Digest(p)
	if SchnorrVerify(pk, s, e, bad) {
		t.Fatal("verified tampered payload")
	}
	// wrong key
	if SchnorrVerify(SchnorrPublicKey(new(big.Int).Add(sk, big.NewInt(1))), s, e, msg) {
		t.Fatal("verified under wrong key")
	}
	t.Logf("pk.x=0x%064x\npk.y=0x%064x\ns=0x%064x\ne=0x%064x\nmsg=0x%064x", pk.X, pk.Y, s, e, msg)
}

// Digest and signature of every valid vector: recomputed, verified under the test key,
// and re-signed deterministically.
func TestVectorDigestsAndSignatures(t *testing.T) {
	vf := loadVectors(t)
	sk := bi(strings.Fields(vf.TestKey.SecretKey)[0])
	pk := SchnorrPublicKey(sk)
	if pk.X.Cmp(bi(vf.TestKey.PubX)) != 0 || pk.Y.Cmp(bi(vf.TestKey.PubY)) != 0 {
		t.Fatal("test public key mismatch")
	}
	for _, v := range vf.Valid {
		p, _ := hex.DecodeString(v.PayloadHex)
		d, err := Digest(p)
		if err != nil {
			t.Fatal(err)
		}
		if d.Cmp(bi(v.DigestHex)) != 0 {
			t.Errorf("%s: digest mismatch", v.Name)
		}
		s, e := bi(v.Signature.S), bi(v.Signature.E)
		if !SchnorrVerify(pk, s, e, d) {
			t.Errorf("%s: vector signature does not verify", v.Name)
		}
		s2, e2, _ := SchnorrSign(sk, d)
		if s.Cmp(s2) != 0 || e.Cmp(e2) != 0 {
			t.Errorf("%s: re-signing is not reproducible", v.Name)
		}
	}
}
