package quorum

import (
	"fmt"
	"sort"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

type Operator struct {
	ID  uint8 // 1..255, 0 is reserved
	PK  attest.Point
	URL string
}

// Set is an immutable, versioned operator set. Threshold is a property of the set, so a
// move from 3-of-5 to 4-of-5 is a new Set with a new ID, not a code change.
type Set struct {
	ID        uint32
	Threshold int
	ops       []Operator // sorted by ID
}

func NewSet(id uint32, threshold int, ops []Operator) (*Set, error) {
	n := len(ops)
	if n == 0 || n > 255 {
		return nil, fmt.Errorf("%w: %d operators", ErrBadSet, n)
	}
	if threshold < 1 || threshold > n {
		return nil, fmt.Errorf("%w: threshold %d of %d", ErrBadSet, threshold, n)
	}
	s := &Set{ID: id, Threshold: threshold, ops: append([]Operator(nil), ops...)}
	sort.Slice(s.ops, func(i, j int) bool { return s.ops[i].ID < s.ops[j].ID })
	seenKey := map[string]uint8{}
	for i, o := range s.ops {
		if o.ID == 0 {
			return nil, fmt.Errorf("%w: operator id 0 is reserved", ErrBadSet)
		}
		if i > 0 && s.ops[i-1].ID == o.ID {
			return nil, fmt.Errorf("%w: duplicate operator id %d", ErrBadSet, o.ID)
		}
		if o.PK.Inf || o.PK.X == nil || o.PK.Y == nil || !o.PK.OnCurve() {
			return nil, fmt.Errorf("%w: operator %d public key is not on the curve", ErrBadSet, o.ID)
		}
		// The on-chain verifier counts signer INDICES. One key under two indices would let a
		// single operator count as two signers, so keys must be pairwise distinct.
		k := o.PK.X.String() + "," + o.PK.Y.String()
		if prev, dup := seenKey[k]; dup {
			return nil, fmt.Errorf("%w: operators %d and %d share a public key", ErrBadSet, prev, o.ID)
		}
		seenKey[k] = o.ID
	}
	return s, nil
}

func (s *Set) Size() int { return len(s.ops) }

func (s *Set) Operators() []Operator { return append([]Operator(nil), s.ops...) }

func (s *Set) Get(id uint8) (Operator, bool) {
	i := sort.Search(len(s.ops), func(i int) bool { return s.ops[i].ID >= id })
	if i < len(s.ops) && s.ops[i].ID == id {
		return s.ops[i], true
	}
	return Operator{}, false
}
