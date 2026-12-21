package quorum

import (
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

func vectorInt(t *testing.T, s string) *big.Int {
	t.Helper()
	x, ok := new(big.Int).SetString(s[2:], 16)
	if !ok {
		t.Fatalf("invalid vector integer %q", s)
	}
	return x
}

func TestNoirCodecMatchesQuorumVector(t *testing.T) {
	data, err := os.ReadFile("../../../spec/quorum_vector.json")
	if err != nil {
		t.Fatal(err)
	}
	var vector struct {
		OperatorSetID uint32 `json:"operator_set_id"`
		Operators     []struct {
			ID  uint8  `json:"id"`
			PKX string `json:"pk_x"`
			PKY string `json:"pk_y"`
		} `json:"operators"`
		Commitment string `json:"commitment"`
		Signatures []struct {
			Index uint32 `json:"index"`
			SLo   string `json:"s_lo"`
			SHi   string `json:"s_hi"`
			ELo   string `json:"e_lo"`
			EHi   string `json:"e_hi"`
		} `json:"signatures"`
		CapsuleFields []string `json:"capsule_fields"`
	}
	if err := json.Unmarshal(data, &vector); err != nil {
		t.Fatal(err)
	}

	ops := make([]Operator, 0, len(vector.Operators))
	for _, op := range vector.Operators {
		ops = append(ops, Operator{ID: op.ID, PK: attest.Point{X: vectorInt(t, op.PKX), Y: vectorInt(t, op.PKY)}})
	}
	set, err := NewSet(vector.OperatorSetID, NoirThreshold, ops)
	if err != nil {
		t.Fatal(err)
	}
	commitment, err := set.Commitment()
	if err != nil {
		t.Fatal(err)
	}
	if commitment.Cmp(vectorInt(t, vector.Commitment)) != 0 {
		t.Fatalf("commitment mismatch: got 0x%x want %s", commitment, vector.Commitment)
	}

	// Rebuild the deterministic test signatures from their two 128-bit limbs.
	cert := &Certificate{Attestation: attest.Attestation{
		Version: attest.Version, FeedID: attest.FeedID("ETH/USD"), Value: big.NewInt(320000000000),
		Decimals: 8, ObservedAt: 1796640000, IssuedAt: 1796640003, ValidUntil: 1796640060,
		RoundID: 10042, SourceCount: 3, SpreadBps: 12, OperatorSetID: vector.OperatorSetID,
	}}
	for _, sig := range vector.Signatures {
		idx := int(sig.Index)
		if idx < 0 || idx >= len(ops) {
			t.Fatalf("signature index out of range: %d", idx)
		}
		s := new(big.Int).Lsh(vectorInt(t, sig.SHi), 128)
		s.Add(s, vectorInt(t, sig.SLo))
		e := new(big.Int).Lsh(vectorInt(t, sig.EHi), 128)
		e.Add(e, vectorInt(t, sig.ELo))
		cert.Signatures = append(cert.Signatures, Signature{Operator: ops[idx].ID, S: s, E: e})
	}
	fields, err := CapsuleFields(set, cert)
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != len(vector.CapsuleFields) {
		t.Fatalf("capsule length = %d, want %d", len(fields), len(vector.CapsuleFields))
	}
	for i, got := range fields {
		want := vectorInt(t, vector.CapsuleFields[i])
		if got.Cmp(want) != 0 {
			t.Fatalf("capsule field %d mismatch: got 0x%x want %s", i, got, vector.CapsuleFields[i])
		}
	}
}

func LimbsTest(x *big.Int) (lo, hi *big.Int) {
	if x.Sign() < 0 {
		return nil, nil
	}
	return new(big.Int).And(x, limbMask), new(big.Int).Rsh(x, 128)
}
