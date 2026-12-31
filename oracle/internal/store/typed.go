package store

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

// TypedCertificate is the durable V2 wire artifact and its decoded metadata.
type TypedCertificate struct {
	FeedID         string          `json:"feed_id"`
	Round          uint64          `json:"round"`
	IssuedAt       uint64          `json:"issued_at"`
	ValidUntil     uint64          `json:"valid_until"`
	Value          json.RawMessage `json:"value"`
	ValueCBOR      []byte          `json:"value_cbor"`
	Schema         []byte          `json:"schema_cbor"`
	Manifest       []byte          `json:"manifest_cbor"`
	Header         []byte          `json:"header"`
	Certificate    []byte          `json:"certificate"`
	Signers        int             `json:"signers"`
	SourceVerified bool            `json:"source_verified"`
}

var (
	ErrTypedEquivocation         = errors.New("store: refusing second V2 header for feed/round (anti-equivocation)")
	ErrTypedCertificateConflict  = errors.New("store: conflicting V2 certificate for feed/round")
	ErrTypedCoordinationConflict = errors.New("store: conflicting V2 coordination action for feed/round/view")
	ErrTypedRoundRegression      = errors.New("store: refusing V2 signing round below persisted feed high-water mark")
)

func (s *Store) InitTyped() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS typed_signing_locks(feed TEXT NOT NULL, round_id INTEGER NOT NULL, header BLOB NOT NULL, signature BLOB NOT NULL, PRIMARY KEY(feed,round_id));
		CREATE TABLE IF NOT EXISTS typed_coordination(
			feed TEXT NOT NULL, round_id INTEGER NOT NULL,
			highest_view INTEGER NOT NULL DEFAULT 0,
			signed_view INTEGER,
			signed_header BLOB, signature BLOB,
			view_proof_hash BLOB,
			PRIMARY KEY(feed,round_id)
		);
		CREATE TABLE IF NOT EXISTS typed_view_change_votes(
			feed TEXT NOT NULL, round_id INTEGER NOT NULL,
			source_view INTEGER NOT NULL, target_view INTEGER NOT NULL,
			vote BLOB NOT NULL,
			PRIMARY KEY(feed,round_id,source_view,target_view)
		);
		CREATE TABLE IF NOT EXISTS typed_certificates(feed TEXT NOT NULL, round_id INTEGER NOT NULL, issued_at INTEGER NOT NULL, valid_until INTEGER NOT NULL, value_json TEXT NOT NULL, schema_cbor BLOB NOT NULL, header BLOB NOT NULL, certificate BLOB NOT NULL, signers INTEGER NOT NULL, source_verified INTEGER NOT NULL, value_cbor BLOB NOT NULL DEFAULT X'', manifest_cbor BLOB NOT NULL DEFAULT X'', PRIMARY KEY(feed,round_id));
	`)
	if err != nil {
		return err
	}
	if err := ensureTypedColumn(s.db, "value_cbor", "BLOB NOT NULL DEFAULT X''"); err != nil {
		return err
	}
	if err := ensureTypedColumn(s.db, "manifest_cbor", "BLOB NOT NULL DEFAULT X''"); err != nil {
		return err
	}
	// Migrate existing anti-equivocation claims into the unified coordination
	// record. Existing claims are view-0 signatures and must survive upgrades.
	_, err = s.db.Exec(`INSERT OR IGNORE INTO typed_coordination(feed,round_id,highest_view,signed_view,signed_header,signature)
		SELECT feed,round_id,0,0,header,signature FROM typed_signing_locks`)
	return err
}

func ensureTypedColumn(db *sql.DB, column, definition string) error {
	rows, err := db.Query(`PRAGMA table_info(typed_certificates)`)
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &typ, &notnull, &defaultValue, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == column {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if found {
		return nil
	}
	_, err = db.Exec(`ALTER TABLE typed_certificates ADD COLUMN ` + column + ` ` + definition)
	return err
}

// ClaimTypedSignature is the compatibility view-0 signing API.
func (s *Store) ClaimTypedSignature(feed string, round uint64, header, sig []byte) ([]byte, error) {
	return s.ClaimTypedSignatureAtView(feed, round, 0, header, sig)
}

// ReserveTypedHeader commits the decision before asking any signer. A NULL
// signature is an unfinished reservation, resumable only with identical bytes.
func (s *Store) ReserveTypedHeader(feed string, round uint64, header []byte) ([]byte, error) {
	return s.claimTyped(feed, round, 0, header, nil)
}

// ClaimTypedSignatureAtView atomically claims the one signing action allowed
// for a feed/round. It refuses to sign a view that has already been abandoned
// and returns the first persisted signature for an identical retry.
func (s *Store) ClaimTypedSignatureAtView(feed string, round, view uint64, header, sig []byte) ([]byte, error) {
	if len(sig) == 0 {
		return nil, errors.New("store: empty signature")
	}
	return s.claimTyped(feed, round, view, header, sig)
}

func (s *Store) claimTyped(feed string, round, view uint64, header, sig []byte) ([]byte, error) {
	if feed == "" || len(header) == 0 || round > uint64(^uint64(0)>>1) || view > uint64(^uint64(0)>>1) {
		return nil, errors.New("store: invalid typed signing claim")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Round IDs are normally derived from wall-clock ticks by the runtime. Keep
	// a durable per-feed high-water mark so clock rollback, stale scheduling,
	// or replay after restart cannot make this operator sign an older round.
	var maxRound sql.NullInt64
	if err := tx.QueryRow(`SELECT MAX(round_id) FROM typed_coordination WHERE feed=?`, feed).Scan(&maxRound); err != nil {
		return nil, err
	}
	if maxRound.Valid && round < uint64(maxRound.Int64) {
		return nil, ErrTypedRoundRegression
	}
	var highest int64
	var signedView sql.NullInt64
	var oldHeader, oldSig []byte
	err = tx.QueryRow(`SELECT highest_view,signed_view,signed_header,signature FROM typed_coordination WHERE feed=? AND round_id=?`, feed, int64(round)).Scan(&highest, &signedView, &oldHeader, &oldSig)
	if errors.Is(err, sql.ErrNoRows) {
		if view != 0 {
			return nil, ErrTypedCoordinationConflict
		}
		_, err = tx.Exec(`INSERT INTO typed_coordination(feed,round_id,highest_view,signed_view,signed_header,signature) VALUES(?,?,0,0,?,?)`, feed, int64(round), header, sig)
		if err != nil {
			return nil, err
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		return sig, nil
	}
	if err != nil {
		return nil, err
	}
	if signedView.Valid {
		if uint64(signedView.Int64) == view && string(oldHeader) == string(header) {
			if len(oldSig) == 0 && len(sig) > 0 {
				if _, err = tx.Exec(`UPDATE typed_coordination SET signature=? WHERE feed=? AND round_id=?`, sig, feed, int64(round)); err != nil {
					return nil, err
				}
				return sig, tx.Commit()
			}
			return oldSig, nil
		}
		return nil, ErrTypedEquivocation
	}
	if uint64(highest) != view {
		return nil, ErrTypedCoordinationConflict
	}
	var voteCount int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM typed_view_change_votes WHERE feed=? AND round_id=? AND source_view=?`, feed, int64(round), int64(view)).Scan(&voteCount); err != nil {
		return nil, err
	}
	if voteCount > 0 {
		return nil, ErrTypedCoordinationConflict
	}
	_, err = tx.Exec(`UPDATE typed_coordination SET signed_view=?,signed_header=?,signature=? WHERE feed=? AND round_id=? AND signed_view IS NULL AND highest_view=?`, int64(view), header, sig, feed, int64(round), int64(view))
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return sig, nil
}

// ClaimTypedViewChangeVote durably records one authenticated vote to abandon
// sourceView. The caller must verify the vote signature before calling this.
// A node that has signed any proposal for this feed/round cannot vote to
// abandon it. Replaying the identical vote is idempotent.
func (s *Store) ClaimTypedViewChangeVote(feed string, round, sourceView, targetView uint64, vote []byte) error {
	if feed == "" || len(vote) == 0 || round > uint64(^uint64(0)>>1) || sourceView > uint64(^uint64(0)>>1) || targetView > uint64(^uint64(0)>>1) || targetView != sourceView+1 {
		return errors.New("store: invalid typed view-change vote")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var highest int64
	var signedView sql.NullInt64
	err = tx.QueryRow(`SELECT highest_view,signed_view FROM typed_coordination WHERE feed=? AND round_id=?`, feed, int64(round)).Scan(&highest, &signedView)
	if errors.Is(err, sql.ErrNoRows) {
		if sourceView != 0 {
			return ErrTypedCoordinationConflict
		}
		_, err = tx.Exec(`INSERT INTO typed_coordination(feed,round_id,highest_view) VALUES(?,?,0)`, feed, int64(round))
	} else if err == nil {
		if signedView.Valid || uint64(highest) != sourceView {
			return ErrTypedCoordinationConflict
		}
	} else {
		return err
	}
	if err != nil {
		return err
	}
	var existing []byte
	err = tx.QueryRow(`SELECT vote FROM typed_view_change_votes WHERE feed=? AND round_id=? AND source_view=? AND target_view=?`, feed, int64(round), int64(sourceView), int64(targetView)).Scan(&existing)
	if err == nil {
		if string(existing) != string(vote) {
			return ErrTypedCoordinationConflict
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = tx.Exec(`INSERT INTO typed_view_change_votes(feed,round_id,source_view,target_view,vote) VALUES(?,?,?,?,?)`, feed, int64(round), int64(sourceView), int64(targetView), vote)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// AcceptTypedView persists a quorum-certified transition. Certificate
// verification is deliberately performed by the protocol layer; this method
// enforces monotonic, atomic local state and requires a non-empty proof hash.
func (s *Store) AcceptTypedView(feed string, round, targetView uint64, proofHash []byte) error {
	if feed == "" || len(proofHash) == 0 || round > uint64(^uint64(0)>>1) || targetView == 0 || targetView > uint64(^uint64(0)>>1) {
		return errors.New("store: invalid certified typed view")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var highest int64
	var signedView sql.NullInt64
	err = tx.QueryRow(`SELECT highest_view,signed_view FROM typed_coordination WHERE feed=? AND round_id=?`, feed, int64(round)).Scan(&highest, &signedView)
	if errors.Is(err, sql.ErrNoRows) {
		if targetView != 1 {
			return ErrTypedCoordinationConflict
		}
		_, err = tx.Exec(`INSERT INTO typed_coordination(feed,round_id,highest_view,view_proof_hash) VALUES(?,?,?,?)`, feed, int64(round), int64(targetView), proofHash)
	} else if err == nil {
		if signedView.Valid || targetView != uint64(highest)+1 {
			return ErrTypedCoordinationConflict
		}
		_, err = tx.Exec(`UPDATE typed_coordination SET highest_view=?,view_proof_hash=? WHERE feed=? AND round_id=? AND highest_view=? AND signed_view IS NULL`, int64(targetView), proofHash, feed, int64(round), highest)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// TypedCoordinationState is a read-only snapshot used during recovery and
// status reporting. SignedView is nil until this operator has signed.
type TypedCoordinationState struct {
	HighestView   uint64  `json:"highest_view"`
	SignedView    *uint64 `json:"signed_view,omitempty"`
	SignedHeader  []byte  `json:"signed_header,omitempty"`
	Signature     []byte  `json:"signature,omitempty"`
	ViewProofHash []byte  `json:"view_proof_hash,omitempty"`
}

func (s *Store) TypedCoordination(feed string, round uint64) (TypedCoordinationState, error) {
	if feed == "" || round > uint64(^uint64(0)>>1) {
		return TypedCoordinationState{}, errors.New("store: invalid typed coordination lookup")
	}
	var state TypedCoordinationState
	var highest int64
	var signed sql.NullInt64
	err := s.db.QueryRow(`SELECT highest_view,signed_view,signed_header,signature,view_proof_hash FROM typed_coordination WHERE feed=? AND round_id=?`, feed, int64(round)).Scan(&highest, &signed, &state.SignedHeader, &state.Signature, &state.ViewProofHash)
	if errors.Is(err, sql.ErrNoRows) {
		return TypedCoordinationState{}, ErrNotFound
	}
	if err != nil {
		return TypedCoordinationState{}, err
	}
	state.HighestView = uint64(highest)
	if signed.Valid {
		v := uint64(signed.Int64)
		state.SignedView = &v
	}
	return state, nil
}

func (s *Store) SaveTypedCertificate(c TypedCertificate) error {
	if c.FeedID == "" || c.Round > uint64(^uint64(0)>>1) || c.IssuedAt > uint64(^uint64(0)>>1) || c.ValidUntil > uint64(^uint64(0)>>1) || c.ValidUntil <= c.IssuedAt {
		return errors.New("store: invalid typed certificate metadata")
	}
	if len(c.Header) == 0 || len(c.Certificate) == 0 || len(c.Schema) == 0 || len(c.ValueCBOR) == 0 || len(c.Manifest) == 0 || c.Signers <= 0 {
		return errors.New("store: incomplete typed certificate")
	}
	if !json.Valid(c.Value) {
		return fmt.Errorf("store: typed value must be JSON")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var existingHeader []byte
	err = tx.QueryRow(`SELECT header FROM typed_certificates WHERE feed=? AND round_id=?`, c.FeedID, int64(c.Round)).Scan(&existingHeader)
	if err == nil && string(existingHeader) != string(c.Header) {
		return ErrTypedCertificateConflict
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = tx.Exec(`INSERT INTO typed_certificates(feed,round_id,issued_at,valid_until,value_json,schema_cbor,header,certificate,signers,source_verified,value_cbor,manifest_cbor) VALUES(?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(feed,round_id) DO UPDATE SET value_json=excluded.value_json,value_cbor=excluded.value_cbor,schema_cbor=excluded.schema_cbor,manifest_cbor=excluded.manifest_cbor,certificate=excluded.certificate,signers=excluded.signers,source_verified=excluded.source_verified WHERE header=excluded.header`, c.FeedID, int64(c.Round), int64(c.IssuedAt), int64(c.ValidUntil), string(c.Value), c.Schema, c.Header, c.Certificate, c.Signers, boolInt(c.SourceVerified), c.ValueCBOR, c.Manifest)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
func (s *Store) LatestTyped(feed string) (map[string]any, error) {
	var round, issued, valid int64
	var v string
	var schema, header, cert, valueCBOR, manifest []byte
	var signers, verified int
	e := s.db.QueryRow(`SELECT round_id,issued_at,valid_until,value_json,schema_cbor,header,certificate,signers,source_verified,value_cbor,manifest_cbor FROM typed_certificates WHERE feed=? ORDER BY round_id DESC LIMIT 1`, feed).Scan(&round, &issued, &valid, &v, &schema, &header, &cert, &signers, &verified, &valueCBOR, &manifest)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if e != nil {
		return nil, fmt.Errorf("store: latest typed certificate: %w", e)
	}
	return map[string]any{"feed_id": feed, "round": uint64(round), "issued_at": uint64(issued), "valid_until": uint64(valid), "value": json.RawMessage(v), "schema_cbor": base64.StdEncoding.EncodeToString(schema), "value_cbor": base64.StdEncoding.EncodeToString(valueCBOR), "manifest_cbor": base64.StdEncoding.EncodeToString(manifest), "header": base64.StdEncoding.EncodeToString(header), "certificate": base64.StdEncoding.EncodeToString(cert), "signers": signers, "source_verified": verified == 1}, nil
}
func (s *Store) TypedByRound(feed string, round uint64) (map[string]any, error) {
	if round > uint64(^uint64(0)>>1) {
		return nil, errors.New("store: round exceeds SQLite integer range")
	}
	var issued, valid int64
	var v string
	var schema, header, cert, valueCBOR, manifest []byte
	var signers, verified int
	e := s.db.QueryRow(`SELECT issued_at,valid_until,value_json,schema_cbor,header,certificate,signers,source_verified,value_cbor,manifest_cbor FROM typed_certificates WHERE feed=? AND round_id=?`, feed, int64(round)).Scan(&issued, &valid, &v, &schema, &header, &cert, &signers, &verified, &valueCBOR, &manifest)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if e != nil {
		return nil, fmt.Errorf("store: typed certificate: %w", e)
	}
	return map[string]any{"feed_id": feed, "round": round, "issued_at": uint64(issued), "valid_until": uint64(valid), "value": json.RawMessage(v), "schema_cbor": base64.StdEncoding.EncodeToString(schema), "value_cbor": base64.StdEncoding.EncodeToString(valueCBOR), "manifest_cbor": base64.StdEncoding.EncodeToString(manifest), "header": base64.StdEncoding.EncodeToString(header), "certificate": base64.StdEncoding.EncodeToString(cert), "signers": signers, "source_verified": verified == 1}, nil
}
