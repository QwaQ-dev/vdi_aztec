package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

// One database belongs to exactly one operator node, so signed_rounds needs no operator
// column in its key: the key is (operator set, feed, round).
const quorumSchema = `
	-- The "one payload per (set, feed, round)" rule. A row is inserted BEFORE the
	-- signature exists (claim), s/e are filled in afterwards (complete).
	CREATE TABLE IF NOT EXISTS signed_rounds (
		set_id INTEGER NOT NULL,
		feed_id TEXT NOT NULL,        -- hex of the 32-byte feed id
		round_id INTEGER NOT NULL,
		payload_hash TEXT NOT NULL,   -- hex sha256 of the 107-byte payload
		operator_id INTEGER,
		s TEXT,
		e TEXT,
		claimed_at INTEGER NOT NULL,
		PRIMARY KEY (set_id, feed_id, round_id)
	);

	-- Two different things were requested for the same (set, feed, round).
	CREATE TABLE IF NOT EXISTS equivocation_evidence (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		kind TEXT NOT NULL,           -- 'payload' | 'report'
		set_id INTEGER NOT NULL,
		feed_id TEXT NOT NULL,
		round_id INTEGER NOT NULL,
		operator_id INTEGER,          -- offender for 'report'; NULL for 'payload' (the leader is not authenticated here)
		existing_ref TEXT NOT NULL,
		requested_ref TEXT NOT NULL,
		seen_at INTEGER NOT NULL
	);

	-- Signed operator reports (own and received).
	CREATE TABLE IF NOT EXISTS observations (
		set_id INTEGER NOT NULL,
		feed_id TEXT NOT NULL,
		round_id INTEGER NOT NULL,
		operator_id INTEGER NOT NULL,
		value TEXT NOT NULL,          -- u128 as decimal text
		decimals INTEGER NOT NULL,
		observed_at INTEGER NOT NULL,
		source_count INTEGER NOT NULL,
		spread_bps INTEGER NOT NULL,
		digest_hex TEXT NOT NULL,
		s TEXT NOT NULL,
		e TEXT NOT NULL,
		own INTEGER NOT NULL,
		received_at INTEGER NOT NULL,
		PRIMARY KEY (set_id, feed_id, round_id, operator_id)
	);

	-- Finished quorum attestations and their independent signatures.
	CREATE TABLE IF NOT EXISTS certificates (
		set_id INTEGER NOT NULL,
		feed_id TEXT NOT NULL,
		round_id INTEGER NOT NULL,
		value TEXT NOT NULL,
		decimals INTEGER NOT NULL,
		observed_at INTEGER NOT NULL,
		issued_at INTEGER NOT NULL,
		valid_until INTEGER NOT NULL,
		source_count INTEGER NOT NULL,
		spread_bps INTEGER NOT NULL,
		payload_hash TEXT NOT NULL,
		PRIMARY KEY (set_id, feed_id, round_id)
	);

	CREATE TABLE IF NOT EXISTS certificate_signatures (
		set_id INTEGER NOT NULL,
		feed_id TEXT NOT NULL,
		round_id INTEGER NOT NULL,
		operator_id INTEGER NOT NULL,
		s TEXT NOT NULL,
		e TEXT NOT NULL,
		PRIMARY KEY (set_id, feed_id, round_id, operator_id)
	);
`

func hex32(b [32]byte) string { return hex.EncodeToString(b[:]) }

func hexInt(x *big.Int) string { return fmt.Sprintf("0x%064x", x) }

func parseHexInt(s string) (*big.Int, error) {
	v, ok := new(big.Int).SetString(strings.TrimPrefix(s, "0x"), 16)
	if !ok {
		return nil, fmt.Errorf("store: bad hex integer %q", s)
	}
	return v, nil
}

func parseFeed(s string) ([32]byte, error) {
	var f [32]byte
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 {
		return f, fmt.Errorf("store: bad feed id %q", s)
	}
	copy(f[:], b)
	return f, nil
}

// Guard returns the durable quorum.Guard backed by this database.
func (s *Store) Guard() quorum.Guard { return guard{s} }

type guard struct{ s *Store }

// Begin claims (set, feed, round) for payloadHash in a single transaction. The claim is
// committed (and, with synchronous=FULL, flushed) before Begin returns, i.e. before the
// caller produces any signature. A conflicting request is recorded as evidence and the
// evidence is committed even though the request is refused.
func (g guard) Begin(k quorum.GuardKey, h [32]byte) (*quorum.Signature, error) {
	tx, err := g.s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("store: guard begin: %w", err)
	}
	defer tx.Rollback()

	feed, hash := hex32(k.Feed), hex32(h)
	res, err := tx.Exec(
		`INSERT INTO signed_rounds (set_id, feed_id, round_id, payload_hash, claimed_at)
		 VALUES (?,?,?,?,?) ON CONFLICT DO NOTHING`,
		int64(k.SetID), feed, int64(k.Round), hash, time.Now().Unix(),
	)
	if err != nil {
		return nil, fmt.Errorf("store: guard begin: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return nil, tx.Commit() // free: caller may sign
	}

	var (
		existing string
		op       sql.NullInt64
		sS, sE   sql.NullString
	)
	err = tx.QueryRow(
		`SELECT payload_hash, operator_id, s, e FROM signed_rounds WHERE set_id=? AND feed_id=? AND round_id=?`,
		int64(k.SetID), feed, int64(k.Round),
	).Scan(&existing, &op, &sS, &sE)
	if err != nil {
		return nil, fmt.Errorf("store: guard begin: %w", err)
	}

	if existing != hash {
		_, err := tx.Exec(
			`INSERT INTO equivocation_evidence (kind, set_id, feed_id, round_id, existing_ref, requested_ref, seen_at)
			 VALUES ('payload',?,?,?,?,?,?)`,
			int64(k.SetID), feed, int64(k.Round), existing, hash, time.Now().Unix(),
		)
		if err != nil {
			return nil, fmt.Errorf("store: guard evidence: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("store: guard evidence: %w", err)
		}
		return nil, quorum.ErrConflict
	}

	if !sS.Valid || !sE.Valid || !op.Valid {
		return nil, tx.Commit() // claimed earlier, crashed before Complete: sign again (deterministic nonce)
	}
	sv, err := parseHexInt(sS.String)
	if err != nil {
		return nil, err
	}
	ev, err := parseHexInt(sE.String)
	if err != nil {
		return nil, err
	}
	return &quorum.Signature{Operator: uint8(op.Int64), S: sv, E: ev}, tx.Commit()
}

func (g guard) Complete(k quorum.GuardKey, sig quorum.Signature) error {
	feed := hex32(k.Feed)
	res, err := g.s.db.Exec(
		`UPDATE signed_rounds SET operator_id=?, s=?, e=?
		 WHERE set_id=? AND feed_id=? AND round_id=? AND s IS NULL`,
		int64(sig.Operator), hexInt(sig.S), hexInt(sig.E), int64(k.SetID), feed, int64(k.Round),
	)
	if err != nil {
		return fmt.Errorf("store: guard complete: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return nil
	}
	var stored sql.NullString
	err = g.s.db.QueryRow(
		`SELECT s FROM signed_rounds WHERE set_id=? AND feed_id=? AND round_id=?`,
		int64(k.SetID), feed, int64(k.Round),
	).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("store: guard complete without begin")
	}
	if err != nil {
		return fmt.Errorf("store: guard complete: %w", err)
	}
	if stored.String == hexInt(sig.S) {
		return nil // idempotent
	}
	return errors.New("store: guard complete: a different signature is already stored")
}

// Evidence is one recorded equivocation.
type Evidence struct {
	Kind      string
	SetID     uint32
	Feed      [32]byte
	Round     uint64
	Operator  uint8 // 0 when unknown
	Existing  string
	Requested string
	SeenAt    int64
}

func (s *Store) Evidence(setID uint32, feed [32]byte, round uint64) ([]Evidence, error) {
	rows, err := s.db.Query(
		`SELECT kind, operator_id, existing_ref, requested_ref, seen_at FROM equivocation_evidence
		 WHERE set_id=? AND feed_id=? AND round_id=? ORDER BY id`,
		int64(setID), hex32(feed), int64(round),
	)
	if err != nil {
		return nil, fmt.Errorf("store: evidence: %w", err)
	}
	defer rows.Close()
	var out []Evidence
	for rows.Next() {
		e := Evidence{SetID: setID, Feed: feed, Round: round}
		var op sql.NullInt64
		if err := rows.Scan(&e.Kind, &op, &e.Existing, &e.Requested, &e.SeenAt); err != nil {
			return nil, fmt.Errorf("store: evidence: %w", err)
		}
		e.Operator = uint8(op.Int64)
		out = append(out, e)
	}
	return out, rows.Err()
}

// SaveReport stores a signed report. It does NOT verify the signature (the caller does,
// via Report.Verify). A second, different report from the same operator for the same
// round is recorded as evidence and refused with quorum.ErrConflict; the identical
// report again is a no-op.
func (s *Store) SaveReport(r *quorum.Report, own bool) error {
	d, err := r.Digest()
	if err != nil {
		return err
	}
	if r.S == nil || r.E == nil {
		return fmt.Errorf("%w: missing signature", quorum.ErrBadSignature)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("store: save report: %w", err)
	}
	defer tx.Rollback()

	feed, digest := hex32(r.Feed), hexInt(d)
	ownInt := 0
	if own {
		ownInt = 1
	}
	res, err := tx.Exec(
		`INSERT INTO observations (set_id, feed_id, round_id, operator_id, value, decimals, observed_at,
		   source_count, spread_bps, digest_hex, s, e, own, received_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
		int64(r.SetID), feed, int64(r.Round), int64(r.Operator), r.Value.String(), int(r.Decimals),
		int64(r.ObservedAt), int(r.SourceCount), int64(r.SpreadBps), digest, hexInt(r.S), hexInt(r.E),
		ownInt, time.Now().Unix(),
	)
	if err != nil {
		return fmt.Errorf("store: save report: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return tx.Commit()
	}
	var existing string
	err = tx.QueryRow(
		`SELECT digest_hex FROM observations WHERE set_id=? AND feed_id=? AND round_id=? AND operator_id=?`,
		int64(r.SetID), feed, int64(r.Round), int64(r.Operator),
	).Scan(&existing)
	if err != nil {
		return fmt.Errorf("store: save report: %w", err)
	}
	if existing == digest {
		return tx.Commit()
	}
	if _, err := tx.Exec(
		`INSERT INTO equivocation_evidence (kind, set_id, feed_id, round_id, operator_id, existing_ref, requested_ref, seen_at)
		 VALUES ('report',?,?,?,?,?,?,?)`,
		int64(r.SetID), feed, int64(r.Round), int64(r.Operator), existing, digest, time.Now().Unix(),
	); err != nil {
		return fmt.Errorf("store: report evidence: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: report evidence: %w", err)
	}
	return quorum.ErrConflict
}

const reportCols = `operator_id, value, decimals, observed_at, source_count, spread_bps, s, e`

func scanReport(sc interface{ Scan(...any) error }, setID uint32, feed [32]byte, round uint64) (*quorum.Report, error) {
	var (
		op, dec, obs, src, spr int64
		val, sS, sE            string
	)
	if err := sc.Scan(&op, &val, &dec, &obs, &src, &spr, &sS, &sE); err != nil {
		return nil, err
	}
	v, ok := new(big.Int).SetString(val, 10)
	if !ok {
		return nil, fmt.Errorf("store: bad value %q", val)
	}
	sv, err := parseHexInt(sS)
	if err != nil {
		return nil, err
	}
	ev, err := parseHexInt(sE)
	if err != nil {
		return nil, err
	}
	return &quorum.Report{
		Operator: uint8(op), SetID: setID, Feed: feed, Round: round, Value: v,
		Decimals: uint8(dec), ObservedAt: uint64(obs), SourceCount: uint8(src), SpreadBps: uint32(spr),
		S: sv, E: ev,
	}, nil
}

// Report returns one operator's report for a round (ErrNotFound if none).
func (s *Store) Report(setID uint32, feed [32]byte, round uint64, operator uint8) (*quorum.Report, error) {
	r, err := scanReport(s.db.QueryRow(
		`SELECT `+reportCols+` FROM observations WHERE set_id=? AND feed_id=? AND round_id=? AND operator_id=?`,
		int64(setID), hex32(feed), int64(round), int64(operator),
	), setID, feed, round)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: report: %w", err)
	}
	return r, nil
}

// Reports returns all stored reports for a round, ordered by operator id.
func (s *Store) Reports(setID uint32, feed [32]byte, round uint64) ([]quorum.Report, error) {
	rows, err := s.db.Query(
		`SELECT `+reportCols+` FROM observations WHERE set_id=? AND feed_id=? AND round_id=? ORDER BY operator_id`,
		int64(setID), hex32(feed), int64(round),
	)
	if err != nil {
		return nil, fmt.Errorf("store: reports: %w", err)
	}
	defer rows.Close()
	var out []quorum.Report
	for rows.Next() {
		r, err := scanReport(rows, setID, feed, round)
		if err != nil {
			return nil, fmt.Errorf("store: reports: %w", err)
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

// SaveCertificate stores a certificate. Saving the same payload again merges in any
// signatures that were missing; a different payload for the same (set, feed, round) is
// refused with quorum.ErrConflict (and recorded as evidence).
func (s *Store) SaveCertificate(c *quorum.Certificate) error {
	a := &c.Attestation
	payload, err := a.Encode()
	if err != nil {
		return err
	}
	ph := sha256.Sum256(payload)
	feed := hex32(a.FeedID)

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("store: save certificate: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO certificates (set_id, feed_id, round_id, value, decimals, observed_at, issued_at, valid_until,
		   source_count, spread_bps, payload_hash)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
		int64(a.OperatorSetID), feed, int64(a.RoundID), a.Value.String(), int(a.Decimals),
		int64(a.ObservedAt), int64(a.IssuedAt), int64(a.ValidUntil), int(a.SourceCount), int64(a.SpreadBps), hex32(ph),
	)
	if err != nil {
		return fmt.Errorf("store: save certificate: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var existing string
		if err := tx.QueryRow(
			`SELECT payload_hash FROM certificates WHERE set_id=? AND feed_id=? AND round_id=?`,
			int64(a.OperatorSetID), feed, int64(a.RoundID),
		).Scan(&existing); err != nil {
			return fmt.Errorf("store: save certificate: %w", err)
		}
		if existing != hex32(ph) {
			if _, err := tx.Exec(
				`INSERT INTO equivocation_evidence (kind, set_id, feed_id, round_id, existing_ref, requested_ref, seen_at)
				 VALUES ('payload',?,?,?,?,?,?)`,
				int64(a.OperatorSetID), feed, int64(a.RoundID), existing, hex32(ph), time.Now().Unix(),
			); err != nil {
				return fmt.Errorf("store: certificate evidence: %w", err)
			}
			if err := tx.Commit(); err != nil {
				return fmt.Errorf("store: certificate evidence: %w", err)
			}
			return quorum.ErrConflict
		}
	}
	for _, sig := range c.Signatures {
		if _, err := tx.Exec(
			`INSERT INTO certificate_signatures (set_id, feed_id, round_id, operator_id, s, e)
			 VALUES (?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
			int64(a.OperatorSetID), feed, int64(a.RoundID), int64(sig.Operator), hexInt(sig.S), hexInt(sig.E),
		); err != nil {
			return fmt.Errorf("store: save certificate: %w", err)
		}
	}
	return tx.Commit()
}

const certCols = `set_id, feed_id, round_id, value, decimals, observed_at, issued_at, valid_until, source_count, spread_bps`

func (s *Store) loadCertificate(row *sql.Row) (*quorum.Certificate, error) {
	var (
		set, round, dec, obs, iss, until, src, spr int64
		feedHex, val                               string
	)
	err := row.Scan(&set, &feedHex, &round, &val, &dec, &obs, &iss, &until, &src, &spr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: certificate: %w", err)
	}
	feed, err := parseFeed(feedHex)
	if err != nil {
		return nil, err
	}
	v, ok := new(big.Int).SetString(val, 10)
	if !ok {
		return nil, fmt.Errorf("store: bad value %q", val)
	}
	c := &quorum.Certificate{Attestation: attest.Attestation{
		Version: attest.Version, FeedID: feed, Value: v, Decimals: uint8(dec),
		ObservedAt: uint64(obs), IssuedAt: uint64(iss), ValidUntil: uint64(until),
		RoundID: uint64(round), SourceCount: uint8(src), SpreadBps: uint32(spr), OperatorSetID: uint32(set),
	}}

	rows, err := s.db.Query(
		`SELECT operator_id, s, e FROM certificate_signatures WHERE set_id=? AND feed_id=? AND round_id=? ORDER BY operator_id`,
		set, feedHex, round,
	)
	if err != nil {
		return nil, fmt.Errorf("store: certificate signatures: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var op int64
		var sS, sE string
		if err := rows.Scan(&op, &sS, &sE); err != nil {
			return nil, fmt.Errorf("store: certificate signatures: %w", err)
		}
		sv, err := parseHexInt(sS)
		if err != nil {
			return nil, err
		}
		ev, err := parseHexInt(sE)
		if err != nil {
			return nil, err
		}
		c.Signatures = append(c.Signatures, quorum.Signature{Operator: uint8(op), S: sv, E: ev})
	}
	return c, rows.Err()
}

func (s *Store) Certificate(setID uint32, feed [32]byte, round uint64) (*quorum.Certificate, error) {
	return s.loadCertificate(s.db.QueryRow(
		`SELECT `+certCols+` FROM certificates WHERE set_id=? AND feed_id=? AND round_id=?`,
		int64(setID), hex32(feed), int64(round),
	))
}

func (s *Store) LatestCertificate(setID uint32, feed [32]byte) (*quorum.Certificate, error) {
	return s.loadCertificate(s.db.QueryRow(
		`SELECT `+certCols+` FROM certificates WHERE set_id=? AND feed_id=? ORDER BY round_id DESC LIMIT 1`,
		int64(setID), hex32(feed),
	))
}

// CountEvidence returns the number of recorded equivocations (for monitoring).
func (s *Store) CountEvidence() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM equivocation_evidence`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: count evidence: %w", err)
	}
	return n, nil
}
