package quorum

import (
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

// Proposal is what the round leader sends to everyone. It carries no value of its own:
// the payload is derived deterministically from Reports, so the leader can only choose
// WHICH reports to include, never the number.
type Proposal struct {
	SetID    uint32
	Feed     [32]byte
	Round    uint64
	IssuedAt uint64
	Leader   uint8
	Reports  []Report
}

func absDiff(a, b uint64) uint64 {
	if a > b {
		return a - b
	}
	return b - a
}

func median(vs []*big.Int) *big.Int {
	s := make([]*big.Int, len(vs))
	copy(s, vs)
	sort.Slice(s, func(i, j int) bool { return s[i].Cmp(s[j]) < 0 })
	n := len(s)
	if n%2 == 1 {
		return new(big.Int).Set(s[n/2])
	}
	sum := new(big.Int).Add(s[n/2-1], s[n/2])
	return sum.Rsh(sum, 1) // floor((a+b)/2)
}

// Derive validates a proposal and returns the canonical attestation every honest operator
// must compute from it. It never trusts the leader: every report is signature-checked.
//
// Field semantics under quorum:
//
//	value        median of operator values (even count: floor of the mean of the middle two)
//	observed_at  min over operator observed_at
//	source_count number of operator reports in the proposal
//	spread_bps   floor((max-min) * 10000 / median) across operator values
//	issued_at    leader time (must be within MaxClockSkew of the verifier's clock)
//	valid_until  issued_at + TTL
//	round_id     issued_at / Tick
func Derive(set *Set, pol Policy, p *Proposal, now time.Time) (*attest.Attestation, error) {
	if err := pol.check(); err != nil {
		return nil, err
	}
	switch {
	case p.SetID != set.ID:
		return nil, ErrWrongSet
	case p.Feed != attest.FeedID(pol.Feed):
		return nil, ErrWrongFeed
	case p.Round != pol.RoundAt(p.IssuedAt):
		return nil, fmt.Errorf("%w: round %d != issued_at/tick", ErrWrongRound, p.Round)
	case p.Leader != pol.Leader(set, p.Round):
		return nil, fmt.Errorf("%w: got %d want %d", ErrWrongLeader, p.Leader, pol.Leader(set, p.Round))
	}
	if absDiff(p.IssuedAt, uint64(now.Unix())) > uint64(pol.MaxClockSkew/time.Second) {
		return nil, fmt.Errorf("%w: issued_at %d, now %d", ErrStale, p.IssuedAt, now.Unix())
	}

	need := pol.MinReports
	if set.Threshold > need {
		need = set.Threshold
	}
	if len(p.Reports) < need {
		return nil, fmt.Errorf("%w: %d < %d", ErrNotEnoughReports, len(p.Reports), need)
	}

	seen := make(map[uint8]struct{}, len(p.Reports))
	values := make([]*big.Int, 0, len(p.Reports))
	minObserved := ^uint64(0)
	maxAge := uint64(pol.MaxReportAge / time.Second)

	for i := range p.Reports {
		r := &p.Reports[i]
		if _, dup := seen[r.Operator]; dup {
			return nil, fmt.Errorf("%w: %d", ErrDuplicateOperator, r.Operator)
		}
		seen[r.Operator] = struct{}{}

		switch {
		case r.SetID != set.ID:
			return nil, fmt.Errorf("%w: report of operator %d", ErrWrongSet, r.Operator)
		case r.Feed != p.Feed:
			return nil, fmt.Errorf("%w: report of operator %d", ErrWrongFeed, r.Operator)
		case r.Round != p.Round:
			return nil, fmt.Errorf("%w: report of operator %d", ErrWrongRound, r.Operator)
		case r.Decimals != pol.Decimals:
			return nil, fmt.Errorf("%w: decimals of operator %d", ErrBadReport, r.Operator)
		}
		if err := r.Verify(set); err != nil {
			return nil, err
		}
		if r.ObservedAt > p.IssuedAt || p.IssuedAt-r.ObservedAt > maxAge {
			return nil, fmt.Errorf("%w: observation of operator %d", ErrStale, r.Operator)
		}
		if r.ObservedAt < minObserved {
			minObserved = r.ObservedAt
		}
		values = append(values, r.Value)
	}

	med := median(values)
	lo, hi := values[0], values[0]
	for _, v := range values[1:] {
		if v.Cmp(lo) < 0 {
			lo = v
		}
		if v.Cmp(hi) > 0 {
			hi = v
		}
	}
	spread := new(big.Int).Sub(hi, lo)
	spread.Mul(spread, big.NewInt(10000))
	spread.Div(spread, med)
	if !spread.IsUint64() || spread.Uint64() > 0xFFFFFFFF {
		return nil, fmt.Errorf("%w: spread overflows u32", ErrBadReport)
	}

	a := &attest.Attestation{
		Version:       attest.Version,
		FeedID:        p.Feed,
		Value:         med,
		Decimals:      pol.Decimals,
		ObservedAt:    minObserved,
		IssuedAt:      p.IssuedAt,
		ValidUntil:    p.IssuedAt + uint64(pol.TTL/time.Second),
		RoundID:       p.Round,
		SourceCount:   uint8(len(values)),
		SpreadBps:     uint32(spread.Uint64()),
		OperatorSetID: set.ID,
	}
	if err := a.Validate(); err != nil {
		return nil, err
	}
	return a, nil
}

// ValidateForVote is the follower side: Derive plus the check against the follower's OWN
// independent observation. A follower with no local observation must not sign.
func ValidateForVote(set *Set, pol Policy, self uint8, own *Report, p *Proposal, now time.Time) (*attest.Attestation, error) {
	att, err := Derive(set, pol, p, now)
	if err != nil {
		return nil, err
	}
	if own == nil || own.Operator != self || own.Round != p.Round || own.SetID != set.ID || own.Feed != p.Feed || own.Value == nil {
		return nil, ErrNoLocalObservation
	}
	if own.ObservedAt > p.IssuedAt || p.IssuedAt-own.ObservedAt > uint64(pol.MaxReportAge/time.Second) {
		return nil, fmt.Errorf("%w: local observation", ErrStale)
	}
	diff := new(big.Int).Sub(own.Value, att.Value)
	diff.Abs(diff)
	diff.Mul(diff, big.NewInt(10000))
	limit := new(big.Int).Mul(att.Value, big.NewInt(int64(pol.MaxLocalDeviationBps)))
	if diff.Cmp(limit) > 0 {
		return nil, fmt.Errorf("%w: local %s, proposed %s", ErrDeviation, own.Value, att.Value)
	}
	return att, nil
}
