package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
)

type AttestationStore interface {
	Latest(feed string) (*signer.Signed, error)
	ByRound(feed string, round uint64) (*signer.Signed, error)
}

type Server struct {
	store   AttestationStore
	feeds   map[string]config.Feed
	feedIdx []config.Feed
	mux     *http.ServeMux
}

type feedInfo struct {
	ID       string `json:"id"`
	Group    string `json:"group"`
	Decimals int    `json:"decimals"`
}

func NewServer(st AttestationStore, feeds []config.Feed) *Server {
	s := &Server{
		store:   st,
		feeds:   make(map[string]config.Feed, len(feeds)),
		feedIdx: make([]config.Feed, len(feeds)),
		mux:     http.NewServeMux(),
	}
	copy(s.feedIdx, feeds)
	for _, f := range feeds {
		s.feeds[f.ID] = f
	}

	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("GET /v1/feeds", s.handleFeeds)
	s.mux.HandleFunc("GET /v1/feeds/{id...}", s.handleFeedByID)
	s.mux.HandleFunc("GET /v1/attestations/{id...}", s.handleAttestations)

	return s
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		s.mux.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Unix(),
	})
}

func (s *Server) handleFeeds(w http.ResponseWriter, _ *http.Request) {
	out := make([]feedInfo, 0, len(s.feedIdx))
	for _, f := range s.feedIdx {
		out = append(out, feedInfo{
			ID:       f.ID,
			Group:    string(f.Group),
			Decimals: f.Decimals,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"feeds": out,
	})
}

func (s *Server) resolveFeed(rawID string) (config.Feed, bool) {
	decoded, err := url.PathUnescape(rawID)
	if err != nil {
		decoded = rawID
	}
	if f, ok := s.feeds[decoded]; ok {
		return f, true
	}
	normalized := strings.ReplaceAll(decoded, "-", "/")
	if f, ok := s.feeds[normalized]; ok {
		return f, true
	}
	return config.Feed{}, false
}

func (s *Server) handleFeedByID(w http.ResponseWriter, r *http.Request) {
	rawID := strings.Trim(r.PathValue("id"), "/")
	f, ok := s.resolveFeed(rawID)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown feed")
		return
	}

	att, err := s.store.Latest(f.ID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "no attestation for feed")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load attestation")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"feed":        f.ID,
		"group":       string(f.Group),
		"value":       att.Value,
		"decimals":    att.Decimals,
		"round_id":    att.RoundID,
		"observed_at": att.ObservedAt,
		"issued_at":   att.IssuedAt,
		"valid_until": att.ValidUntil,
	})
}

// handleAttestations for paths like:
//   - /v1/attestations/{id}/latest
//   - /v1/attestations/{id}/{round}
func (s *Server) handleAttestations(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(r.PathValue("id"), "/")
	if rest == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	lastClash := strings.LastIndex(rest, "/")
	if lastClash <= 0 {
		writeError(w, http.StatusBadRequest, "expected /v1/attestations/{id}/latest or /{round}")
		return
	}

	rawFeed := rest[:lastClash]
	target := rest[lastClash+1:]

	f, ok := s.resolveFeed(rawFeed)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown feed")
		return
	}

	if target == "latest" {
		att, err := s.store.Latest(f.ID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusNotFound, "attestation not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "failed to load attestation")
			return
		}

		writeJSON(w, http.StatusOK, att)
		return
	}

	round, err := strconv.ParseUint(target, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid round")
		return
	}

	att, err := s.store.ByRound(f.ID, round)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "attestation not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load attestation")
		return
	}

	writeJSON(w, http.StatusOK, att)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}
