package explorer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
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
	mux.HandleFunc("GET /api/v1/overview", a.overview)
	mux.HandleFunc("GET /api/v1/operators", a.operators)
	mux.HandleFunc("GET /api/v1/operators/{id}", a.operator)
	mux.HandleFunc("GET /api/v1/feeds", a.feeds)
	mux.HandleFunc("GET /api/v1/feeds/{id}", a.feed)
	mux.HandleFunc("GET /api/v1/attestations", a.attestations)
	mux.HandleFunc("GET /api/v1/attestations/{id}", a.attestation)
	mux.HandleFunc("GET /api/v1/decode", a.decode)
	mux.HandleFunc("GET /api/v1/operator-set", a.operatorSet)
	mux.HandleFunc("POST /api/feed-proposals", a.createProposal)
	// Same routes and shapes as an operator's public API, served from the Explorer's verified
	// store, for the Developers page and for CI checks.
	mux.HandleFunc("GET /v1/feeds", a.operatorStyleFeeds)
	mux.HandleFunc("GET /v1/attestations/{id...}", a.operatorStyleAttestation)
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

func (a *API) overview(w http.ResponseWriter, r *http.Request) {
	live(w)
	if r.URL.Query().Get("refresh") == "1" { // the header's refresh button: poll now, then answer
		a.p.Refresh(r.Context())
	}
	writeJSON(w, http.StatusOK, a.p.Overview())
}

func (a *API) operators(w http.ResponseWriter, _ *http.Request) {
	live(w)
	writeJSON(w, http.StatusOK, a.p.Operators())
}

func (a *API) operator(w http.ResponseWriter, r *http.Request) {
	live(w)
	v, err := a.p.Operator(r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusNotFound, "unknown operator")
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (a *API) feeds(w http.ResponseWriter, _ *http.Request) {
	live(w)
	writeJSON(w, http.StatusOK, a.p.Feeds())
}

func (a *API) feed(w http.ResponseWriter, r *http.Request) {
	live(w)
	v, err := a.p.Feed(r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusNotFound, "unknown feed")
		return
	}
	writeJSON(w, http.StatusOK, v)
}

const (
	defaultLimit = 50
	maxLimit     = 200
	maxQueryLen  = 100
)

func (a *API) attestations(w http.ResponseWriter, r *http.Request) {
	live(w)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > maxQueryLen {
		fail(w, http.StatusBadRequest, "q is too long")
		return
	}
	limit := defaultLimit
	if s := r.URL.Query().Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			fail(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = min(n, maxLimit)
	}
	items, next, err := a.p.Attestations(q, limit, r.URL.Query().Get("cursor"))
	if err != nil {
		if err.Error() == "invalid cursor" {
			fail(w, http.StatusBadRequest, "invalid cursor")
			return
		}
		fail(w, http.StatusInternalServerError, "failed to load attestations")
		return
	}
	var nc any
	if next != "" {
		nc = next
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "nextCursor": nc})
}

// etagged answers 304 when the client already has this exact attestation.
func etagged(w http.ResponseWriter, r *http.Request, digest string, v any, cache string) {
	sum := sha256.Sum256([]byte(digest))
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", cache)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (a *API) attestation(w http.ResponseWriter, r *http.Request) {
	v, err := a.p.Attestation(r.PathValue("id"))
	a.answerAttestation(w, r, v, err, "public, max-age=60")
}

func (a *API) answerAttestation(w http.ResponseWriter, r *http.Request, v *AttestationView, err error, cache string) {
	var amb *ErrAmbiguous
	switch {
	case errors.As(err, &amb):
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusConflict, map[string]any{
			"error": "round id exists for several feeds; use feed:round", "candidates": amb.Candidates,
		})
	case errors.Is(err, ErrNotFound):
		fail(w, http.StatusNotFound, "attestation not found")
	case err != nil:
		fail(w, http.StatusInternalServerError, "failed to load attestation")
	default:
		etagged(w, r, v.Digest, v, cache)
	}
}

// GET /v1/attestations/{feed...}/latest  and  /{round}, like an operator's own API.
func (a *API) operatorStyleAttestation(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(r.PathValue("id"), "/")
	i := strings.LastIndex(rest, "/")
	if i <= 0 {
		fail(w, http.StatusBadRequest, "expected /v1/attestations/{feed}/latest or /{round}")
		return
	}
	name, ok := a.p.resolveFeed(rest[:i])
	if !ok {
		fail(w, http.StatusNotFound, "unknown feed")
		return
	}
	target := rest[i+1:]
	var row *Att
	var err error
	if target == "latest" {
		row, err = a.p.cfg.Store.Latest(a.p.cfg.Set.ID, name)
	} else {
		round, perr := strconv.ParseUint(target, 10, 64)
		if perr != nil {
			fail(w, http.StatusBadRequest, "invalid round")
			return
		}
		row, err = a.p.cfg.Store.ByRound(a.p.cfg.Set.ID, name, round)
	}
	if err != nil {
		a.answerAttestation(w, r, nil, err, "")
		return
	}
	cache := "public, max-age=2" // a latest answer changes every slot; a round never does
	if target != "latest" {
		cache = "public, max-age=60"
	}
	etagged(w, r, row.Digest, a.p.operatorFormat(row), cache)
}

// GET /v1/feeds in the operators' shape: {"feeds":[{"id":"BTC/USD","decimals":8}]}.
func (a *API) operatorStyleFeeds(w http.ResponseWriter, _ *http.Request) {
	live(w)
	type info struct {
		ID       string `json:"id"`
		Decimals int    `json:"decimals"`
	}
	out := []info{}
	for _, name := range a.p.feedNames() {
		dec := 8
		if row, err := a.p.cfg.Store.Latest(a.p.cfg.Set.ID, name); err == nil {
			dec = int(row.Decimals)
		}
		out = append(out, info{ID: name, Decimals: dec})
	}
	writeJSON(w, http.StatusOK, map[string]any{"feeds": out})
}

func (a *API) decode(w http.ResponseWriter, r *http.Request) {
	live(w)
	h := r.URL.Query().Get("hex")
	if len(h) > 2*payloadLen+16 {
		fail(w, http.StatusBadRequest, "hex is too long")
		return
	}
	writeJSON(w, http.StatusOK, DecodePayload(h))
}

func (a *API) operatorSet(w http.ResponseWriter, _ *http.Request) {
	live(w)
	data, err := quorum.MarshalSet(a.p.cfg.Set)
	if err != nil {
		fail(w, http.StatusInternalServerError, "failed to render operator set")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(data)
}
