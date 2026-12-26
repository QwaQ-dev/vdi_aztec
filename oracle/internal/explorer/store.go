package explorer

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound = errors.New("explorer: not found")
	ErrConflict = errors.New("explorer: a different valid certificate already exists for this round")
)

const schema = `
	CREATE TABLE IF NOT EXISTS attestations (
		set_id INTEGER NOT NULL,
		feed TEXT NOT NULL,
		round_id INTEGER NOT NULL,
		value TEXT NOT NULL,            -- raw u128, decimal
		decimals INTEGER NOT NULL,
		observed_at INTEGER NOT NULL,
		issued_at INTEGER NOT NULL,
		valid_until INTEGER NOT NULL,
		source_count INTEGER NOT NULL,
		spread_bps INTEGER NOT NULL,
		payload_hex TEXT NOT NULL,
		digest TEXT NOT NULL,
		signatures TEXT NOT NULL,       -- JSON [{signer_id,s,e}]
		threshold INTEGER NOT NULL,
		first_seen_at INTEGER NOT NULL,
		source_operator INTEGER NOT NULL,
		PRIMARY KEY (set_id, feed, round_id)
	);
	CREATE INDEX IF NOT EXISTS idx_att_list ON attestations (issued_at DESC, feed, round_id DESC);

	-- Two DIFFERENT, individually valid certificates for one (set, feed, round): the case
	-- 3-of-5 cannot rule out. Never overwritten, only counted.
	CREATE TABLE IF NOT EXISTS conflicts (
		set_id INTEGER NOT NULL,
		feed TEXT NOT NULL,
		round_id INTEGER NOT NULL,
		digest_stored TEXT NOT NULL,
		digest_other TEXT NOT NULL,
		seen_at INTEGER NOT NULL,
		source_operator INTEGER NOT NULL,
		PRIMARY KEY (set_id, feed, round_id, digest_other)
	);

	CREATE TABLE IF NOT EXISTS heartbeats (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		operator_id INTEGER NOT NULL,
		at INTEGER NOT NULL,
		ok INTEGER NOT NULL,
		latency_ms INTEGER NOT NULL,
		error TEXT NOT NULL,
		latest_round INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_hb ON heartbeats (operator_id, id DESC);
`

type Store struct{ db *sql.DB }

func OpenStore(path string) (*Store, error) {
	db, err := sql.Open(driverName, path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, q := range []string{"PRAGMA journal_mode = WAL", "PRAGMA busy_timeout = 5000", schema, proposalSchema} {
		if _, err := db.Exec(q); err != nil {
			db.Close()
			return nil, fmt.Errorf("explorer: init database: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

type SigRow struct {
	SignerID uint8  `json:"signer_id"`
	S        string `json:"s"`
	E        string `json:"e"`
}

// Att is one stored, already verified certificate.
type Att struct {
	SetID          uint32
	Feed           string
	RoundID        uint64
	Value          string
	Decimals       uint8
	ObservedAt     int64
	IssuedAt       int64
	ValidUntil     int64
	SourceCount    uint8
	SpreadBps      uint32
	PayloadHex     string
	Digest         string
	Signatures     []SigRow
	Threshold      int
	FirstSeenAt    int64
	SourceOperator uint8
}

func (a *Att) SignedBy(op uint8) bool {
	for _, s := range a.Signatures {
		if s.SignerID == op {
			return true
		}
	}
	return false
}

// Save stores a certificate once. Saving the same certificate again is a no-op. A different
// certificate for the same round is recorded as a conflict and refused: the first one wins.
func (s *Store) Save(a *Att) (inserted bool, err error) {
	sigs, err := json.Marshal(a.Signatures)
	if err != nil {
		return false, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO attestations (`+attCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
		int64(a.SetID), a.Feed, int64(a.RoundID), a.Value, int(a.Decimals), a.ObservedAt, a.IssuedAt, a.ValidUntil,
		int(a.SourceCount), int64(a.SpreadBps), a.PayloadHex, a.Digest, string(sigs), a.Threshold,
		time.Now().Unix(), int(a.SourceOperator))
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return true, tx.Commit()
	}
	var stored string
	if err := tx.QueryRow(`SELECT digest FROM attestations WHERE set_id=? AND feed=? AND round_id=?`,
		int64(a.SetID), a.Feed, int64(a.RoundID)).Scan(&stored); err != nil {
		return false, err
	}
	if stored == a.Digest {
		return false, tx.Commit()
	}
	if _, err := tx.Exec(`INSERT INTO conflicts (set_id, feed, round_id, digest_stored, digest_other, seen_at, source_operator)
		VALUES (?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
		int64(a.SetID), a.Feed, int64(a.RoundID), stored, a.Digest, time.Now().Unix(), int(a.SourceOperator)); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return false, ErrConflict
}

const attCols = `set_id, feed, round_id, value, decimals, observed_at, issued_at, valid_until, source_count, spread_bps, payload_hex, digest, signatures, threshold, first_seen_at, source_operator`

type scanner interface{ Scan(...any) error }

func scanAtt(sc scanner) (*Att, error) {
	var (
		a                         Att
		set, round, dec, src, spr int64
		thr, op                   int64
		sigs                      string
	)
	if err := sc.Scan(&set, &a.Feed, &round, &a.Value, &dec, &a.ObservedAt, &a.IssuedAt, &a.ValidUntil,
		&src, &spr, &a.PayloadHex, &a.Digest, &sigs, &thr, &a.FirstSeenAt, &op); err != nil {
		return nil, err
	}
	a.SetID, a.RoundID, a.Decimals = uint32(set), uint64(round), uint8(dec)
	a.SourceCount, a.SpreadBps, a.Threshold, a.SourceOperator = uint8(src), uint32(spr), int(thr), uint8(op)
	if err := json.Unmarshal([]byte(sigs), &a.Signatures); err != nil {
		return nil, fmt.Errorf("explorer: corrupt signatures column: %w", err)
	}
	return &a, nil
}

func (s *Store) Latest(setID uint32, feed string) (*Att, error) {
	a, err := scanAtt(s.db.QueryRow(`SELECT `+attCols+` FROM attestations WHERE set_id=? AND feed=? ORDER BY round_id DESC LIMIT 1`, int64(setID), feed))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return a, err
}

func (s *Store) ByRound(setID uint32, feed string, round uint64) (*Att, error) {
	a, err := scanAtt(s.db.QueryRow(`SELECT `+attCols+` FROM attestations WHERE set_id=? AND feed=? AND round_id=?`, int64(setID), feed, int64(round)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return a, err
}

// ByRoundAnyFeed returns every feed's certificate for a round number (round ids are shared
// between feeds, so a bare number can be ambiguous).
func (s *Store) ByRoundAnyFeed(setID uint32, round uint64) ([]Att, error) {
	return s.query(`SELECT `+attCols+` FROM attestations WHERE set_id=? AND round_id=? ORDER BY feed`, int64(setID), int64(round))
}

func (s *Store) query(q string, args ...any) ([]Att, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Att
	for rows.Next() {
		a, err := scanAtt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

// Recent returns the newest certificates across all feeds with issued_at >= since.
func (s *Store) Recent(setID uint32, since int64, limit int) ([]Att, error) {
	return s.query(`SELECT `+attCols+` FROM attestations WHERE set_id=? AND issued_at >= ? ORDER BY issued_at DESC, feed, round_id DESC LIMIT ?`,
		int64(setID), since, limit)
}

func (s *Store) Feeds(setID uint32) ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT feed FROM attestations WHERE set_id=? ORDER BY feed`, int64(setID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) CountFeed(setID uint32, feed string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM attestations WHERE set_id=? AND feed=?`, int64(setID), feed).Scan(&n)
	return n, err
}

func (s *Store) Conflicts(setID uint32) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM conflicts WHERE set_id=?`, int64(setID)).Scan(&n)
	return n, err
}

// ---- list with search and keyset pagination ----

type Cursor struct {
	IssuedAt int64  `json:"i"`
	Feed     string `json:"f"`
	Round    uint64 `json:"r"`
}

func (c Cursor) Encode() string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

func DecodeCursor(s string) (*Cursor, error) {
	if s == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, errors.New("invalid cursor")
	}
	var c Cursor
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, errors.New("invalid cursor")
	}
	return &c, nil
}

func likeEscape(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// List is newest first (issued_at DESC, feed ASC, round DESC) and stable under inserts:
// the cursor is a position, not an offset. q matches round id, feed name and digest.
func (s *Store) List(setID uint32, q string, limit int, cur *Cursor) ([]Att, *Cursor, error) {
	where := []string{"set_id = ?"}
	args := []any{int64(setID)}
	if q = strings.ToLower(strings.TrimSpace(q)); q != "" {
		like := "%" + likeEscape(q) + "%"
		likeSlash := "%" + likeEscape(strings.ReplaceAll(q, "-", "/")) + "%" // "btc-usd" finds BTC/USD
		where = append(where, `(CAST(round_id AS TEXT) LIKE ? ESCAPE '\' OR LOWER(feed) LIKE ? ESCAPE '\' OR LOWER(feed) LIKE ? ESCAPE '\' OR LOWER(digest) LIKE ? ESCAPE '\')`)
		args = append(args, like, like, likeSlash, like)
	}
	if cur != nil {
		where = append(where, `(issued_at < ? OR (issued_at = ? AND feed > ?) OR (issued_at = ? AND feed = ? AND round_id < ?))`)
		args = append(args, cur.IssuedAt, cur.IssuedAt, cur.Feed, cur.IssuedAt, cur.Feed, int64(cur.Round))
	}
	args = append(args, limit+1)
	rows, err := s.query(`SELECT `+attCols+` FROM attestations WHERE `+strings.Join(where, " AND ")+
		` ORDER BY issued_at DESC, feed ASC, round_id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, nil, err
	}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		return rows, &Cursor{IssuedAt: last.IssuedAt, Feed: last.Feed, Round: last.RoundID}, nil
	}
	return rows, nil, nil
}

// ---- heartbeats ----

type Heartbeat struct {
	OperatorID  uint8  `json:"-"`
	At          int64  `json:"-"`
	OK          bool   `json:"ok"`
	LatencyMs   int64  `json:"latencyMs"`
	Error       string `json:"error,omitempty"`
	LatestRound uint64 `json:"latestRound,omitempty"`
}

const heartbeatsKept = 1000

func (s *Store) AddHeartbeat(h Heartbeat) error {
	ok := 0
	if h.OK {
		ok = 1
	}
	if _, err := s.db.Exec(`INSERT INTO heartbeats (operator_id, at, ok, latency_ms, error, latest_round) VALUES (?,?,?,?,?,?)`,
		int(h.OperatorID), h.At, ok, h.LatencyMs, h.Error, int64(h.LatestRound)); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM heartbeats WHERE operator_id = ? AND id NOT IN
		(SELECT id FROM heartbeats WHERE operator_id = ? ORDER BY id DESC LIMIT ?)`, int(h.OperatorID), int(h.OperatorID), heartbeatsKept)
	return err
}

type HeartbeatRow struct {
	Heartbeat
	At int64
}

func (s *Store) Heartbeats(op uint8, n int) ([]HeartbeatRow, error) {
	rows, err := s.db.Query(`SELECT at, ok, latency_ms, error, latest_round FROM heartbeats WHERE operator_id=? ORDER BY id DESC LIMIT ?`, int(op), n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HeartbeatRow
	for rows.Next() {
		var r HeartbeatRow
		var ok, round int64
		if err := rows.Scan(&r.At, &ok, &r.LatencyMs, &r.Error, &round); err != nil {
			return nil, err
		}
		r.OK, r.LatestRound, r.OperatorID = ok == 1, uint64(round), op
		out = append(out, r)
	}
	return out, rows.Err()
}

// Prune drops certificates issued before the cutoff.
func (s *Store) Prune(before int64) error {
	_, err := s.db.Exec(`DELETE FROM attestations WHERE issued_at < ?`, before)
	return err
}
