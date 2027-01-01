package typedfeeds

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
)

// FeedCategory classifies the source domain without constraining the V2 value type.
type FeedCategory string

const (
	CategoryMarket  FeedCategory = "market"
	CategoryRandom  FeedCategory = "randomness"
	CategoryNumeric FeedCategory = "numeric"

	ValueDecimal = "decimal"
	ValueEnum    = "enum"
	ValueObject  = "object"
)

// FeedDefinition is the runtime contract for one V2 feed. Schema and value
// encoding remain the responsibility of its handler; the registry owns identity
// and routing so adding a feed does not require editing Runtime's central switch.
type FeedDefinition struct {
	ID                 string       `json:"id"`
	Category           FeedCategory `json:"category"`
	ValueType          string       `json:"value_type"`
	Schema             string       `json:"schema"`
	SchemaVersion      uint8        `json:"schema_version"`
	Unit               string       `json:"unit,omitempty"`
	Decimals           uint8        `json:"decimals,omitempty"`
	MinSources         uint16       `json:"min_sources,omitempty"`
	QuorumToleranceBPS uint16       `json:"quorum_tolerance_bps,omitempty"`
	MaxAgeSeconds      uint64       `json:"max_age_seconds,omitempty"`
	Description        string       `json:"description,omitempty"`
	Enabled            bool         `json:"enabled"`
}

type FeedHandler func(context.Context) (V2Value, error)

type registeredFeed struct {
	definition FeedDefinition
	handler    FeedHandler
	feedID     [32]byte
}

// FeedRegistry is safe for concurrent reads after construction. Register feeds
// during startup, then treat the registry as immutable while serving requests.
type FeedRegistry struct {
	byName map[string]registeredFeed
	byID   map[[32]byte]registeredFeed
}

func NewFeedRegistry() *FeedRegistry {
	return &FeedRegistry{byName: make(map[string]registeredFeed), byID: make(map[[32]byte]registeredFeed)}
}

func (r *FeedRegistry) Register(def FeedDefinition, handler FeedHandler) error {
	if r == nil {
		return errors.New("typedfeeds registry: nil registry")
	}
	def.ID = strings.TrimSpace(def.ID)
	if def.ID == "" || handler == nil {
		return errors.New("typedfeeds registry: feed id and handler are required")
	}
	if def.Category == "" || def.ValueType == "" || def.Schema == "" || def.SchemaVersion == 0 {
		return fmt.Errorf("typedfeeds registry: feed %s requires category, value type, schema and schema version", def.ID)
	}
	if !def.Enabled {
		return fmt.Errorf("typedfeeds registry: cannot register disabled feed %s", def.ID)
	}
	if _, exists := r.byName[def.ID]; exists {
		return fmt.Errorf("typedfeeds registry: duplicate feed %s", def.ID)
	}
	id, err := attestv2.FeedID(def.ID)
	if err != nil {
		return err
	}
	if _, exists := r.byID[id]; exists {
		return fmt.Errorf("typedfeeds registry: feed ID collision for %s", def.ID)
	}
	entry := registeredFeed{definition: def, handler: handler, feedID: id}
	r.byName[def.ID] = entry
	r.byID[id] = entry
	return nil
}

func (r *FeedRegistry) Resolve(name string) (FeedDefinition, FeedHandler, bool) {
	if r == nil {
		return FeedDefinition{}, nil, false
	}
	entry, ok := r.byName[name]
	return entry.definition, entry.handler, ok
}

func (r *FeedRegistry) ResolveID(id [32]byte) (FeedDefinition, FeedHandler, bool) {
	if r == nil {
		return FeedDefinition{}, nil, false
	}
	entry, ok := r.byID[id]
	return entry.definition, entry.handler, ok
}

func (r *FeedRegistry) List() []FeedDefinition {
	if r == nil {
		return nil
	}
	out := make([]FeedDefinition, 0, len(r.byName))
	for _, entry := range r.byName {
		out = append(out, entry.definition)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func NewDefaultRegistry(numericFeeds []config.Feed, clock func() time.Time, tickDuration ...time.Duration) (*FeedRegistry, error) {
	if clock == nil {
		clock = time.Now
	}
	tick := 30 * time.Second
	if len(tickDuration) > 0 && tickDuration[0] > 0 {
		tick = tickDuration[0]
	}
	collector := &numericRoundCollector{feeds: append([]config.Feed(nil), numericFeeds...), tick: tick}
	r := NewFeedRegistry()
	marketFeeds := []string{"NYSE/MARKET_STATUS", "NASDAQ/MARKET_STATUS", "LSE/MARKET_STATUS"}
	for _, feedID := range marketFeeds {
		id := feedID
		err := r.Register(FeedDefinition{ID: id, Category: CategoryMarket, ValueType: ValueEnum, Schema: "market_status", SchemaVersion: 1, Description: "Exchange or FX market session status", Enabled: true}, func(ctx context.Context) (V2Value, error) {
			o, err := FetchMarketStatus(ctx, id)
			if err != nil {
				return V2Value{}, err
			}
			return MarketStatusV2(o)
		})
		if err != nil {
			return nil, err
		}
	}
	for _, feedID := range []string{"DRAND/MAINNET", "DRAND/QUICKNET"} {
		id := feedID
		err := r.Register(FeedDefinition{ID: id, Category: CategoryRandom, ValueType: ValueObject, Schema: "drand_beacon", SchemaVersion: 1, Description: "BLS-verified drand randomness beacon", Enabled: true}, func(ctx context.Context) (V2Value, error) {
			o, err := fetchDrand(ctx, id, drandRoundFromContext(ctx), clock().UTC().Truncate(tick))
			if err != nil {
				return V2Value{}, err
			}
			return DrandV2(o, true)
		})
		if err != nil {
			return nil, err
		}
	}
	for _, f := range numericFeeds {
		feed := f
		if strings.TrimSpace(feed.ID) == "" {
			return nil, errors.New("typedfeeds registry: numeric feed has empty id")
		}
		if feed.Decimals < 0 || feed.Decimals > 38 {
			return nil, fmt.Errorf("typedfeeds registry: numeric feed %s decimals outside 0..38", feed.ID)
		}
		minSources := feed.MinSources
		if minSources < 1 {
			minSources = 1
		}
		tolerancePct := feed.DeviationPct
		if tolerancePct <= 0 {
			tolerancePct = 0.5
		}
		if tolerancePct > 3 {
			return nil, fmt.Errorf("typedfeeds registry: numeric feed %s quorum tolerance %.4f%% exceeds 3%% safety cap", feed.ID, tolerancePct)
		}
		toleranceBPS := uint16(math.Round(tolerancePct * 100))
		if toleranceBPS == 0 {
			return nil, fmt.Errorf("typedfeeds registry: numeric feed %s quorum tolerance rounds to zero basis points", feed.ID)
		}
		err := r.Register(FeedDefinition{ID: feed.ID, Category: CategoryNumeric, ValueType: ValueDecimal, Schema: "uint", SchemaVersion: 1, Unit: feedQuoteUnit(feed.ID), Decimals: uint8(feed.Decimals), MinSources: uint16(minSources), QuorumToleranceBPS: toleranceBPS, MaxAgeSeconds: uint64(feed.MaxAge.Seconds()), Description: "Aggregated numeric market data", Enabled: true}, func(ctx context.Context) (V2Value, error) {
			return collector.observe(ctx, feed, clock())
		})
		if err != nil {
			return nil, err
		}
	}
	return r, nil
}

type numericRoundCollector struct {
	mu     sync.Mutex
	feeds  []config.Feed
	tick   time.Duration
	round  uint64
	loaded bool
	quotes map[string][]aggregator.Labeled
	errs   map[string]error
}

// observe batches all configured numeric feeds once per V2 round. Provider
// implementations can therefore use their native multi-symbol endpoints, and
// every feed in this operator's round is evaluated against the same upstream
// collection rather than triggering a separate request burst.
func (c *numericRoundCollector) observe(ctx context.Context, feed config.Feed, now time.Time) (V2Value, error) {
	if c.tick <= 0 {
		return V2Value{}, errors.New("typedfeeds: numeric collector has invalid tick")
	}
	round := uint64(now.Unix() / int64(c.tick.Seconds()))
	c.mu.Lock()
	if !c.loaded || c.round != round {
		collected, errs := aggregator.Collect(ctx, c.feeds)
		if err := ctx.Err(); err != nil {
			c.mu.Unlock()
			return V2Value{}, fmt.Errorf("typedfeeds: numeric provider collection interrupted: %w", err)
		}
		c.round, c.loaded, c.quotes, c.errs = round, true, collected, errs
		slog.Info("numeric provider round collected", "round", round, "feeds", len(c.feeds), "provider_errors", providerErrorStrings(errs))
	}
	quotes := append([]aggregator.Labeled(nil), c.quotes[feed.ID]...)
	errs := make(map[string]error, len(c.errs))
	for name, err := range c.errs {
		errs[name] = err
	}
	c.mu.Unlock()
	return aggregateNumeric(feed, quotes, errs, now)
}

func aggregateNumeric(feed config.Feed, quotes []aggregator.Labeled, errs map[string]error, now time.Time) (V2Value, error) {
	result := aggregator.AggregateExact(feed, quotes, now)
	if result.Status != aggregator.OK || result.Decimal == "" {
		ages := make(map[string]int64, len(quotes))
		for _, quote := range quotes {
			ages[quote.Provider] = int64(now.Sub(time.Unix(quote.Timestamp, 0)).Seconds())
		}
		slog.Warn("typed numeric aggregation failed", "feed", feed.ID, "status", result.Status, "quotes_received", len(quotes), "source_ages_seconds", ages, "min_sources", feed.MinSources, "max_age", feed.MaxAge, "max_deviation_pct", feed.MaxDeviationPct, "diagnostic", result.Note, "provider_errors", providerErrorStrings(errs))
		return V2Value{}, fmt.Errorf("typedfeeds: numeric feed %s aggregate %s (providers=%d, errors=%d): %s", feed.ID, result.Status, len(quotes), len(errs), result.Note)
	}
	slog.Debug("typed numeric aggregation succeeded", "feed", feed.ID, "decimal", result.Decimal, "sources", result.Used, "source_count", len(result.Used), "spread_pct", result.SpreadPct, "observed_at", result.ObservedAt)
	decimal := result.Decimal
	v, err := DecimalV2At(feed.ID, feedQuoteUnit(feed.ID), decimal, uint8(feed.Decimals), uint64(result.ObservedAt))
	if err != nil {
		return V2Value{}, err
	}
	v.SourceCount = uint16(len(result.Used))
	v.AggregationID = 1
	sources := append([]string(nil), result.Used...)
	sort.Strings(sources)
	v.Manifest = map[string]any{"sources": sources, "source_count": len(sources), "aggregation": "vdi_median_deviation_v1"}
	return v, nil
}

func providerErrorStrings(errs map[string]error) map[string]string {
	out := make(map[string]string, len(errs))
	for name, err := range errs {
		if err != nil {
			out[name] = err.Error()
		}
	}
	return out
}

func feedQuoteUnit(feedID string) string {
	_, quote, ok := strings.Cut(feedID, "/")
	if !ok || strings.TrimSpace(quote) == "" {
		return feedID
	}
	return strings.TrimSpace(quote)
}

// exactMedianDecimal calculates the median from source decimal strings rather
// than re-serializing the float64 median. The legacy aggregator still decides
// which observations are acceptable; this function preserves their decimal
// precision when constructing the V2 fixed-point value.
func exactMedianDecimal(quotes []aggregator.Labeled, used []string, decimals int) (string, error) {
	if len(used) == 0 || decimals < 0 || decimals > 38 {
		return "", errors.New("invalid source set or precision")
	}
	selected := make(map[string]bool, len(used))
	for _, name := range used {
		selected[name] = true
	}
	values := make([]*big.Rat, 0, len(used))
	for _, q := range quotes {
		if !selected[q.Provider] {
			continue
		}
		raw := strings.TrimSpace(q.Decimal)
		if raw == "" {
			raw = strconv.FormatFloat(q.Price, 'f', -1, 64)
		}
		rat, ok := new(big.Rat).SetString(raw)
		if !ok || rat.Sign() <= 0 {
			return "", fmt.Errorf("invalid provider decimal from %s", q.Provider)
		}
		values = append(values, rat)
	}
	if len(values) != len(used) {
		return "", errors.New("aggregated source list does not match provider quotes")
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Cmp(values[j]) < 0 })
	var median *big.Rat
	middle := len(values) / 2
	if len(values)%2 == 1 {
		median = new(big.Rat).Set(values[middle])
	} else {
		median = new(big.Rat).Add(values[middle-1], values[middle])
		median.Quo(median, big.NewRat(2, 1))
	}
	return median.FloatString(decimals), nil
}
