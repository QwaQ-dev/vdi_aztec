package explorer

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

type Config struct {
	Set   *quorum.Set
	V2Set *attestv2.OperatorSet
	Store *Store

	HTTP        *http.Client
	PollEvery   time.Duration // default 10s
	NodeTimeout time.Duration // default 2s: one slow operator must never hang the Explorer
	CycleBudget time.Duration // default 3 x NodeTimeout + 2s: upper bound for one whole poll cycle
	Tick        time.Duration // fallback slot length until an operator reports its own (default 5m)
	Backfill    int           // rounds fetched backwards the first time a feed is seen (default 12)
	// MinRefreshGap: a Refresh that starts sooner than this after the previous one is
	// skipped (default 1s; negative = no limit). Protects operators from a spammed button.
	MinRefreshGap time.Duration
	Retention     time.Duration // 0 = keep forever

	Now func() time.Time
	Log *slog.Logger
}

type opState struct {
	v2LatestIssued int64
	v2LatestExpiry int64
	v2ObservedTick time.Duration
	v2Reachable    bool
	v2APIProblem   string
	v2FetchOK      int
	v2FetchBad     int
	v2LastError    string
}

type Poller struct {
	cfg Config

	mu                  sync.RWMutex
	ops                 map[uint8]*opState
	cycles              int
	lastDone            time.Time
	knownV2Feed         map[string]V2FeedDefinition
	v2Tick              time.Duration
	v2TickObserved      bool
	v2BackfillDone      map[string]bool
	v2BackfillRun       map[string]bool
	v2BackfillCursor    map[string]uint64
	v2BackfillRemaining map[string]int
	v2BackfillInit      map[string]bool

	cycleMu      sync.Mutex
	lastFinished time.Time // wall clock, for the refresh rate limit
}

func NewPoller(c Config) (*Poller, error) {
	if c.V2Set == nil || c.Set == nil || c.Store == nil {
		return nil, errors.New("explorer: set and store are required")
	}
	if c.PollEvery == 0 {
		c.PollEvery = 10 * time.Second
	}
	if c.NodeTimeout == 0 {
		c.NodeTimeout = 2 * time.Second
	}
	if c.CycleBudget == 0 {
		c.CycleBudget = 3*c.NodeTimeout + 2*time.Second
	}
	if c.Tick == 0 {
		c.Tick = 5 * time.Minute
	}
	if c.Backfill == 0 {
		c.Backfill = 12
	}
	if c.MinRefreshGap == 0 {
		c.MinRefreshGap = time.Second
	} else if c.MinRefreshGap < 0 {
		c.MinRefreshGap = 0
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	if c.Log == nil {
		c.Log = slog.Default()
	}
	if c.HTTP == nil {
		c.HTTP = &http.Client{}
	}
	if c.V2Set != nil {
		if err := c.V2Set.Validate(); err != nil {
			return nil, fmt.Errorf("explorer: invalid V2 operator set: %w", err)
		}
		grumpkinAllowed := false
		for _, suite := range c.V2Set.AllowedSuites {
			if suite == attestv2.SuiteGrumpkin {
				grumpkinAllowed = true
			}
		}
		if !grumpkinAllowed {
			return nil, errors.New("explorer: V2 operator set does not allow Grumpkin signatures")
		}
		if c.V2Set.ID != c.Set.ID || int(c.V2Set.Threshold) != c.Set.Threshold {
			return nil, errors.New("explorer: registry and V2 operator set ID/threshold mismatch")
		}
		legacyOps := c.Set.Operators()
		if len(legacyOps) != len(c.V2Set.Operators) {
			return nil, errors.New("explorer: registry and V2 operator sets have different sizes")
		}
		for i, op := range legacyOps {
			pk := c.V2Set.Operators[i].PublicKey
			if op.PK.X.Cmp(pk.X) != 0 || op.PK.Y.Cmp(pk.Y) != 0 {
				return nil, fmt.Errorf("explorer: registry/operator key mismatch at index %d", i)
			}
		}
		if err := c.Store.InitV2(); err != nil {
			return nil, fmt.Errorf("explorer: initialize V2 store: %w", err)
		}
	}
	p := &Poller{cfg: c, ops: map[uint8]*opState{}, v2Tick: c.Tick, knownV2Feed: map[string]V2FeedDefinition{}, v2BackfillDone: map[string]bool{}, v2BackfillRun: map[string]bool{}, v2BackfillCursor: map[string]uint64{}, v2BackfillRemaining: map[string]int{}, v2BackfillInit: map[string]bool{}}
	for _, o := range c.Set.Operators() {
		p.ops[o.ID] = &opState{}
	}
	return p, nil
}

func (p *Poller) now() time.Time { return p.cfg.Now() }

// Run polls until ctx is cancelled.
func (p *Poller) Run(ctx context.Context) {
	p.Refresh(ctx)
	t := time.NewTicker(p.cfg.PollEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.Refresh(ctx)
		}
	}
}

// Refresh runs one poll cycle. Concurrent callers share a cycle: a call that arrives while
// one is running waits for it, and a call that comes sooner than MinRefreshGap after the
// previous cycle FINISHED does not poll again (so a slow cycle cannot be re-triggered by
// a hammered refresh button).
func (p *Poller) Refresh(ctx context.Context) {
	p.cycleMu.Lock()
	defer p.cycleMu.Unlock()
	if !p.lastFinished.IsZero() && time.Since(p.lastFinished) < p.cfg.MinRefreshGap {
		return
	}
	defer func() { p.lastFinished = time.Now() }()

	cctx, cancel := context.WithTimeout(ctx, p.cfg.CycleBudget)
	defer cancel()
	var wg sync.WaitGroup
	for _, op := range p.cfg.Set.Operators() {
		op := op
		wg.Add(1)
		go func() { defer wg.Done(); p.pollV2Operator(cctx, op) }()
	}
	wg.Wait()

	p.mu.Lock()
	p.cycles++
	p.lastDone = p.now()
	cycles := p.cycles
	p.mu.Unlock()

	if p.cfg.Retention > 0 && cycles%60 == 0 {
		if err := p.cfg.Store.Prune(p.now().Add(-p.cfg.Retention).Unix()); err != nil {
			p.cfg.Log.Warn("prune failed", "err", err)
		}
	}
}

func classify(err error) string {
	var ne net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()):
		return "timeout"
	case strings.Contains(err.Error(), "refused"):
		return "connection refused"
	case strings.Contains(err.Error(), "no such host"):
		return "host not found"
	default:
		var he *httpStatusError
		if errors.As(err, &he) {
			return fmt.Sprintf("http %d", he.code)
		}
		return "unreachable"
	}
}

type httpStatusError struct{ code int }

func (e *httpStatusError) Error() string { return fmt.Sprintf("http status %d", e.code) }

var errNoCert = errors.New("no certificate yet")

func (p *Poller) get(ctx context.Context, base, path string, out any) error {
	rctx, cancel := context.WithTimeout(ctx, p.cfg.NodeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(rctx, http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return err
	}
	resp, err := p.cfg.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return errNoCert
	}
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return &httpStatusError{resp.StatusCode}
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

type V2FeedDefinition struct {
	ID            string `json:"id"`
	Category      string `json:"category"`
	ValueType     string `json:"value_type"`
	Schema        string `json:"schema"`
	SchemaVersion uint8  `json:"schema_version"`
	Unit          string `json:"unit,omitempty"`
	Decimals      uint8  `json:"decimals,omitempty"`
	MaxAgeSeconds uint64 `json:"max_age_seconds,omitempty"`
	Description   string `json:"description,omitempty"`
	Enabled       bool   `json:"enabled"`
}

type v2StatusDoc struct {
	OperatorID    uint8  `json:"operator_id"`
	OperatorSetID uint32 `json:"operator_set_id"`
	TickSeconds   int64  `json:"tick_seconds"`
}
type v2FeedsDoc struct {
	Feeds []V2FeedDefinition `json:"feeds"`
}
type v2AttestationDoc struct {
	FeedID         string          `json:"feed_id"`
	Round          uint64          `json:"round"`
	IssuedAt       uint64          `json:"issued_at"`
	ValidUntil     uint64          `json:"valid_until"`
	Value          json.RawMessage `json:"value"`
	ValueCBOR      string          `json:"value_cbor"`
	SchemaCBOR     string          `json:"schema_cbor"`
	ManifestCBOR   string          `json:"manifest_cbor"`
	Header         string          `json:"header"`
	Certificate    string          `json:"certificate"`
	Signers        int             `json:"signers"`
	SourceVerified bool            `json:"source_verified"`
}

func v2FeedPath(feed, tail string) string {
	parts := strings.Split(feed, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return "/v2/attestations/" + strings.Join(parts, "/") + "/" + tail
}

func (p *Poller) pollV2Operator(ctx context.Context, op quorum.Operator) {
	var status v2StatusDoc
	if err := p.get(ctx, op.URL, "/v2/status", &status); err != nil {
		p.setV2OperatorError(op.ID, classify(err))
		return
	}
	if status.OperatorID != op.ID || status.OperatorSetID != p.cfg.V2Set.ID || status.TickSeconds <= 0 || status.TickSeconds > 86400 {
		p.setV2OperatorError(op.ID, "V2 operator identity, set or tick mismatch")
		return
	}
	p.mu.Lock()
	observedTick := time.Duration(status.TickSeconds) * time.Second
	if p.v2TickObserved && p.v2Tick != observedTick {
		p.mu.Unlock()
		p.setV2OperatorError(op.ID, "V2 operators disagree on round tick")
		return
	}
	p.v2Tick, p.v2TickObserved = observedTick, true
	p.mu.Unlock()
	var feeds v2FeedsDoc
	if err := p.get(ctx, op.URL, "/v2/feeds", &feeds); err != nil {
		p.setV2OperatorError(op.ID, "V2 feed registry unavailable: "+classify(err))
		return
	}
	p.mu.Lock()
	state := p.ops[op.ID]
	state.v2Reachable, state.v2APIProblem, state.v2LastError = true, "", ""
	seenFeeds := make(map[string]bool, len(feeds.Feeds))
	for _, feed := range feeds.Feeds {
		if !feed.Enabled {
			continue
		}
		if feed.ID == "" || feed.Category == "" || feed.ValueType == "" || feed.Schema == "" || feed.SchemaVersion == 0 || seenFeeds[feed.ID] {
			p.mu.Unlock()
			p.setV2OperatorError(op.ID, "V2 operator advertised an invalid feed registry")
			return
		}
		if _, err := attestv2.FeedID(feed.ID); err != nil {
			p.mu.Unlock()
			p.setV2OperatorError(op.ID, "V2 operator advertised an invalid feed ID")
			return
		}
		seenFeeds[feed.ID] = true
		if existing, ok := p.knownV2Feed[feed.ID]; ok && existing != feed {
			p.mu.Unlock()
			p.setV2OperatorError(op.ID, "V2 operators disagree on feed definition: "+feed.ID)
			return
		}
		p.knownV2Feed[feed.ID] = feed
	}
	p.mu.Unlock()
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	var okN, badN int
	var latestIssued, latestExpiry int64
	var badReason string
	for _, feed := range feeds.Feeds {
		if !feed.Enabled || feed.ID == "" {
			continue
		}
		feed := feed.ID
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			var doc v2AttestationDoc
			if err := p.get(ctx, op.URL, v2FeedPath(feed, "latest"), &doc); err != nil {
				if !errors.Is(err, errNoCert) {
					mu.Lock()
					badN++
					badReason = feed + ": " + err.Error()
					mu.Unlock()
				}
				return
			}
			if err := p.IngestV2(&doc, feed, op.ID); err != nil {
				mu.Lock()
				badN++
				badReason = feed + ": " + err.Error()
				mu.Unlock()
				return
			}
			p.maybeBackfillV2(ctx, op, feed, doc.Round)
			mu.Lock()
			if okN == 0 || int64(doc.IssuedAt) > latestIssued {
				latestIssued, latestExpiry = int64(doc.IssuedAt), int64(doc.ValidUntil)
			}
			okN++
			mu.Unlock()
		}()
	}
	wg.Wait()
	p.mu.Lock()
	state.v2LatestIssued, state.v2LatestExpiry, state.v2ObservedTick = latestIssued, latestExpiry, observedTick
	state.v2FetchOK, state.v2FetchBad, state.v2LastError = okN, badN, badReason
	p.mu.Unlock()
}

func (p *Poller) maybeBackfillV2(ctx context.Context, op quorum.Operator, feed string, latestRound uint64) {
	p.mu.Lock()
	if p.v2BackfillDone[feed] || p.v2BackfillRun[feed] {
		p.mu.Unlock()
		return
	}
	if !p.v2BackfillInit[feed] {
		p.v2BackfillInit[feed] = true
		if latestRound > 0 {
			p.v2BackfillCursor[feed] = latestRound - 1
		}
		p.v2BackfillRemaining[feed] = p.cfg.Backfill
	}
	cursor, remaining := p.v2BackfillCursor[feed], p.v2BackfillRemaining[feed]
	if cursor == 0 || remaining <= 0 {
		p.v2BackfillDone[feed] = true
		p.mu.Unlock()
		return
	}
	p.v2BackfillRun[feed] = true
	p.mu.Unlock()
	nextCursor, nextRemaining := p.backfillV2(ctx, op, feed, cursor, remaining)
	p.mu.Lock()
	p.v2BackfillRun[feed] = false
	p.v2BackfillCursor[feed], p.v2BackfillRemaining[feed] = nextCursor, nextRemaining
	if nextCursor == 0 || nextRemaining <= 0 {
		p.v2BackfillDone[feed] = true
	}
	p.mu.Unlock()
}

func (p *Poller) backfillV2(ctx context.Context, op quorum.Operator, feed string, cursor uint64, remaining int) (uint64, int) {
	for cursor > 0 && remaining > 0 {
		if ctx.Err() != nil {
			return cursor, remaining
		}
		var doc v2AttestationDoc
		err := p.get(ctx, op.URL, v2FeedPath(feed, fmt.Sprint(cursor)), &doc)
		if ctx.Err() != nil {
			return cursor, remaining
		}
		if err == nil {
			if err := p.IngestV2(&doc, feed, op.ID); err != nil {
				p.cfg.Log.Debug("V2 backfill certificate rejected", "feed", feed, "round", cursor, "err", err)
			}
		}
		cursor--
		remaining--
	}
	return cursor, remaining
}

func (p *Poller) setV2OperatorError(id uint8, reason string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if state := p.ops[id]; state != nil {
		state.v2Reachable = false
		state.v2APIProblem = reason
		state.v2LastError = reason
		state.v2FetchOK = 0
		state.v2FetchBad = 0
	}
}

// IngestV2 verifies the certificate, canonical schema/value/manifest bytes, all
// header commitments and the JSON projection before persisting any Explorer row.
func (p *Poller) IngestV2(doc *v2AttestationDoc, expectedFeed string, source uint8) error {
	if p.cfg.V2Set == nil {
		return errors.New("explorer: V2 ingestion is disabled")
	}
	if doc == nil {
		return errors.New("V2 response is empty")
	}
	if doc.FeedID != expectedFeed {
		return fmt.Errorf("V2 response feed mismatch: got %q, want %q", doc.FeedID, expectedFeed)
	}
	if p.ops[source] == nil {
		return fmt.Errorf("V2 response came from unknown operator %d", source)
	}
	feedID, err := attestv2.FeedID(expectedFeed)
	if err != nil {
		return err
	}
	decode := func(name, value string) ([]byte, error) {
		b, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			return nil, fmt.Errorf("invalid %s base64: %w", name, err)
		}
		return b, nil
	}
	valueCBOR, err := decode("value_cbor", doc.ValueCBOR)
	if err != nil {
		return err
	}
	schemaCBOR, err := decode("schema_cbor", doc.SchemaCBOR)
	if err != nil {
		return err
	}
	manifestCBOR, err := decode("manifest_cbor", doc.ManifestCBOR)
	if err != nil {
		return err
	}
	headerRaw, err := decode("header", doc.Header)
	if err != nil {
		return err
	}
	certificateRaw, err := decode("certificate", doc.Certificate)
	if err != nil {
		return err
	}
	cert, err := attestv2.DecodeCertificate(*p.cfg.V2Set, certificateRaw)
	if err != nil {
		return fmt.Errorf("V2 certificate verification failed: %w", err)
	}
	encodedHeader, err := cert.Header.Encode()
	if err != nil {
		return err
	}
	if !bytes.Equal(encodedHeader, headerRaw) {
		return errors.New("V2 response header differs from certificate header")
	}
	h := cert.Header
	if h.FeedID != feedID || h.OperatorSetID != p.cfg.V2Set.ID || h.NetworkID != p.cfg.V2Set.NetworkID {
		return errors.New("V2 header feed, network or operator set mismatch")
	}
	if h.RoundID != doc.Round || h.IssuedAt != doc.IssuedAt || h.ValidUntil != doc.ValidUntil || h.ValidUntil <= h.IssuedAt || h.ObservedAt > h.IssuedAt {
		return errors.New("V2 response metadata differs from signed header")
	}
	if h.IssuedAt > uint64(^uint64(0)>>1) || h.ValidUntil > uint64(^uint64(0)>>1) {
		return errors.New("V2 timestamp exceeds Explorer storage range")
	}
	p.mu.RLock()
	v2Tick := p.v2Tick
	p.mu.RUnlock()
	if v2Tick < time.Second || h.RoundID != h.IssuedAt/uint64(v2Tick/time.Second) {
		return errors.New("V2 round ID does not match issuance slot")
	}
	if int64(h.IssuedAt) > p.now().Unix()+300 {
		return errors.New("V2 issued_at is in the future")
	}
	if doc.Signers != len(cert.Signatures) {
		return errors.New("V2 signer count differs from certificate")
	}
	if _, err := attestv2.DecodeCanonicalCBOR(schemaCBOR); err != nil {
		return fmt.Errorf("invalid canonical V2 schema: %w", err)
	}
	decodedValue, err := attestv2.DecodeCanonicalCBOR(valueCBOR)
	if err != nil {
		return fmt.Errorf("invalid canonical V2 value: %w", err)
	}
	decodedManifest, err := attestv2.DecodeCanonicalCBOR(manifestCBOR)
	if err != nil {
		return fmt.Errorf("invalid canonical V2 manifest: %w", err)
	}
	if manifest, ok := decodedManifest.(map[string]any); ok {
		if rawCount, exists := manifest["source_count"]; exists {
			count, ok := rawCount.(uint64)
			if !ok || count != uint64(h.SourceCount) {
				return errors.New("V2 manifest source_count differs from signed header")
			}
		}
		if rawSources, exists := manifest["sources"]; exists {
			sources, ok := rawSources.([]any)
			if !ok || len(sources) != int(h.SourceCount) {
				return errors.New("V2 manifest source list differs from signed header")
			}
		}
		if rawAggregation, exists := manifest["aggregation_id"]; exists {
			aggregationID, ok := rawAggregation.(uint64)
			if !ok || aggregationID != uint64(h.AggregationID) {
				return errors.New("V2 manifest aggregation ID differs from signed header")
			}
		}
	}
	valueJSON, err := json.Marshal(decodedValue)
	if err != nil {
		return err
	}
	var supplied any
	valueDecoder := json.NewDecoder(bytes.NewReader(doc.Value))
	valueDecoder.UseNumber()
	if err := valueDecoder.Decode(&supplied); err != nil {
		return fmt.Errorf("invalid V2 JSON value: %w", err)
	}
	suppliedJSON, err := json.Marshal(supplied)
	if err != nil {
		return err
	}
	if !bytes.Equal(valueJSON, suppliedJSON) {
		return errors.New("V2 JSON value does not match signed canonical CBOR value")
	}
	schemaHash, err := attestv2.SchemaHash(schemaCBOR)
	if err != nil {
		return err
	}
	if schemaHash != h.SchemaHash {
		return errors.New("V2 schema hash mismatch")
	}
	valueHash, err := attestv2.ValueHash(schemaHash, valueCBOR)
	if err != nil {
		return err
	}
	if valueHash != h.ValueHash {
		return errors.New("V2 value hash mismatch")
	}
	sourceCommitment, err := attestv2.SourceCommitment(manifestCBOR)
	if err != nil {
		return err
	}
	if sourceCommitment != h.SourceCommitment {
		return errors.New("V2 source commitment mismatch")
	}
	sourceVerified := false
	if object, ok := decodedValue.(map[string]any); ok {
		if rawVerified, exists := object["verified"]; exists {
			verified, ok := rawVerified.(bool)
			if !ok {
				return errors.New("V2 verified field is not boolean")
			}
			sourceVerified = verified
		}
	}
	if sourceVerified != doc.SourceVerified {
		return errors.New("V2 source_verified flag differs from signed value")
	}
	digest, err := attestv2.HeaderDigest(h)
	if err != nil {
		return err
	}
	row := &V2Att{SetID: h.OperatorSetID, Feed: expectedFeed, RoundID: h.RoundID, IssuedAt: int64(h.IssuedAt), ValidUntil: int64(h.ValidUntil), ValueJSON: string(valueJSON), ValueCBOR: valueCBOR, SchemaCBOR: schemaCBOR, ManifestCBOR: manifestCBOR, Header: headerRaw, Certificate: certificateRaw, Signers: len(cert.Signatures), SourceVerified: sourceVerified, Digest: fmt.Sprintf("0x%064x", digest), SourceOperator: source}
	_, err = p.cfg.Store.SaveV2(row)
	if errors.Is(err, ErrConflict) {
		p.cfg.Log.Error("CONFLICTING V2 CERTIFICATE", "feed", expectedFeed, "round", h.RoundID, "operator", source)
		return ErrConflict
	}
	return err
}

func (p *Poller) V2Feeds() []V2FeedDefinition {
	set := make(map[string]V2FeedDefinition)
	p.mu.RLock()
	for id, feed := range p.knownV2Feed {
		set[id] = feed
	}
	p.mu.RUnlock()
	if p.cfg.V2Set != nil {
		if stored, err := p.cfg.Store.V2Feeds(p.cfg.V2Set.ID); err == nil {
			for _, id := range stored {
				if _, ok := set[id]; !ok {
					set[id] = V2FeedDefinition{ID: id, Enabled: true}
				}
			}
		}
	}
	out := make([]V2FeedDefinition, 0, len(set))
	for _, feed := range set {
		out = append(out, feed)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (p *Poller) V2Attestations(limit int) ([]V2Att, error) {
	if p.cfg.V2Set == nil {
		return nil, errors.New("explorer: V2 ingestion is disabled")
	}
	return p.cfg.Store.V2Recent(p.cfg.V2Set.ID, 0, limit)
}

func (p *Poller) V2Feed(id string) (V2FeedDefinition, error) {
	for _, feed := range p.V2Feeds() {
		if feed.ID == id {
			return feed, nil
		}
	}
	return V2FeedDefinition{}, ErrNotFound
}

func (p *Poller) V2RawAttestation(feed, target string) (*V2Att, error) {
	if p.cfg.V2Set == nil {
		return nil, errors.New("explorer: V2 ingestion is disabled")
	}
	if target == "latest" {
		return p.cfg.Store.V2Latest(p.cfg.V2Set.ID, feed)
	}
	round, err := strconv.ParseUint(target, 10, 64)
	if err != nil {
		return nil, ErrInvalidRound
	}
	return p.cfg.Store.V2ByRound(p.cfg.V2Set.ID, feed, round)
}

func (p *Poller) V2Attestation(feed, target string) (*V2AttestationView, error) {
	row, err := p.V2RawAttestation(feed, target)
	if err != nil {
		return nil, err
	}
	return ptrV2View(row.View(p.cfg.V2Set.ID, int(p.cfg.V2Set.Threshold))), nil
}

func ptrV2View(v V2AttestationView) *V2AttestationView { return &v }
