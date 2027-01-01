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
)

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
