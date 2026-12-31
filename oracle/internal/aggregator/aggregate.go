package aggregator

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/pkg/mathx"
)

type Status string

const (
	OK                  Status = "ok"
	NoData              Status = "no_data"
	InsufficientSources Status = "insufficient_sources"
	Disagreement        Status = "disagreement"
	MarketClosed        Status = "market_closed"
)

type Result struct {
	FeedID     string
	Status     Status
	Price      float64
	SpreadPct  float64
	ObservedAt int64
	Used       []string
	Note       string
}

func Aggregate(f config.Feed, quotes []Labeled, now time.Time) Result {
	res := Result{FeedID: f.ID}

	live := make([]Labeled, 0, len(quotes))
	invalid, stale, future := 0, 0, 0
	for _, q := range quotes {
		if q.Price <= 0 || math.IsNaN(q.Price) || math.IsInf(q.Price, 0) {
			invalid++
			continue
		}
		age := now.Sub(time.Unix(q.Timestamp, 0))
		if age > f.MaxAge {
			stale++
			continue
		}
		if age < -30*time.Second {
			future++
			continue
		}
		live = append(live, q)
	}
	if len(live) == 0 {
		res.Status = NoData
		res.Note = fmt.Sprintf("received=%d valid=0 invalid=%d stale=%d future=%d max_age=%s", len(quotes), invalid, stale, future, f.MaxAge)
		return res
	}

	if len(live) >= 3 {
		med := mathx.Median(prices(live))
		kept := make([]Labeled, 0, len(live))
		for _, q := range live {
			if mathx.PctDiff(q.Price, med) <= f.MaxDeviationPct {
				kept = append(kept, q)
			}
		}
		live = kept
	}

	if len(live) == 2 && mathx.PctDiff(live[0].Price, live[1].Price) > f.MaxDeviationPct {
		res.Status = Disagreement
		res.Note = fmt.Sprintf("two valid sources differ beyond max_deviation_pct=%.4f", f.MaxDeviationPct)
		return res
	}

	if len(live) < f.MinSources {
		res.Status = InsufficientSources
		res.Note = fmt.Sprintf("valid=%d required=%d invalid=%d stale=%d future=%d", len(live), f.MinSources, invalid, stale, future)
		return res
	}

	p := prices(live)
	res.Status = OK
	res.Price = mathx.Median(p)
	res.SpreadPct = (slices.Max(p) - slices.Min(p)) / res.Price * 100
	res.ObservedAt = live[0].Timestamp
	for _, q := range live {
		res.Used = append(res.Used, q.Provider)
		if q.Timestamp < res.ObservedAt {
			res.ObservedAt = q.Timestamp
		}
	}

	return res
}

func prices(qs []Labeled) []float64 {
	out := make([]float64, len(qs))
	for i, q := range qs {
		out[i] = q.Price
	}
	return out
}
