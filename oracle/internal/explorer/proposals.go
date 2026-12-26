package explorer

// Public feed proposals (docs/feed-proposals.md). The database is the source of truth:
// a proposal is stored first, the maintainer notification is delivered later by
// RunNotifier and retried until it succeeds.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const proposalSchema = `
	CREATE TABLE IF NOT EXISTS feed_proposals (
		id TEXT PRIMARY KEY,
		category TEXT NOT NULL,
		requested_data TEXT NOT NULL,
		description TEXT NOT NULL,
		use_case TEXT NOT NULL,
		suggested_sources TEXT NOT NULL,   -- JSON array, never fetched
		desired_update_interval TEXT NOT NULL,
		suggested_type TEXT NOT NULL,
		unit TEXT NOT NULL,
		contact TEXT NOT NULL,
		project_url TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'submitted',
		internal_notes TEXT NOT NULL DEFAULT '',
		reviewed_by TEXT NOT NULL DEFAULT '',
		reviewed_at INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL,
		notified_at INTEGER NOT NULL DEFAULT 0,  -- 0 = not delivered yet
		notify_attempts INTEGER NOT NULL DEFAULT 0,
		notify_next_at INTEGER NOT NULL DEFAULT 0,
		notify_error TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_proposals_outbox ON feed_proposals (notified_at, notify_next_at);
`

// Proposal is exactly what the public may send. Status and review fields are absent on
// purpose: unknown JSON fields are rejected.
type Proposal struct {
	Category              string   `json:"category"`
	RequestedData         string   `json:"requested_data"`
	Description           string   `json:"description"`
	UseCase               string   `json:"use_case"`
	SuggestedSources      []string `json:"suggested_sources"`
	DesiredUpdateInterval string   `json:"desired_update_interval"`
	SuggestedType         string   `json:"suggested_type"`
	Unit                  string   `json:"unit"`
	Contact               string   `json:"contact"`
	ProjectURL            string   `json:"project_url"`
	Honeypot              string   `json:"honeypot"`
}

var (
	proposalCategories = []string{"crypto_digital_assets", "traditional_financial_markets", "randomness_entropy", "real_world_data"}
	proposalTypes      = []string{"decimal", "bool", "enum", "string", "bytes", "other"}
)

// validate trims the fields in place and checks them. Limits match the form.
func (p *Proposal) validate() error {
	fields := []struct {
		name     string
		v        *string
		max      int
		required bool
	}{
		{"requested_data", &p.RequestedData, 120, true},
		{"description", &p.Description, 3000, true},
		{"use_case", &p.UseCase, 2000, true},
		{"desired_update_interval", &p.DesiredUpdateInterval, 40, false},
		{"unit", &p.Unit, 80, false},
		{"contact", &p.Contact, 160, false},
		{"project_url", &p.ProjectURL, 500, false},
	}
	for _, f := range fields {
		*f.v = strings.TrimSpace(*f.v)
		if f.required && *f.v == "" {
			return errors.New(f.name + " is required")
		}
		if utf8.RuneCountInString(*f.v) > f.max {
			return errors.New(f.name + " is too long")
		}
	}
	if !slices.Contains(proposalCategories, p.Category) {
		return errors.New("unknown category")
	}
	if p.SuggestedType == "" {
		p.SuggestedType = "other"
	}
	if !slices.Contains(proposalTypes, p.SuggestedType) {
		return errors.New("unknown suggested_type")
	}
	sources, total := []string{}, 0
	for _, s := range p.SuggestedSources {
		if s = strings.TrimSpace(s); s != "" {
			sources = append(sources, s)
			total += utf8.RuneCountInString(s)
		}
	}
	if len(sources) > 20 || total > 1500 {
		return errors.New("suggested_sources is too long")
	}
	p.SuggestedSources = sources
	if p.ProjectURL != "" {
		u, err := url.Parse(p.ProjectURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("project_url must be an http(s) URL")
		}
	}
	return nil
}

// StoredProposal is one saved request.
type StoredProposal struct {
	Proposal
	ID        string
	CreatedAt int64
	Attempts  int
}

// AddProposal persists a validated proposal and queues its notification.
func (s *Store) AddProposal(p Proposal, now time.Time) (StoredProposal, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return StoredProposal{}, err
	}
	out := StoredProposal{Proposal: p, ID: "fp_" + hex.EncodeToString(b[:]), CreatedAt: now.Unix()}
	sources, err := json.Marshal(p.SuggestedSources)
	if err != nil {
		return StoredProposal{}, err
	}
	_, err = s.db.Exec(`INSERT INTO feed_proposals (id, category, requested_data, description, use_case,
		suggested_sources, desired_update_interval, suggested_type, unit, contact, project_url, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		out.ID, p.Category, p.RequestedData, p.Description, p.UseCase, string(sources),
		p.DesiredUpdateInterval, p.SuggestedType, p.Unit, p.Contact, p.ProjectURL, out.CreatedAt, out.CreatedAt)
	return out, err
}

// PendingProposals returns undelivered proposals whose retry time has come, oldest first.
func (s *Store) PendingProposals(now time.Time, limit int) ([]StoredProposal, error) {
	rows, err := s.db.Query(`SELECT id, category, requested_data, description, use_case, suggested_sources,
		desired_update_interval, suggested_type, unit, contact, project_url, created_at, notify_attempts
		FROM feed_proposals WHERE notified_at = 0 AND notify_next_at <= ?
		ORDER BY created_at LIMIT ?`, now.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoredProposal
	for rows.Next() {
		var p StoredProposal
		var sources string
		if err := rows.Scan(&p.ID, &p.Category, &p.RequestedData, &p.Description, &p.UseCase, &sources,
			&p.DesiredUpdateInterval, &p.SuggestedType, &p.Unit, &p.Contact, &p.ProjectURL,
			&p.CreatedAt, &p.Attempts); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(sources), &p.SuggestedSources); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) MarkNotified(id string, now time.Time) error {
	_, err := s.db.Exec(`UPDATE feed_proposals SET notified_at = ?, notify_attempts = notify_attempts + 1,
		notify_error = '' WHERE id = ?`, now.Unix(), id)
	return err
}

func (s *Store) MarkNotifyFailed(id string, next time.Time, reason string) error {
	_, err := s.db.Exec(`UPDATE feed_proposals SET notify_attempts = notify_attempts + 1,
		notify_next_at = ?, notify_error = ? WHERE id = ?`, next.Unix(), reason, id)
	return err
}

// Limits on saved proposals. The daily one and the duplicate check live in the database, so
// they survive restarts and hold whatever address a client appears to have.
const maxProposalsPerDay = 20

// proposalBlocked reports whether the same data was requested in the last day, and how
// many proposals were saved in that time.
func (s *Store) proposalBlocked(p Proposal, now time.Time) (duplicate bool, saved int, err error) {
	err = s.db.QueryRow(`SELECT COALESCE(SUM(category = ? AND lower(requested_data) = lower(?)), 0) > 0, COUNT(*)
		FROM feed_proposals WHERE created_at > ?`,
		p.Category, p.RequestedData, now.Add(-24*time.Hour).Unix()).Scan(&duplicate, &saved)
	return duplicate, saved, err
}

// rateLimiter is a fixed-window counter per client, in memory.
type rateLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	start  time.Time
	hits   map[string]int
}

func (l *rateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hits == nil || now.Sub(l.start) >= l.window {
		l.start, l.hits = now, map[string]int{}
	}
	if l.hits[key] >= l.max {
		return false
	}
	l.hits[key]++
	return true
}

// clientIP uses the proxy's headers only when the operator says there is a proxy:
// otherwise any client could forge them and dodge the limit.
func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if v := r.Header.Get("X-Forwarded-For"); v != "" {
			parts := strings.Split(v, ",") // the last entry is the one our proxy appended
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (a *API) createProposal(w http.ResponseWriter, r *http.Request) {
	live(w)
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" {
		fail(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}
	now := time.Now()
	ip := clientIP(r, a.trustProxy)
	if !a.attemptLimit.allow(ip, now) {
		w.Header().Set("Retry-After", "3600")
		fail(w, http.StatusTooManyRequests, "too many proposals, try again later")
		return
	}
	var p Proposal
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		fail(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if p.Honeypot != "" {
		fail(w, http.StatusBadRequest, "could not submit proposal")
		return
	}
	if err := p.validate(); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	a.proposalMu.Lock() // check and insert as one step
	defer a.proposalMu.Unlock()
	duplicate, today, err := a.p.cfg.Store.proposalBlocked(p, now)
	if err != nil {
		a.p.cfg.Log.Error("check feed proposals", "err", err)
		fail(w, http.StatusInternalServerError, "could not save proposal")
		return
	}
	if duplicate {
		fail(w, http.StatusConflict, "this data has already been requested")
		return
	}
	if today >= maxProposalsPerDay {
		fail(w, http.StatusTooManyRequests, "daily proposal limit reached, try again tomorrow")
		return
	}
	if !a.cooldown.allow(ip, now) {
		w.Header().Set("Retry-After", "600")
		fail(w, http.StatusTooManyRequests, "please wait 10 minutes before sending another proposal")
		return
	}
	saved, err := a.p.cfg.Store.AddProposal(p, now)
	if err != nil {
		a.p.cfg.Log.Error("save feed proposal", "err", err)
		fail(w, http.StatusInternalServerError, "could not save proposal")
		return
	}
	// Shows which address the limits see behind the hosting proxy.
	a.p.cfg.Log.Info("feed proposal saved", "id", saved.ID, "client", ip,
		"remote", r.RemoteAddr, "xff", r.Header.Get("X-Forwarded-For"))
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": saved.ID, "status": "submitted",
		"created_at": time.Unix(saved.CreatedAt, 0).UTC().Format(time.RFC3339),
	})
}
