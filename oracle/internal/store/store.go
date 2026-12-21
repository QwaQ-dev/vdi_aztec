// Package store keeps signed attestations and the per-feed round counter in SQLite.
//
// It is the only place that decides which round_id a feed uses next, so a restart
// (or a clock rollback) can never make the operator sign a round it already used.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
	_ "modernc.org/sqlite" // pure-Go driver, no cgo
)

var (
	ErrNotFound    = errors.New("store: not found")
	ErrRoundExists = errors.New("store: attestation for this feed and round already exists")
)

const schema = `
	CREATE TABLE IF NOT EXISTS rounds (
		feed TEXT PRIMARY KEY,
		last_round INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS attestations (
		feed TEXT NOT NULL,
		round_id INTEGER NOT NULL,
		value TEXT NOT NULL, -- u128 dosn't fit integer
		decimals INTEGER NOT NULL,
		observed_at INTEGER NOT NULL,
		issued_at INTEGER NOT NULL,
		valid_until INTEGER NOT NULL,
		operator_set_id INTEGER NOT NULL,
		payload_hex TEXT NOT NULL,
		digest_hex TEXT NOT NULL,
		s TEXT NOT NULL,
		e TEXT NOT NULL,
		PRIMARY KEY (feed, round_id)
	);
`

const columns = `feed, round_id, value, decimals, observed_at, issued_at, valid_until, operator_set_id, payload_hex, digest_hex, s, e`

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("store: open: %w", err)
	}

	db.SetMaxOpenConns(1)

	for _, q := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
		// The quorum guard relies on a claim being on disk before a signature is released.
		"PRAGMA synchronous = FULL",
		schema,
		quorumSchema,
	} {
		if _, err := db.Exec(q); err != nil {
			db.Close()
			return nil, fmt.Errorf("store: init: %w", err)
		}
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// NextRound implements signer.RoundSource.
// It returns max(issued, last+1) and stores it, in one transaction.
// A round handed out here is never handed out again, even if signing later fails.

func (s *Store) NextRound(feed string, issued uint64) (uint64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("store: next round: %w", err)
	}
	defer tx.Rollback()

	var last int64
	err = tx.QueryRow(`SELECT last_round FROM rounds WHERE feed = ?`, feed).Scan(&last)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("store: next round: %w", err)
	}

	round := issued
	if round <= uint64(last) {
		round = uint64(last) + 1
	}

	_, err = tx.Exec(
		`INSERT INTO rounds (feed, last_round) VALUES (?,?)
		 ON CONFLICT(feed) DO UPDATE SET last_round = excluded.last_round
		`, feed, int64(round),
	)
	if err != nil {
		return 0, fmt.Errorf("store: next round: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: next round: %w", err)
	}

	return round, nil
}

// Save stores a signed attestation. A second attestation for the same (feed, round)
// is rejected with ErrRoundExists.
func (s *Store) Save(a *signer.Signed) error {
	_, err := s.db.Exec(
		`INSERT INTO attestations (`+columns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.Feed, int64(a.RoundID), a.Value, int(a.Decimals),
		int64(a.ObservedAt), int64(a.IssuedAt), int64(a.ValidUntil),
		int64(a.OperatorSetID), a.PayloadHex, a.DigestHex, a.S, a.E,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrRoundExists
		}
		return fmt.Errorf("store: save: %w", err)
	}
	return nil
}

func (s *Store) Latest(feed string) (*signer.Signed, error) {
	return scan(s.db.QueryRow(
		`SELECT `+columns+` FROM attestations WHERE feed = ? ORDER BY round_id DESC LIMIT 1`, feed,
	))
}

// ByRound returns the attestation of one specific round.
func (s *Store) ByRound(feed string, round uint64) (*signer.Signed, error) {
	return scan(s.db.QueryRow(
		`SELECT `+columns+` FROM attestations WHERE feed = ? AND round_id = ?`, feed, int64(round),
	))
}

func scan(row *sql.Row) (*signer.Signed, error) {
	var (
		a                                   signer.Signed
		round, decimals                     int64
		observed, issued, validUntil, setID int64
	)

	err := row.Scan(
		&a.Feed, &round, &a.Value, &decimals, &observed, &issued, &validUntil,
		&setID, &a.PayloadHex, &a.DigestHex, &a.S, &a.E,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("store: read: %w", err)
	}

	a.RoundID = uint64(round)
	a.Decimals = uint8(decimals)
	a.ObservedAt = uint64(observed)
	a.IssuedAt = uint64(issued)
	a.ValidUntil = uint64(validUntil)
	a.OperatorSetID = uint32(setID)

	return &a, nil
}
