package node

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
	"github.com/QwaQ-dev/vdi_aztec/pkg/vdiclient"
)

// FullHandler serves the operator-to-operator API under /p2p/ and the public read API
// everywhere else. To expose them on different ports, use Handler and PublicHandler.
func (n *Node) FullHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/p2p/", n.Handler())
	mux.Handle("/", n.PublicHandler())
	return mux
}

// PublicHandler is the consumer-facing, read-only API. The route layout matches the
// single-signer API, so existing clients keep their URLs:
//
//	GET /health
//	GET /v1/feeds
//	GET /v1/feeds/{feed}
//	GET /v1/attestations/{feed}/latest
//	GET /v1/attestations/{feed}/{round}
//	GET /v1/operator-set
//	GET /v1/status
//
// It serves whatever this operator has stored; a consumer must verify the signatures
// (pkg/vdiclient does) and never trust the server.
func (n *Node) PublicHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", n.pubHealth)
	mux.HandleFunc("GET /v1/feeds", n.pubFeeds)
	mux.HandleFunc("GET /v1/feeds/{id...}", n.pubFeed)
	mux.HandleFunc("GET /v1/attestations/{id...}", n.pubAttestation)
	mux.HandleFunc("GET /v1/operator-set", n.pubSet)
	mux.HandleFunc("GET /v1/status", n.pubStatus)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func pubError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func (n *Node) resolveFeed(raw string) (*feedState, bool) {
	decoded, err := url.PathUnescape(raw)
	if err != nil {
		decoded = raw
	}
	if fs, ok := n.feedByName(decoded); ok {
		return fs, true
	}
	return n.feedByName(strings.ReplaceAll(decoded, "-", "/"))
}

func (n *Node) latest(fs *feedState) (*vdiclient.Attestation, error) {
	c, err := n.st.LatestCertificate(n.set.ID, fs.id)
	if err != nil {
		return nil, err
	}
	return vdiclient.FromCertificate(fs.pol.Feed, "", n.set.Threshold, c)
}

func (n *Node) pubHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "time": n.now().UTC().Unix(), "operator": n.id, "operator_set_id": n.set.ID,
	})
}

func (n *Node) pubFeeds(w http.ResponseWriter, _ *http.Request) {
	type info struct {
		ID       string `json:"id"`
		Decimals int    `json:"decimals"`
	}
	out := make([]info, 0, len(n.order))
	for _, fs := range n.order {
		out = append(out, info{ID: fs.pol.Feed, Decimals: int(fs.pol.Decimals)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"feeds": out})
}

func (n *Node) loadErr(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		pubError(w, http.StatusNotFound, "no attestation yet")
		return
	}
	pubError(w, http.StatusInternalServerError, "failed to load attestation")
}

func (n *Node) pubFeed(w http.ResponseWriter, r *http.Request) {
	fs, ok := n.resolveFeed(strings.Trim(r.PathValue("id"), "/"))
	if !ok {
		pubError(w, http.StatusNotFound, "unknown feed")
		return
	}
	a, err := n.latest(fs)
	if err != nil {
		n.loadErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"feed": a.Feed, "value": a.Value, "decimals": a.Decimals, "round_id": a.RoundID,
		"observed_at": a.ObservedAt, "issued_at": a.IssuedAt, "valid_until": a.ValidUntil,
		"operator_set_id": a.OperatorSetID, "signers": len(a.Signatures), "threshold": a.Threshold,
	})
}

func (n *Node) pubAttestation(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(r.PathValue("id"), "/")
	i := strings.LastIndex(rest, "/")
	if i <= 0 {
		pubError(w, http.StatusBadRequest, "expected /v1/attestations/{id}/latest or /{round}")
		return
	}
	fs, ok := n.resolveFeed(rest[:i])
	if !ok {
		pubError(w, http.StatusNotFound, "unknown feed")
		return
	}
	target := rest[i+1:]

	var (
		c   *quorum.Certificate
		err error
	)
	if target == "latest" {
		c, err = n.st.LatestCertificate(n.set.ID, fs.id)
	} else {
		round, perr := strconv.ParseUint(target, 10, 64)
		if perr != nil {
			pubError(w, http.StatusBadRequest, "invalid round")
			return
		}
		c, err = n.st.Certificate(n.set.ID, fs.id, round)
	}
	if err != nil {
		n.loadErr(w, err)
		return
	}
	a, err := vdiclient.FromCertificate(fs.pol.Feed, "", n.set.Threshold, c)
	if err != nil {
		pubError(w, http.StatusInternalServerError, "failed to render attestation")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (n *Node) pubSet(w http.ResponseWriter, _ *http.Request) {
	data, err := quorum.MarshalSet(n.set)
	if err != nil {
		pubError(w, http.StatusInternalServerError, "failed to render operator set")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(data)
}

func (n *Node) pubStatus(w http.ResponseWriter, _ *http.Request) {
	now := n.now()
	type feedStatus struct {
		Feed        string `json:"feed"`
		LeaderNow   uint8  `json:"leader_now"`
		LeaderNext  uint8  `json:"leader_next"`
		LatestRound uint64 `json:"latest_round,omitempty"`
		IssuedAt    uint64 `json:"latest_issued_at,omitempty"`
		AgeSeconds  int64  `json:"age_seconds"`
		Signers     int    `json:"signers,omitempty"`
		Expired     bool   `json:"expired"`
	}
	feeds := make([]feedStatus, 0, len(n.order))
	for _, fs := range n.order {
		cur := fs.pol.RoundAt(uint64(now.Unix()))
		st := feedStatus{Feed: fs.pol.Feed, LeaderNow: fs.pol.Leader(n.set, cur), LeaderNext: fs.pol.Leader(n.set, cur+1), AgeSeconds: -1}
		if c, err := n.st.LatestCertificate(n.set.ID, fs.id); err == nil {
			st.LatestRound, st.IssuedAt, st.Signers = c.Attestation.RoundID, c.Attestation.IssuedAt, len(c.Signatures)
			st.AgeSeconds = now.Unix() - int64(c.Attestation.IssuedAt)
			st.Expired = uint64(now.Unix()) > c.Attestation.ValidUntil
		}
		feeds = append(feeds, st)
	}
	ev, _ := n.st.CountEvidence()
	body, _ := json.Marshal(map[string]any{
		"operator": n.id, "operator_set_id": n.set.ID, "threshold": n.set.Threshold, "operators": n.set.Size(),
		"time": now.UTC().Unix(), "tick_seconds": int64(n.tick / time.Second), "equivocations": ev, "feeds": feeds,
	})
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(append(body, '\n'))
}
