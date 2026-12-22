package quorum

import (
	"encoding/binary"
	"fmt"
	"sort"
	"time"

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

// Leader is deterministic round-robin over operator IDs; every node computes it locally.
func (s *Set) Leader(round uint64) uint8 {
	return s.ops[round%uint64(len(s.ops))].ID
}

// Policy is the per-feed protocol policy. It is agreed out of band (part of the spec /
// operator set release), not negotiated at runtime.
type Policy struct {
	Feed     string
	Decimals uint8

	TTL  time.Duration // valid_until = issued_at + TTL
	Tick time.Duration // round_id = issued_at / Tick (seconds)

	MaxReportAge time.Duration // issued_at - observed_at upper bound
	MaxClockSkew time.Duration // |issued_at - local now| upper bound

	// MinReports is the minimum number of operator reports in a proposal. The effective
	// minimum is max(MinReports, set.Threshold).
	MinReports int

	// MaxLocalDeviationBps: how far (in bps) the proposed value may be from the
	// follower's own observation before it refuses to sign.
	MaxLocalDeviationBps uint32
}

func (p Policy) check() error {
	switch {
	case p.Feed == "":
		return fmt.Errorf("%w: empty feed", ErrBadPolicy)
	case p.Tick < time.Second || p.Tick%time.Second != 0:
		return fmt.Errorf("%w: tick must be whole seconds >= 1s", ErrBadPolicy)
	case p.TTL < time.Second:
		return fmt.Errorf("%w: ttl", ErrBadPolicy)
	case p.MaxClockSkew < 0 || p.MaxReportAge <= 0:
		return fmt.Errorf("%w: skew/age", ErrBadPolicy)
	}
	return nil
}

func (p Policy) tickSeconds() uint64 { return uint64(p.Tick / time.Second) }

// RoundAt returns the slot (round_id) a timestamp belongs to.
func (p Policy) RoundAt(unix uint64) uint64 { return unix / p.tickSeconds() }

// Validate reports whether the policy itself is usable.
func (p Policy) Validate() error { return p.check() }

// Leader is the round leader FOR THIS FEED: round-robin over the set, shifted by a
// per-feed offset derived from the feed id, so different feeds are led by different
// operators within the same slot and the load spreads out. Fully deterministic.
func (p Policy) Leader(set *Set, round uint64) uint8 {
	f := attest.FeedID(p.Feed)
	off := binary.BigEndian.Uint64(f[24:]) % uint64(set.Size())
	return set.Leader(round + off)
}
