package node

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
)

// Observation is one operator's own view of a feed, already scaled to the feed's decimals.
type Observation struct {
	Value       *big.Int
	Decimals    uint8
	ObservedAt  uint64
	SourceCount uint8
	SpreadBps   uint32
}

// Source produces the operator's independent observation. Tests plug in fakes.
type Source interface {
	Observe(ctx context.Context, feed string) (Observation, error)
}

// AggregatorSource adapts the existing providers + aggregator pipeline. All feeds are
// refreshed together and cached briefly, so 30 feeds do not mean 30 rounds of provider calls.
type AggregatorSource struct {
	feeds []config.Feed
	byID  map[string]config.Feed
	ttl   time.Duration
	clock func() time.Time

	mu  sync.Mutex
	at  time.Time
	res map[string]aggregator.Result
}

func NewAggregatorSource(feeds []config.Feed, cacheTTL time.Duration) *AggregatorSource {
	s := &AggregatorSource{feeds: feeds, byID: map[string]config.Feed{}, ttl: cacheTTL, clock: time.Now}
	for _, f := range feeds {
		s.byID[f.ID] = f
	}
	return s
}

func (s *AggregatorSource) refresh(ctx context.Context) {
	now := s.clock()
	quotes, _ := aggregator.Collect(ctx, s.feeds) // per-provider errors surface as missing quotes -> status
	res := make(map[string]aggregator.Result, len(s.feeds))
	for _, f := range s.feeds {
		res[f.ID] = aggregator.Aggregate(f, quotes[f.ID], now)
	}
	s.res, s.at = res, now
}

func (s *AggregatorSource) Observe(ctx context.Context, feed string) (Observation, error) {
	f, ok := s.byID[feed]
	if !ok {
		return Observation{}, fmt.Errorf("%w: %s", ErrUnknownFeed, feed)
	}
	s.mu.Lock()
	if s.res == nil || s.clock().Sub(s.at) > s.ttl {
		s.refresh(ctx)
	}
	r := s.res[feed]
	s.mu.Unlock()

	if r.Status != aggregator.OK {
		return Observation{}, fmt.Errorf("node: %s: aggregator status %q", feed, r.Status)
	}
	if n := len(r.Used); n == 0 || n > 255 {
		return Observation{}, errors.New("node: bad source count")
	}
	v, err := attest.PriceToValue(r.Price, uint8(f.Decimals))
	if err != nil {
		return Observation{}, err
	}
	bps, err := attest.SpreadPctToBps(r.SpreadPct)
	if err != nil {
		return Observation{}, err
	}
	return Observation{
		Value: v, Decimals: uint8(f.Decimals), ObservedAt: uint64(r.ObservedAt),
		SourceCount: uint8(len(r.Used)), SpreadBps: bps,
	}, nil
}
