package quorum

import (
	"fmt"
	"math/big"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

// Interop with the Noir verifier (vdi_verifier::quorum). The circuit fixes the shape of the
// set, so only 3-of-5 sets can be verified on chain. Changing it = a new circuit version.
const (
	NoirOperators = 5
	NoirThreshold = 3

	// CapsuleLen is the number of Fields in the quorum capsule:
	// payload 107 + operators_x 5 + operators_y 5 + sig_index 3 + sig_s_lo/s_hi/e_lo/e_hi 4*3.
	CapsuleLen = 107 + 5 + 5 + 3 + 4*3
)

var limbMask = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))

// NoirCompatible reports whether the set can be verified by the on-chain circuit.
func (s *Set) NoirCompatible() error {
	if s.Size() != NoirOperators || s.Threshold != NoirThreshold {
		return fmt.Errorf("%w: the Noir verifier is fixed to %d-of-%d, set is %d-of-%d",
			ErrBadSet, NoirThreshold, NoirOperators, s.Threshold, s.Size())
	}
	return nil
}

// Commitment is what the consumer contract stores for an operator set:
//
//	Poseidon2(operator_set_id, pk0.x, pk0.y, ..., pk4.x, pk4.y)
//
// with operators in ascending operator-id order (that position is the signer "index" the
// circuit uses). It mirrors vdi_verifier::quorum::operator_set_commitment.
func (s *Set) Commitment() (*big.Int, error) {
	if err := s.NoirCompatible(); err != nil {
		return nil, err
	}
	in := make([]*big.Int, 0, 1+2*NoirOperators)
	in = append(in, new(big.Int).SetUint64(uint64(s.ID)))
	for _, o := range s.ops {
		in = append(in, o.PK.X, o.PK.Y)
	}
	return attest.Poseidon2Hash(in), nil
}

// Index returns an operator's position in the set (what the circuit calls `index`).
func (s *Set) Index(id uint8) (int, bool) {
	for i, o := range s.ops {
		if o.ID == id {
			return i, true
		}
	}
	return 0, false
}

// NoirSignature is one signature in the form the circuit takes: the signer's index in the
// set and both Schnorr scalars as two 128-bit limbs (lo + hi * 2^128).
type NoirSignature struct {
	Index              uint32
	SLo, SHi, ELo, EHi *big.Int
}

// Limbs splits a Schnorr scalar into the two 128-bit limbs (lo + hi * 2^128) the circuit takes.
func Limbs(x *big.Int) (lo, hi *big.Int) {
	return new(big.Int).And(x, limbMask), new(big.Int).Rsh(x, 128)
}

// NoirSignatures verifies the certificate, then picks the THRESHOLD signatures with the
// lowest indices, sorted ascending - exactly what the circuit requires.
func NoirSignatures(set *Set, c *Certificate) ([]NoirSignature, error) {
	if err := set.NoirCompatible(); err != nil {
		return nil, err
	}
	if err := VerifyCertificate(set, c); err != nil {
		return nil, err
	}
	byIdx := map[int]Signature{}
	for _, sig := range c.Signatures {
		i, ok := set.Index(sig.Operator)
		if !ok {
			return nil, fmt.Errorf("%w: %d", ErrUnknownOperator, sig.Operator)
		}
		byIdx[i] = sig
	}
	var out []NoirSignature
	for i := 0; i < NoirOperators && len(out) < NoirThreshold; i++ {
		sig, ok := byIdx[i]
		if !ok {
			continue
		}
		sLo, sHi := Limbs(sig.S)
		eLo, eHi := Limbs(sig.E)
		out = append(out, NoirSignature{Index: uint32(i), SLo: sLo, SHi: sHi, ELo: eLo, EHi: eHi})
	}
	if len(out) != NoirThreshold {
		return nil, fmt.Errorf("%w: %d usable signatures", ErrBelowThreshold, len(out))
	}
	return out, nil
}

// CapsuleFields lays a verified certificate out as the 132 Fields the consumer contract's
// QuorumCapsule deserializes, in struct order:
//
//	payload[107] (one byte per Field), operators_x[5], operators_y[5], sig_index[3],
//	sig_s_lo[3], sig_s_hi[3], sig_e_lo[3], sig_e_hi[3]
func CapsuleFields(set *Set, c *Certificate) ([]*big.Int, error) {
	sigs, err := NoirSignatures(set, c)
	if err != nil {
		return nil, err
	}
	payload, err := c.Attestation.Encode()
	if err != nil {
		return nil, err
	}
	out := make([]*big.Int, 0, CapsuleLen)
	for _, b := range payload {
		out = append(out, big.NewInt(int64(b)))
	}
	ops := set.Operators()
	for _, o := range ops {
		out = append(out, new(big.Int).Set(o.PK.X))
	}
	for _, o := range ops {
		out = append(out, new(big.Int).Set(o.PK.Y))
	}
	for _, s := range sigs {
		out = append(out, big.NewInt(int64(s.Index)))
	}
	for _, pick := range []func(NoirSignature) *big.Int{
		func(s NoirSignature) *big.Int { return s.SLo },
		func(s NoirSignature) *big.Int { return s.SHi },
		func(s NoirSignature) *big.Int { return s.ELo },
		func(s NoirSignature) *big.Int { return s.EHi },
	} {
		for _, s := range sigs {
			out = append(out, new(big.Int).Set(pick(s)))
		}
	}
	if len(out) != CapsuleLen {
		return nil, fmt.Errorf("quorum: internal error, capsule has %d fields", len(out))
	}
	return out, nil
}
