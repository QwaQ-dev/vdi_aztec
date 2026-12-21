// Package node is one operator's runtime in the 3-of-5 quorum: it answers the other
// operators' requests (observe / propose / certificate) and, when it is the leader of a
// (feed, round), drives the round to a certificate.
package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
)

var (
	ErrNotLeader   = errors.New("node: not the leader of this feed and round")
	ErrSlotElapsed = errors.New("node: slot elapsed before the proposal was ready")
	ErrUnknownFeed = errors.New("node: unknown feed")
)

type Config struct {
	ID        uint8
	SecretKey *big.Int
	Set       *quorum.Set
	Store     *store.Store
	Source    Source
	Policies  []quorum.Policy // one per feed; all must share the same Tick

	Clock func() time.Time // default time.Now
	HTTP  *http.Client     // default &http.Client{}
	Log   *slog.Logger     // default slog.Default()

	AuthSkew       time.Duration // default 60s
	ObserveTimeout time.Duration // default 4s: leader waiting for reports
	VoteTimeout    time.Duration // default 4s: leader waiting for signatures
	ReportGrace    time.Duration // default 300ms: extra wait for stragglers once enough reports are in
	RetryDelay     time.Duration // default 1s: pause before re-asking peers inside the same slot
	Retries        int           // default 2: extra attempts per phase inside the same slot
}

type feedState struct {
	pol quorum.Policy
	id  [32]byte
}

type Node struct {
	id    uint8
	sk    *big.Int
	set   *quorum.Set
	st    *store.Store
	src   Source
	voter *quorum.Voter

	feeds map[[32]byte]*feedState
	order []*feedState
	peers []quorum.Operator

	now  func() time.Time
	hc   *http.Client
	log  *slog.Logger
	tick time.Duration

	authSkew, observeTimeout, voteTimeout, grace, retryDelay time.Duration
	retries                                                  int

	obsMu sync.Mutex // serialises creation of our own report
}

func New(c Config) (*Node, error) {
	if c.Set == nil || c.Store == nil || c.Source == nil || c.SecretKey == nil {
		return nil, errors.New("node: set, store, source and secret key are required")
	}
	voter, err := quorum.NewVoter(c.ID, c.SecretKey, c.Set, c.Store.Guard())
	if err != nil {
		return nil, err
	}
	if len(c.Policies) == 0 {
		return nil, errors.New("node: no feeds configured")
	}
	n := &Node{
		id: c.ID, sk: c.SecretKey, set: c.Set, st: c.Store, src: c.Source, voter: voter,
		feeds: map[[32]byte]*feedState{}, now: c.Clock, hc: c.HTTP, log: c.Log,
		authSkew: c.AuthSkew, observeTimeout: c.ObserveTimeout, voteTimeout: c.VoteTimeout, grace: c.ReportGrace,
		retryDelay: c.RetryDelay, retries: c.Retries,
	}
	if n.now == nil {
		n.now = time.Now
	}
	if n.hc == nil {
		n.hc = &http.Client{}
	}
	if n.log == nil {
		n.log = slog.Default()
	}
	if n.authSkew == 0 {
		n.authSkew = 60 * time.Second
	}
	if n.observeTimeout == 0 {
		n.observeTimeout = 4 * time.Second
	}
	if n.voteTimeout == 0 {
		n.voteTimeout = 4 * time.Second
	}
	if n.grace == 0 {
		n.grace = 300 * time.Millisecond
	}
	if n.retryDelay == 0 {
		n.retryDelay = time.Second
	}
	if n.retries == 0 {
		n.retries = 2
	}
	for _, p := range c.Policies {
		if err := p.Validate(); err != nil {
			return nil, fmt.Errorf("node: feed %s: %w", p.Feed, err)
		}
		if n.tick == 0 {
			n.tick = p.Tick
		} else if p.Tick != n.tick {
			return nil, errors.New("node: all feeds must share one tick")
		}
		fs := &feedState{pol: p, id: attest.FeedID(p.Feed)}
		if _, dup := n.feeds[fs.id]; dup {
			return nil, fmt.Errorf("node: duplicate feed %s", p.Feed)
		}
		n.feeds[fs.id] = fs
		n.order = append(n.order, fs)
	}
	for _, o := range c.Set.Operators() {
		if o.ID != c.ID {
			n.peers = append(n.peers, o)
		}
	}
	return n, nil
}

func (n *Node) feedByName(name string) (*feedState, bool) {
	fs, ok := n.feeds[attest.FeedID(name)]
	return fs, ok
}

func (n *Node) need(fs *feedState) int {
	if fs.pol.MinReports > n.set.Threshold {
		return fs.pol.MinReports
	}
	return n.set.Threshold
}

// ownReport returns this operator's report for (feed, round): the stored one if it exists,
// otherwise a fresh observation, signed and stored. An operator therefore never produces
// two different reports for one round, even if asked repeatedly or concurrently.
func (n *Node) ownReport(ctx context.Context, fs *feedState, round uint64) (*quorum.Report, error) {
	n.obsMu.Lock()
	defer n.obsMu.Unlock()

	r, err := n.st.Report(n.set.ID, fs.id, round, n.id)
	if err == nil {
		return r, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	obs, err := n.src.Observe(ctx, fs.pol.Feed)
	if err != nil {
		return nil, fmt.Errorf("node: observe %s: %w", fs.pol.Feed, err)
	}
	if obs.Value == nil || obs.Value.Sign() <= 0 || obs.Decimals != fs.pol.Decimals || obs.SourceCount == 0 {
		return nil, fmt.Errorf("node: observe %s: unusable observation", fs.pol.Feed)
	}
	observed := obs.ObservedAt
	if now := uint64(n.now().Unix()); observed > now {
		observed = now
	}
	rep := quorum.Report{
		Operator: n.id, SetID: n.set.ID, Feed: fs.id, Round: round, Value: obs.Value, Decimals: obs.Decimals,
		ObservedAt: observed, SourceCount: obs.SourceCount, SpreadBps: obs.SpreadBps,
	}
	if err := quorum.SignReport(n.sk, &rep); err != nil {
		return nil, err
	}
	if err := n.st.SaveReport(&rep, true); err != nil {
		return nil, err
	}
	return &rep, nil
}

// ---- HTTP server side ----

func (n *Node) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "operator": n.id, "set_id": n.set.ID})
	})
	mux.HandleFunc("/p2p/observe", n.endpoint("observe", n.handleObserve))
	mux.HandleFunc("/p2p/propose", n.endpoint("propose", n.handlePropose))
	mux.HandleFunc("/p2p/certificate", n.endpoint("certificate", n.handleCertificate))
	return mux
}

func (n *Node) endpoint(typ string, h func(context.Context, *Envelope) (any, *apiError)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		env, aerr := n.open(w, r, typ)
		if aerr != nil {
			writeError(w, aerr)
			return
		}
		out, aerr := h(r.Context(), env)
		if aerr != nil {
			n.log.Debug("rejected", "type", typ, "from", env.From, "code", aerr.Code, "err", aerr.Msg)
			writeError(w, aerr)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, e *apiError) { writeJSON(w, e.Status, e) }

func classify(err error) *apiError {
	status, code := http.StatusUnprocessableEntity, "rejected"
	switch {
	case errors.Is(err, quorum.ErrConflict):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, quorum.ErrNoLocalObservation):
		status, code = http.StatusPreconditionFailed, "no_local_observation"
	case errors.Is(err, quorum.ErrDeviation):
		status, code = http.StatusUnprocessableEntity, "deviation"
	case errors.Is(err, quorum.ErrStale):
		status, code = http.StatusConflict, "stale"
	case errors.Is(err, quorum.ErrWrongLeader):
		status, code = http.StatusForbidden, "wrong_leader"
	}
	return &apiError{Status: status, Code: code, Msg: err.Error()}
}

func (n *Node) roundIsCurrent(fs *feedState, round uint64) bool {
	cur := fs.pol.RoundAt(uint64(n.now().Unix()))
	return round+1 >= cur && round <= cur+1
}

func (n *Node) handleObserve(ctx context.Context, env *Envelope) (any, *apiError) {
	var req observeReq
	if err := json.Unmarshal(env.Body, &req); err != nil {
		return nil, &apiError{http.StatusBadRequest, "bad_json", "malformed body"}
	}
	feed, err := parseHex32(req.Feed)
	if err != nil {
		return nil, &apiError{http.StatusBadRequest, "bad_feed", err.Error()}
	}
	fs, ok := n.feeds[feed]
	if !ok {
		return nil, &apiError{http.StatusNotFound, "unknown_feed", "feed is not served by this node"}
	}
	if !n.roundIsCurrent(fs, req.Round) {
		return nil, &apiError{http.StatusConflict, "stale", "round is not current"}
	}
	if want := fs.pol.Leader(n.set, req.Round); env.From != want {
		return nil, &apiError{http.StatusForbidden, "wrong_leader", fmt.Sprintf("sender %d is not the leader (%d)", env.From, want)}
	}
	r, err := n.ownReport(ctx, fs, req.Round)
	if err != nil {
		n.log.Warn("cannot produce a report", "feed", fs.pol.Feed, "round", req.Round, "err", err)
		return nil, &apiError{http.StatusServiceUnavailable, "no_observation", err.Error()}
	}
	return toWireReport(*r), nil
}

func (n *Node) handlePropose(_ context.Context, env *Envelope) (any, *apiError) {
	var wp wireProposal
	if err := json.Unmarshal(env.Body, &wp); err != nil {
		return nil, &apiError{http.StatusBadRequest, "bad_json", "malformed body"}
	}
	p, err := wp.toProposal()
	if err != nil {
		return nil, &apiError{http.StatusBadRequest, "bad_proposal", err.Error()}
	}
	fs, ok := n.feeds[p.Feed]
	if !ok {
		return nil, &apiError{http.StatusNotFound, "unknown_feed", "feed is not served by this node"}
	}
	if env.From != p.Leader {
		return nil, &apiError{http.StatusForbidden, "wrong_leader", "the sender is not the proposal's leader"}
	}
	now := n.now()

	var own *quorum.Report
	if r, err := n.st.Report(n.set.ID, fs.id, p.Round, n.id); err == nil {
		own = r
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, &apiError{http.StatusInternalServerError, "store", err.Error()}
	}

	// Full validation first (this also verifies every report signature) ...
	if _, err := quorum.ValidateForVote(n.set, fs.pol, n.id, own, p, now); err != nil {
		return nil, classify(err)
	}
	// ... then remember the reports; a second, different report from the same operator for
	// this round is equivocation: we record it and do not vote.
	for i := range p.Reports {
		if err := n.st.SaveReport(&p.Reports[i], p.Reports[i].Operator == n.id); err != nil {
			return nil, classify(err)
		}
	}
	sig, err := n.voter.Handle(fs.pol, own, p, now)
	if err != nil {
		return nil, classify(err)
	}
	return toWireSig(*sig), nil
}

func (n *Node) handleCertificate(_ context.Context, env *Envelope) (any, *apiError) {
	var wc wireCert
	if err := json.Unmarshal(env.Body, &wc); err != nil {
		return nil, &apiError{http.StatusBadRequest, "bad_json", "malformed body"}
	}
	c, err := wc.toCert()
	if err != nil {
		return nil, &apiError{http.StatusBadRequest, "bad_certificate", err.Error()}
	}
	fs, ok := n.feeds[c.Attestation.FeedID]
	if !ok {
		return nil, &apiError{http.StatusNotFound, "unknown_feed", "feed is not served by this node"}
	}
	if want := fs.pol.Leader(n.set, c.Attestation.RoundID); env.From != want {
		return nil, &apiError{http.StatusForbidden, "wrong_leader", "certificate not sent by the round leader"}
	}
	if err := quorum.VerifyCertificate(n.set, c); err != nil {
		return nil, classify(err)
	}
	if err := n.st.SaveCertificate(c); err != nil {
		return nil, classify(err)
	}
	return map[string]bool{"stored": true}, nil
}
