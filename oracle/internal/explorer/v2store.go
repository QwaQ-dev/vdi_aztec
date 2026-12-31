package explorer

import (
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// V2Att is an immutable, verified V2 certificate stored by the Explorer.
type V2Att struct {
	SetID          uint32
	Feed           string
	RoundID        uint64
	IssuedAt       int64
	ValidUntil     int64
	ValueJSON      string
	ValueCBOR      []byte
	SchemaCBOR     []byte
	ManifestCBOR   []byte
	Header         []byte
	Certificate    []byte
	Signers        int
	SourceVerified bool
	Digest         string
	FirstSeenAt    int64
	SourceOperator uint8
}

const v2ExplorerSchema = `
CREATE TABLE IF NOT EXISTS v2_conflict_evidence (
 set_id INTEGER NOT NULL, feed TEXT NOT NULL, round_id INTEGER NOT NULL,
 digest TEXT NOT NULL, certificate BLOB NOT NULL, PRIMARY KEY(set_id,feed,round_id,digest)
);
CREATE TABLE IF NOT EXISTS v2_attestations (
 set_id INTEGER NOT NULL, feed TEXT NOT NULL, round_id INTEGER NOT NULL,
 issued_at INTEGER NOT NULL, valid_until INTEGER NOT NULL, value_json TEXT NOT NULL,
 value_cbor BLOB NOT NULL, schema_cbor BLOB NOT NULL, manifest_cbor BLOB NOT NULL,
 header BLOB NOT NULL, certificate BLOB NOT NULL, signers INTEGER NOT NULL,
 source_verified INTEGER NOT NULL, digest TEXT NOT NULL, first_seen_at INTEGER NOT NULL,
 source_operator INTEGER NOT NULL, PRIMARY KEY(set_id,feed,round_id)
);
CREATE INDEX IF NOT EXISTS idx_v2_att_list ON v2_attestations(set_id,issued_at DESC,feed,round_id DESC);
CREATE TABLE IF NOT EXISTS v2_conflicts (
 set_id INTEGER NOT NULL, feed TEXT NOT NULL, round_id INTEGER NOT NULL,
 digest_stored TEXT NOT NULL, digest_other TEXT NOT NULL, seen_at INTEGER NOT NULL,
 source_operator INTEGER NOT NULL, PRIMARY KEY(set_id,feed,round_id,digest_other)
);
`

func (s *Store) InitV2() error {
	_, err := s.db.Exec(v2ExplorerSchema)
	return err
}

func (s *Store) SaveV2(a *V2Att) (bool, error) {
	if a == nil || a.Feed == "" || a.RoundID > uint64(^uint64(0)>>1) || a.IssuedAt < 0 || a.ValidUntil <= a.IssuedAt || a.Digest == "" {
		return false, errors.New("explorer: invalid V2 attestation metadata")
	}
	if !json.Valid([]byte(a.ValueJSON)) || len(a.ValueCBOR) == 0 || len(a.SchemaCBOR) == 0 || len(a.ManifestCBOR) == 0 || len(a.Header) == 0 || len(a.Certificate) == 0 || a.Signers <= 0 {
		return false, errors.New("explorer: incomplete V2 attestation")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO v2_attestations(set_id,feed,round_id,issued_at,valid_until,value_json,value_cbor,schema_cbor,manifest_cbor,header,certificate,signers,source_verified,digest,first_seen_at,source_operator) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
		int64(a.SetID), a.Feed, int64(a.RoundID), a.IssuedAt, a.ValidUntil, a.ValueJSON, a.ValueCBOR, a.SchemaCBOR, a.ManifestCBOR, a.Header, a.Certificate, a.Signers, v2BoolInt(a.SourceVerified), a.Digest, time.Now().Unix(), int(a.SourceOperator))
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return true, tx.Commit()
	}
	var stored string
	if err := tx.QueryRow(`SELECT digest FROM v2_attestations WHERE set_id=? AND feed=? AND round_id=?`, int64(a.SetID), a.Feed, int64(a.RoundID)).Scan(&stored); err != nil {
		return false, err
	}
	if stored == a.Digest {
		return false, tx.Commit()
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO v2_conflict_evidence SELECT set_id,feed,round_id,digest,certificate FROM v2_attestations WHERE set_id=? AND feed=? AND round_id=?`, a.SetID, a.Feed, a.RoundID); err != nil {
		return false, err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO v2_conflict_evidence VALUES(?,?,?,?,?)`, a.SetID, a.Feed, a.RoundID, a.Digest, a.Certificate); err != nil {
		return false, err
	}
	if _, err := tx.Exec(`INSERT INTO v2_conflicts(set_id,feed,round_id,digest_stored,digest_other,seen_at,source_operator) VALUES(?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`, int64(a.SetID), a.Feed, int64(a.RoundID), stored, a.Digest, time.Now().Unix(), int(a.SourceOperator)); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return false, ErrConflict
}

func scanV2Att(row interface{ Scan(...any) error }) (*V2Att, error) {
	var a V2Att
	var set, round, verified, source int64
	err := row.Scan(&set, &a.Feed, &round, &a.IssuedAt, &a.ValidUntil, &a.ValueJSON, &a.ValueCBOR, &a.SchemaCBOR, &a.ManifestCBOR, &a.Header, &a.Certificate, &a.Signers, &verified, &a.Digest, &a.FirstSeenAt, &source)
	if err != nil {
		return nil, err
	}
	a.SetID, a.RoundID, a.SourceVerified, a.SourceOperator = uint32(set), uint64(round), verified == 1, uint8(source)
	return &a, nil
}

const v2AttColumns = `set_id,feed,round_id,issued_at,valid_until,value_json,value_cbor,schema_cbor,manifest_cbor,header,certificate,signers,source_verified,digest,first_seen_at,source_operator`

// A conflict quarantines the entire feed for this set, even after pruning.
const unconflicted = ` NOT EXISTS (SELECT 1 FROM v2_conflicts c WHERE c.set_id=v2_attestations.set_id AND c.feed=v2_attestations.feed) `

func (s *Store) checkConflict(setID uint32, feed string) error {
	var found bool
	if err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM v2_conflicts WHERE set_id=? AND feed=?)`, setID, feed).Scan(&found); err != nil {
		return err
	}
	if found {
		return ErrConflict
	}
	return nil
}

func (s *Store) V2Latest(setID uint32, feed string) (*V2Att, error) {
	if err := s.checkConflict(setID, feed); err != nil {
		return nil, err
	}
	a, err := scanV2Att(s.db.QueryRow(`SELECT `+v2AttColumns+` FROM v2_attestations WHERE `+unconflicted+` AND set_id=? AND feed=? ORDER BY round_id DESC LIMIT 1`, int64(setID), feed))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return a, err
}

func (s *Store) V2ByRound(setID uint32, feed string, round uint64) (*V2Att, error) {
	if round > uint64(^uint64(0)>>1) {
		return nil, errors.New("explorer: V2 round exceeds SQLite integer range")
	}
	if err := s.checkConflict(setID, feed); err != nil {
		return nil, err
	}
	a, err := scanV2Att(s.db.QueryRow(`SELECT `+v2AttColumns+` FROM v2_attestations WHERE `+unconflicted+` AND set_id=? AND feed=? AND round_id=?`, int64(setID), feed, int64(round)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return a, err
}

func (s *Store) V2Feeds(setID uint32) ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT feed FROM v2_attestations WHERE set_id=? ORDER BY feed`, int64(setID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var feeds []string
	for rows.Next() {
		var feed string
		if err := rows.Scan(&feed); err != nil {
			return nil, err
		}
		feeds = append(feeds, feed)
	}
	return feeds, rows.Err()
}

func (s *Store) V2Recent(setID uint32, since int64, limit int) ([]V2Att, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("explorer: invalid V2 result limit")
	}
	rows, err := s.db.Query(`SELECT `+v2AttColumns+` FROM v2_attestations WHERE `+unconflicted+` AND set_id=? AND issued_at>=? ORDER BY issued_at DESC,feed,round_id DESC LIMIT ?`, int64(setID), since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []V2Att
	for rows.Next() {
		a, err := scanV2Att(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (s *Store) V2Conflicts(setID uint32) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM v2_conflicts WHERE set_id=?`, int64(setID)).Scan(&n)
	return n, err
}

// V2AttestationView is the public, already-verified Explorer representation.
type V2AttestationView struct {
	ID             string          `json:"id"`
	FeedID         string          `json:"feedId"`
	RoundID        uint64          `json:"roundId"`
	ObservedAt     string          `json:"observedAt,omitempty"`
	IssuedAt       string          `json:"issuedAt"`
	ValidUntil     string          `json:"validUntil"`
	Value          json.RawMessage `json:"value"`
	ValueCBOR      string          `json:"valueCbor"`
	SchemaCBOR     string          `json:"schemaCbor"`
	ManifestCBOR   string          `json:"manifestCbor"`
	Header         string          `json:"header"`
	Certificate    string          `json:"certificate"`
	Signers        int             `json:"signers"`
	Threshold      int             `json:"threshold"`
	OperatorSetID  uint32          `json:"operatorSetId"`
	SourceVerified bool            `json:"sourceVerified"`
	Digest         string          `json:"digest"`
	SourceOperator uint8           `json:"sourceOperator"`
	FirstSeenAt    string          `json:"firstSeenAt"`
}

func (a *V2Att) View(setID uint32, threshold int) V2AttestationView {
	var observed string
	if len(a.Header) == 217 {
		observed = iso(int64(binary.BigEndian.Uint64(a.Header[146:154])))
	}
	return V2AttestationView{ObservedAt: observed,
		ID: fmt.Sprintf("%s:%d", strings.ReplaceAll(a.Feed, "/", "-"), a.RoundID), FeedID: a.Feed,
		RoundID: a.RoundID, IssuedAt: iso(a.IssuedAt), ValidUntil: iso(a.ValidUntil), Value: json.RawMessage(a.ValueJSON),
		ValueCBOR: base64.StdEncoding.EncodeToString(a.ValueCBOR), SchemaCBOR: base64.StdEncoding.EncodeToString(a.SchemaCBOR),
		ManifestCBOR: base64.StdEncoding.EncodeToString(a.ManifestCBOR), Header: base64.StdEncoding.EncodeToString(a.Header),
		Certificate: base64.StdEncoding.EncodeToString(a.Certificate), Signers: a.Signers, Threshold: threshold, OperatorSetID: setID,
		SourceVerified: a.SourceVerified, Digest: a.Digest, SourceOperator: a.SourceOperator, FirstSeenAt: iso(a.FirstSeenAt),
	}
}

func v2BoolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (s *Store) V2Count(setID uint32) (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM v2_attestations WHERE set_id=?`, int64(setID)).Scan(&count)
	return count, err
}
