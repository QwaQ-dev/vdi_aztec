package explorer

import (
	"encoding/base64"

	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
)

type API struct {
	p          *Poller
	corsOrigin string

	trustProxy   bool
	attemptLimit *rateLimiter // every request
	cooldown     *rateLimiter // accepted proposals
	proposalMu   sync.Mutex
}

// Option adjusts the API.
type Option func(*API)

// TrustProxy takes the client address from X-Forwarded-For.
func TrustProxy(v bool) Option { return func(a *API) { a.trustProxy = v } }

// NewAPI returns the Explorer's HTTP handler. corsOrigin is the allowed browser origin
// ("*" for development, the site's origin in production).
func NewAPI(p *Poller, corsOrigin string, opts ...Option) http.Handler {
	a := &API{p: p, corsOrigin: corsOrigin,
		attemptLimit: &rateLimiter{max: 10, window: time.Hour},
		cooldown:     &rateLimiter{max: 1, window: 10 * time.Minute}}
	for _, o := range opts {
		o(a)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /api/v2/overview", a.v2Overview)
	mux.HandleFunc("GET /api/v2/operators", a.v2Operators)
	mux.HandleFunc("GET /api/v2/operators/{id}", a.v2Operator)
	mux.HandleFunc("GET /api/v2/feeds", a.v2Feeds)
	mux.HandleFunc("GET /api/v2/operator-set", a.v2OperatorSet)
	mux.HandleFunc("GET /api/v2/feeds/{id...}", a.v2Feed)
	mux.HandleFunc("GET /api/v2/attestations", a.v2Attestations)
	mux.HandleFunc("GET /api/v2/attestations/{id...}", a.v2Attestation)
	mux.HandleFunc("POST /api/feed-proposals", a.createProposal)
	// Same routes and shapes as an operator's public API, served from the Explorer's verified
	// store, for the Developers page and for CI checks.
	mux.HandleFunc("GET /v2/feeds", a.v2OperatorFeeds)
	mux.HandleFunc("GET /v2/feeds/{id...}", a.v2Feed)
	mux.HandleFunc("GET /v2/operator-set", a.v2OperatorSet)
	mux.HandleFunc("GET /v2/attestations/{id...}", a.v2OperatorAttestation)
	return a.wrap(mux)
}

func (a *API) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", a.corsOrigin)
		h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Content-Type, If-None-Match")
		h.Set("X-Content-Type-Options", "nosniff")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]any{"error": msg})
}

func live(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	live(w)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().UTC().Unix(), "pollerReady": a.p.Ready()})
}

const (
	defaultLimit = 50
	maxLimit     = 200
	maxQueryLen  = 100
)

func (a *API) v2Enabled(w http.ResponseWriter) bool {
	if a.p.cfg.V2Set == nil {
		fail(w, http.StatusServiceUnavailable, "V2 Explorer ingestion is not configured")
		return false
	}
	return true
}

func (a *API) v2Overview(w http.ResponseWriter, r *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	if r.URL.Query().Get("refresh") == "1" {
		a.p.Refresh(r.Context())
	}
	v := a.p.Overview()
	set := a.p.cfg.V2Set
	v.NetworkStatus, v.ActiveOperators, v.Conflicts = v.V2NetworkStatus, v.V2ActiveOperators, v.V2Conflicts
	v.OperatorSetID, v.Threshold, v.ConfiguredOperators = set.ID, int(set.Threshold), len(set.Operators)
	v.QuorumModel = fmt.Sprintf("%d-of-%d", v.Threshold, v.ConfiguredOperators)
	v.Feeds = []string{}
	for _, f := range a.p.V2Feeds() {
		v.Feeds = append(v.Feeds, f.ID)
	}
	v.FeedsCount = len(v.Feeds)
	v.LatestAttestationRound, v.LatestAttestationFeed = nil, nil
	rows, err := a.p.cfg.Store.V2Recent(set.ID, 0, 1)
	if err != nil {
		fail(w, 500, "could not load recent certificate")
		return
	}
	if len(rows) > 0 {
		v.LatestAttestationRound, v.LatestAttestationFeed = &rows[0].RoundID, &rows[0].Feed
	}
	writeJSON(w, 200, v)
}

// Only certificates already verified by ingestion count as signing evidence.
func (a *API) recentV2Signers() map[string]V2Att {
	p := a.p
	p.mu.RLock()
	tick := p.v2Tick
	p.mu.RUnlock()
	now := p.now()
	rows, err := p.cfg.Store.V2Recent(p.cfg.V2Set.ID, now.Add(-4*tick).Unix(), 60)
	if err != nil {
		return nil
	}
	latest := map[string]V2Att{}
	ops := p.cfg.Set.Operators()
	for _, row := range rows {
		if row.ValidUntil <= now.Unix() {
			continue
		}
		cert, err := attestv2.DecodeCertificate(*p.cfg.V2Set, row.Certificate)
		if err != nil {
			continue
		}
		for i, op := range ops {
			if cert.SignerBitmap[i/8]&(1<<uint(i%8)) == 0 {
				continue
			}
			id := opSlug(op.ID)
			if _, ok := latest[id]; !ok {
				latest[id] = row
			}
		}
	}
	return latest
}

func (a *API) v2OperatorView(v OperatorView, signed map[string]V2Att) OperatorView {
	v.OperatorSetID = &a.p.cfg.V2Set.ID
	v.Connectivity, v.Verification = v.V2Connectivity, v.V2Verification
	v.OverallStatus, v.APIHealth = Unknown, Unknown
	switch {
	case v.Connectivity == Unreachable:
		v.OverallStatus = Offline
	case v.Verification == Invalid || v.V2Error != "":
		v.OverallStatus = Degraded
	case v.Connectivity == Reachable:
		v.OverallStatus, v.APIHealth = Online, Healthy
	}
	v.SigningHealth, v.QuorumParticipation, v.DataFreshness = Unknown, Unknown, v.V2DataFreshness
	if v.OverallStatus == Online && (v.DataFreshness == Stale || v.DataFreshness == Expired) {
		v.OverallStatus = Degraded
	}
	v.LatestRound, v.Telemetry, v.LastHeartbeat = nil, nil, nil
	if row, ok := signed[v.ID]; ok {
		v.SigningHealth, v.QuorumParticipation = Healthy, Participating
		v.LatestRound = &row.RoundID
	}
	v.Note = v.V2Error
	v.ConfiguredFeeds = []string{}
	return v
}

func (a *API) v2Operators(w http.ResponseWriter, _ *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	ops := a.p.Operators()
	signed := a.recentV2Signers()
	for i := range ops {
		ops[i] = a.v2OperatorView(ops[i], signed)
	}
	writeJSON(w, 200, ops)
}
func (a *API) v2Operator(w http.ResponseWriter, r *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	op, err := a.p.Operator(r.PathValue("id"))
	if err != nil {
		fail(w, 404, "unknown operator")
		return
	}
	writeJSON(w, 200, a.v2OperatorView(*op, a.recentV2Signers()))
}

func (a *API) v2Feeds(w http.ResponseWriter, _ *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": a.p.V2Feeds(), "operatorSetId": a.p.cfg.V2Set.ID, "threshold": a.p.cfg.V2Set.Threshold})
}

func (a *API) v2OperatorSet(w http.ResponseWriter, _ *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	type operator struct {
		Index      int    `json:"index"`
		OperatorID uint8  `json:"operator_id"`
		PublicKeyX string `json:"public_key_x"`
		PublicKeyY string `json:"public_key_y"`
	}
	legacyOps := a.p.cfg.Set.Operators()
	operators := make([]operator, len(a.p.cfg.V2Set.Operators))
	for i, op := range a.p.cfg.V2Set.Operators {
		operators[i] = operator{Index: i, OperatorID: legacyOps[i].ID, PublicKeyX: fmt.Sprintf("0x%064x", op.PublicKey.X), PublicKeyY: fmt.Sprintf("0x%064x", op.PublicKey.Y)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": a.p.cfg.V2Set.ID, "network_id": fmt.Sprintf("0x%064x", new(big.Int).SetBytes(a.p.cfg.V2Set.NetworkID[:])), "threshold": a.p.cfg.V2Set.Threshold, "allowed_suites": a.p.cfg.V2Set.AllowedSuites, "operators": operators})
}

func (a *API) v2OperatorFeeds(w http.ResponseWriter, _ *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"feeds": a.p.V2Feeds()})
}

func (a *API) v2Feed(w http.ResponseWriter, r *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	feed, err := a.p.V2Feed(r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusNotFound, "unknown V2 feed")
		return
	}
	writeJSON(w, http.StatusOK, feed)
}

func (a *API) v2Attestations(w http.ResponseWriter, r *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	limit := defaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			fail(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = min(n, maxLimit)
	}
	rows, err := a.p.V2Attestations(limit)
	if err != nil {
		fail(w, http.StatusInternalServerError, "failed to load V2 attestations")
		return
	}
	items := make([]V2AttestationView, 0, len(rows))
	for i := range rows {
		items = append(items, rows[i].View(a.p.cfg.V2Set.ID, int(a.p.cfg.V2Set.Threshold)))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *API) v2Attestation(w http.ResponseWriter, r *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	rest := strings.Trim(r.PathValue("id"), "/")
	i := strings.LastIndex(rest, "/")
	if i <= 0 {
		fail(w, http.StatusBadRequest, "expected /v2/attestations/{feed}/latest or /{round}")
		return
	}
	view, err := a.p.V2Attestation(rest[:i], rest[i+1:])
	if err != nil {
		if errors.Is(err, ErrConflict) {
			fail(w, http.StatusConflict, "feed quarantined: conflicting certificates")
		} else if errors.Is(err, ErrInvalidRound) {
			fail(w, http.StatusBadRequest, "invalid round")
		} else if errors.Is(err, ErrNotFound) {
			fail(w, http.StatusNotFound, "V2 attestation not found")
		} else {
			fail(w, http.StatusInternalServerError, "failed to load V2 attestation")
		}
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (a *API) v2OperatorAttestation(w http.ResponseWriter, r *http.Request) {
	live(w)
	if !a.v2Enabled(w) {
		return
	}
	rest := strings.Trim(r.PathValue("id"), "/")
	i := strings.LastIndex(rest, "/")
	if i <= 0 {
		fail(w, http.StatusBadRequest, "expected /v2/attestations/{feed}/latest or /{round}")
		return
	}
	row, err := a.p.V2RawAttestation(rest[:i], rest[i+1:])
	if err != nil {
		if errors.Is(err, ErrConflict) {
			fail(w, http.StatusConflict, "feed quarantined: conflicting certificates")
		} else if errors.Is(err, ErrInvalidRound) {
			fail(w, http.StatusBadRequest, "invalid round")
		} else if errors.Is(err, ErrNotFound) {
			fail(w, http.StatusNotFound, "V2 attestation not found")
		} else {
			fail(w, http.StatusInternalServerError, "failed to load V2 attestation")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"feed_id": row.Feed, "round": row.RoundID, "issued_at": uint64(row.IssuedAt), "valid_until": uint64(row.ValidUntil),
		"value": json.RawMessage(row.ValueJSON), "value_cbor": base64.StdEncoding.EncodeToString(row.ValueCBOR),
		"schema_cbor": base64.StdEncoding.EncodeToString(row.SchemaCBOR), "manifest_cbor": base64.StdEncoding.EncodeToString(row.ManifestCBOR),
		"header": base64.StdEncoding.EncodeToString(row.Header), "certificate": base64.StdEncoding.EncodeToString(row.Certificate),
		"signers": row.Signers, "source_verified": row.SourceVerified,
	})
}
