package aggregator

import (
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/config"
)

// ExactResult is the deterministic decimal aggregation result used by V2.
// No float conversion participates in value validity, filtering, or median.
type ExactResult struct {
	FeedID     string
	Status     Status
	Decimal    string
	SpreadPct  string
	ObservedAt int64
	Used       []string
	Note       string
}

func decimalQuote(q Labeled) (*big.Rat, error) {
	raw := q.Decimal
	if raw == "" {
		return nil, fmt.Errorf("provider %s supplied no exact decimal", q.Provider)
	}
	v, ok := new(big.Rat).SetString(raw)
	if !ok || v.Sign() <= 0 {
		return nil, fmt.Errorf("provider %s supplied invalid positive decimal %q", q.Provider, raw)
	}
	return v, nil
}

func ratMedian(values []*big.Rat) *big.Rat {
	s := make([]*big.Rat, len(values))
	for i, v := range values {
		s[i] = new(big.Rat).Set(v)
	}
	sort.Slice(s, func(i, j int) bool { return s[i].Cmp(s[j]) < 0 })
	mid := len(s) / 2
	if len(s)%2 == 1 {
		return new(big.Rat).Set(s[mid])
	}
	return new(big.Rat).Quo(new(big.Rat).Add(s[mid-1], s[mid]), big.NewRat(2, 1))
}

// exactPctDiff mirrors legacy PctDiff: abs(value-reference)/abs(reference)*100.
func exactPctDiff(a, b *big.Rat) *big.Rat {
	d := new(big.Rat).Sub(a, b)
	d.Abs(d)
	den := new(big.Rat).Abs(new(big.Rat).Set(b))
	if den.Sign() == 0 {
		return new(big.Rat).SetInt64(1 << 62)
	}
	return new(big.Rat).Mul(new(big.Rat).Quo(d, den), big.NewRat(100, 1))
}

func AggregateExact(f config.Feed, quotes []Labeled, now time.Time) ExactResult {
	res := ExactResult{FeedID: f.ID}
	type candidate struct {
		q Labeled
		v *big.Rat
	}
	live := make([]candidate, 0, len(quotes))
	invalid, stale, future := 0, 0, 0
	for _, q := range quotes {
		age := now.Sub(time.Unix(q.Timestamp, 0))
		if age > f.MaxAge {
			stale++
			continue
		}
		if age < -30*time.Second {
			future++
			continue
		}
		v, err := decimalQuote(q)
		if err != nil {
			invalid++
			continue
		}
		live = append(live, candidate{q: q, v: v})
	}
	if len(live) == 0 {
		res.Status = NoData
		res.Note = fmt.Sprintf("received=%d valid=0 invalid=%d stale=%d future=%d max_age=%s", len(quotes), invalid, stale, future, f.MaxAge)
		return res
	}
	threshold, ok := new(big.Rat).SetString(strconv.FormatFloat(f.MaxDeviationPct, 'f', -1, 64))
	if !ok || threshold.Sign() < 0 {
		res.Status = Disagreement
		res.Note = "invalid max deviation policy"
		return res
	}
	if len(live) >= 3 {
		vals := make([]*big.Rat, len(live))
		for i, c := range live {
			vals[i] = c.v
		}
		med := ratMedian(vals)
		kept := make([]candidate, 0, len(live))
		for _, c := range live {
			if exactPctDiff(c.v, med).Cmp(threshold) <= 0 {
				kept = append(kept, c)
			}
		}
		live = kept
	}
	if len(live) == 2 && exactPctDiff(live[0].v, live[1].v).Cmp(threshold) > 0 {
		res.Status = Disagreement
		res.Note = "two valid sources differ beyond max_deviation_pct=" + threshold.RatString()
		return res
	}
	if len(live) < f.MinSources {
		res.Status = InsufficientSources
		res.Note = fmt.Sprintf("valid=%d required=%d invalid=%d stale=%d future=%d", len(live), f.MinSources, invalid, stale, future)
		return res
	}
	vals := make([]*big.Rat, len(live))
	minv, maxv := live[0].v, live[0].v
	for i, c := range live {
		vals[i] = c.v
		if c.v.Cmp(minv) < 0 {
			minv = c.v
		}
		if c.v.Cmp(maxv) > 0 {
			maxv = c.v
		}
	}
	med := ratMedian(vals)
	spread := new(big.Rat).Mul(new(big.Rat).Quo(new(big.Rat).Sub(maxv, minv), med), big.NewRat(100, 1))
	res.Status = OK
	res.Decimal = med.FloatString(f.Decimals)
	res.SpreadPct = spread.FloatString(8)
	res.ObservedAt = live[0].q.Timestamp
	for _, c := range live {
		res.Used = append(res.Used, c.q.Provider)
		if c.q.Timestamp < res.ObservedAt {
			res.ObservedAt = c.q.Timestamp
		}
	}
	sort.Strings(res.Used)
	return res
}
