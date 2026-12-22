package explorer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/pkg/vdiclient"
)

type Config struct {
	Set   *quorum.Set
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

// statusDoc is what an operator's GET /v1/status returns (only the fields we use).
type statusDoc struct {
	Operator      uint8  `json:"operator"`
	OperatorSetID uint32 `json:"operator_set_id"`
	TickSeconds   int64  `json:"tick_seconds"`
	Equivocations int    `json:"equivocations"`
	Feeds         []struct {
		Feed        string `json:"feed"`
		LatestRound uint64 `json:"latest_round"`
		IssuedAt    uint64 `json:"latest_issued_at"`
		Expired     bool   `json:"expired"`
	} `json:"feeds"`
}

// opState is everything we have actually OBSERVED about one operator. Zero value = nothing
// observed = every derived status is Unknown.
type opState struct {
	polled      bool
	reachable   bool
	apiOK       bool
	apiProblem  string
	lastAttempt time.Time
	lastOK      time.Time
	latencyMs   int64
	lastError   string
	status      *statusDoc // last successful /v1/status
	fetchOK     int        // certificates fetched in the last cycle that verified
	fetchBad    int        // ... that did not
	badReason   string
}

type Poller struct {
	cfg Config

	mu        sync.RWMutex
	ops       map[uint8]*opState
	cycles    int
	lastDone  time.Time
	tick      time.Duration
	knownFeed map[string]bool // every feed any operator has told us about

	cycleMu      sync.Mutex
	lastFinished time.Time // wall clock, for the refresh rate limit
}

func NewPoller(c Config) (*Poller, error) {
	if c.Set == nil || c.Store == nil {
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
	p := &Poller{cfg: c, ops: map[uint8]*opState{}, tick: c.Tick, knownFeed: map[string]bool{}}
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
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.pollOperator(cctx, op)
		}()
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

func feedPath(feed string, tail string) string {
	parts := strings.Split(feed, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return "/v1/attestations/" + strings.Join(parts, "/") + "/" + tail
}

func (p *Poller) pollOperator(ctx context.Context, op quorum.Operator) {
	t0 := time.Now()
	var st statusDoc
	err := p.get(ctx, op.URL, "/v1/status", &st)
	latency := time.Since(t0).Milliseconds()
	now := p.now()

	if err != nil {
		reason := classify(err)
		p.mu.Lock()
		s := p.ops[op.ID]
		s.polled, s.reachable, s.apiOK, s.lastAttempt = true, false, false, now
		s.latencyMs, s.lastError, s.apiProblem = latency, reason, ""
		s.fetchOK, s.fetchBad, s.badReason = 0, 0, ""
		p.mu.Unlock()
		p.heartbeat(Heartbeat{OperatorID: op.ID, At: now.Unix(), OK: false, LatencyMs: latency, Error: reason})
		return
	}

	apiOK, problem := true, ""
	switch {
	case st.OperatorSetID != p.cfg.Set.ID:
		apiOK, problem = false, fmt.Sprintf("serves operator set %d, expected %d", st.OperatorSetID, p.cfg.Set.ID)
	case st.Operator != op.ID:
		apiOK, problem = false, fmt.Sprintf("identifies as operator %d, expected %d", st.Operator, op.ID)
	}

	var okN, badN int
	var badReason string
	if st.OperatorSetID == p.cfg.Set.ID { // certificates of another set are not ours to verify
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 8)
		for _, f := range st.Feeds {
			wg.Add(1)
			sem <- struct{}{}
			go func(feed string) {
				defer wg.Done()
				defer func() { <-sem }()
				got, err := p.fetchFeed(ctx, op, feed)
				mu.Lock()
				defer mu.Unlock()
				switch {
				case err != nil:
					badN++
					badReason = err.Error()
				case got:
					okN++
				}
			}(f.Feed)
		}
		wg.Wait()
	}

	var latest uint64
	for _, f := range st.Feeds {
		if f.LatestRound > latest {
			latest = f.LatestRound
		}
	}

	p.mu.Lock()
	s := p.ops[op.ID]
	s.polled, s.reachable, s.apiOK, s.apiProblem = true, true, apiOK, problem
	s.lastAttempt, s.lastOK, s.latencyMs, s.lastError = now, now, latency, ""
	s.status, s.fetchOK, s.fetchBad, s.badReason = &st, okN, badN, badReason
	if st.TickSeconds > 0 {
		p.tick = time.Duration(st.TickSeconds) * time.Second
	}
	for _, f := range st.Feeds {
		p.knownFeed[f.Feed] = true
	}
	p.mu.Unlock()
	p.heartbeat(Heartbeat{OperatorID: op.ID, At: now.Unix(), OK: true, LatencyMs: latency, LatestRound: latest})
}

func (p *Poller) heartbeat(h Heartbeat) {
	if err := p.cfg.Store.AddHeartbeat(h); err != nil {
		p.cfg.Log.Warn("heartbeat not stored", "operator", h.OperatorID, "err", err)
	}
}

// fetchFeed pulls an operator's latest certificate for a feed and ingests it. It returns
// whether a certificate was fetched and verified; an error means the operator served
// something that failed verification.
func (p *Poller) fetchFeed(ctx context.Context, op quorum.Operator, feed string) (bool, error) {
	var a vdiclient.Attestation
	if err := p.get(ctx, op.URL, feedPath(feed, "latest"), &a); err != nil {
		if errors.Is(err, errNoCert) {
			return false, nil
		}
		return false, nil // transport problems are reachability, not verification
	}
	if err := p.Ingest(&a, feed, op.ID); err != nil {
		p.cfg.Log.Warn("certificate rejected", "operator", op.ID, "feed", feed, "err", err)
		return false, err
	}
	// first time we see this feed: walk back a few slots so history is not empty
	if n, err := p.cfg.Store.CountFeed(p.cfg.Set.ID, feed); err == nil && n <= 1 {
		p.backfill(ctx, op, feed, a.RoundID)
	}
	return true, nil
}

func (p *Poller) backfill(ctx context.Context, op quorum.Operator, feed string, from uint64) {
	for i := uint64(1); i <= uint64(p.cfg.Backfill) && i < from; i++ {
		var a vdiclient.Attestation
		if err := p.get(ctx, op.URL, feedPath(feed, fmt.Sprint(from-i)), &a); err != nil {
			continue // skipped slots are normal
		}
		if err := p.Ingest(&a, feed, op.ID); err != nil {
			p.cfg.Log.Debug("backfill certificate rejected", "feed", feed, "round", from-i, "err", err)
		}
	}
}

// Ingest validates a certificate and stores it. Nothing unverified ever reaches the
// database: payload shape, domain, field consistency, the operator set and every signature
// are checked, and the timestamps must be sane.
func (p *Poller) Ingest(a *vdiclient.Attestation, expectedFeed string, source uint8) error {
	if a.Feed != expectedFeed {
		return fmt.Errorf("answered for feed %q, asked for %q", a.Feed, expectedFeed)
	}
	d := DecodePayload(a.PayloadHex)
	if !d.OK {
		return fmt.Errorf("invalid payload: %s", strings.Join(d.Errors, " "))
	}
	if err := a.Verify(p.cfg.Set); err != nil {
		return fmt.Errorf("verification failed: %w", err)
	}
	if a.IssuedAt < a.ObservedAt || a.ValidUntil <= a.IssuedAt {
		return errors.New("timestamps out of order")
	}
	if int64(a.IssuedAt) > p.now().Unix()+300 {
		return errors.New("issued_at is in the future")
	}
	if _, ok := new(big.Int).SetString(a.Value, 10); !ok {
		return errors.New("value is not an integer")
	}
	row := &Att{
		SetID: a.OperatorSetID, Feed: a.Feed, RoundID: a.RoundID, Value: a.Value, Decimals: a.Decimals,
		ObservedAt: int64(a.ObservedAt), IssuedAt: int64(a.IssuedAt), ValidUntil: int64(a.ValidUntil),
		SourceCount: a.SourceCount, SpreadBps: a.SpreadBps, PayloadHex: a.PayloadHex, Digest: a.DigestHex,
		Threshold: p.cfg.Set.Threshold, SourceOperator: source,
	}
	for _, s := range a.Signatures {
		row.Signatures = append(row.Signatures, SigRow{SignerID: s.SignerID, S: s.S, E: s.E})
	}
	_, err := p.cfg.Store.Save(row)
	if errors.Is(err, ErrConflict) {
		p.cfg.Log.Error("CONFLICTING CERTIFICATE: two valid certificates for one round", "feed", a.Feed, "round", a.RoundID, "operator", source)
		return nil // the certificate was valid; the conflict is recorded and surfaced globally
	}
	return err
}
