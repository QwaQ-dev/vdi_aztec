package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func open(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "vdi.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, path
}

func TestTypedSigningLockAndCertificateRejectEquivocation(t *testing.T) {
	s, _ := open(t)
	if err := s.InitTyped(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClaimTypedSignature("BTC/USD", 42, []byte("header-a"), []byte("signature-a")); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ClaimTypedSignature("BTC/USD", 42, []byte("header-a"), []byte("signature-b")); err != nil || string(got) != "signature-a" {
		t.Fatalf("identical claim did not return persisted signature: %q %v", got, err)
	}
	if _, err := s.ClaimTypedSignature("BTC/USD", 42, []byte("header-b"), []byte("signature-b")); !errors.Is(err, ErrTypedEquivocation) {
		t.Fatalf("conflicting signing claim: %v", err)
	}
	cert := TypedCertificate{FeedID: "BTC/USD", Round: 42, IssuedAt: 100, ValidUntil: 200, Value: []byte(`12345`), ValueCBOR: []byte{1}, Schema: []byte{1}, Manifest: []byte{0xf6}, Header: []byte("header-a"), Certificate: []byte("cert-a"), Signers: 3}
	if err := s.SaveTypedCertificate(cert); err != nil {
		t.Fatal(err)
	}
	stored, err := s.TypedByRound("BTC/USD", 42)
	if err != nil {
		t.Fatal(err)
	}
	if stored["value_cbor"] == "" || stored["manifest_cbor"] == "" {
		t.Fatalf("V2 canonical bytes were not persisted: %#v", stored)
	}
	cert.Certificate = []byte("cert-b")
	if err := s.SaveTypedCertificate(cert); err != nil {
		t.Fatalf("same-header certificate refresh: %v", err)
	}
	cert.Header = []byte("header-b")
	if err := s.SaveTypedCertificate(cert); !errors.Is(err, ErrTypedCertificateConflict) {
		t.Fatalf("conflicting certificate accepted: %v", err)
	}
}

func TestTypedStoreRejectsSQLiteIntegerOverflow(t *testing.T) {
	s, _ := open(t)
	if err := s.InitTyped(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClaimTypedSignature("BTC/USD", ^uint64(0), []byte("h"), []byte("s")); err == nil {
		t.Fatal("overflowing round accepted")
	}
}

func TestTypedCoordinationMutualExclusionAndViewProgression(t *testing.T) {
	s, path := open(t)
	if err := s.InitTyped(); err != nil {
		t.Fatal(err)
	}
	feed, round := "BTC/USD", uint64(77)

	// A view-change vote excludes signing in the abandoned view.
	if err := s.ClaimTypedViewChangeVote(feed, round, 0, 1, []byte("vote-0-1")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClaimTypedSignatureAtView(feed, round, 0, []byte("header-v0"), []byte("sig-v0")); !errors.Is(err, ErrTypedCoordinationConflict) {
		t.Fatalf("signed abandoned view: %v", err)
	}
	// Same vote is idempotent, but a different vote for the same transition is not.
	if err := s.ClaimTypedViewChangeVote(feed, round, 0, 1, []byte("vote-0-1")); err != nil {
		t.Fatalf("vote replay: %v", err)
	}
	if err := s.ClaimTypedViewChangeVote(feed, round, 0, 1, []byte("different-vote")); !errors.Is(err, ErrTypedCoordinationConflict) {
		t.Fatalf("conflicting vote accepted: %v", err)
	}

	if err := s.AcceptTypedView(feed, round, 1, []byte("quorum-proof-hash")); err != nil {
		t.Fatal(err)
	}
	if err := s.AcceptTypedView(feed, round, 1, []byte("quorum-proof-hash")); !errors.Is(err, ErrTypedCoordinationConflict) {
		t.Fatalf("same view transition accepted twice: %v", err)
	}
	if _, err := s.ClaimTypedSignatureAtView(feed, round, 1, []byte("header-v1"), []byte("sig-v1")); err != nil {
		t.Fatalf("sign certified view: %v", err)
	}
	if _, err := s.ClaimTypedSignatureAtView(feed, round, 1, []byte("header-v1"), []byte("other-sig")); err != nil {
		t.Fatalf("identical signature claim must return original: %v", err)
	}
	if err := s.ClaimTypedViewChangeVote(feed, round, 1, 2, []byte("vote-1-2")); !errors.Is(err, ErrTypedCoordinationConflict) {
		t.Fatalf("signed operator voted to abandon same round: %v", err)
	}

	state, err := s.TypedCoordination(feed, round)
	if err != nil || state.HighestView != 1 || state.SignedView == nil || *state.SignedView != 1 || string(state.SignedHeader) != "header-v1" || string(state.Signature) != "sig-v1" {
		t.Fatalf("unexpected coordination state: %+v %v", state, err)
	}
	s.Close()
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	if err := s2.InitTyped(); err != nil {
		t.Fatal(err)
	}
	recovered, err := s2.TypedCoordination(feed, round)
	if err != nil || recovered.HighestView != 1 || recovered.SignedView == nil || *recovered.SignedView != 1 {
		t.Fatalf("coordination state did not survive restart: %+v %v", recovered, err)
	}
}

func TestTypedCoordinationSignatureExcludesViewChange(t *testing.T) {
	s, _ := open(t)
	if err := s.InitTyped(); err != nil {
		t.Fatal(err)
	}
	feed, round := "ETH/USD", uint64(88)
	if _, err := s.ClaimTypedSignatureAtView(feed, round, 0, []byte("header-v0"), []byte("sig-v0")); err != nil {
		t.Fatal(err)
	}
	if err := s.ClaimTypedViewChangeVote(feed, round, 0, 1, []byte("vote")); !errors.Is(err, ErrTypedCoordinationConflict) {
		t.Fatalf("signed view was abandoned: %v", err)
	}
	if _, err := s.ClaimTypedSignatureAtView(feed, round, 0, []byte("other-header"), []byte("other-sig")); !errors.Is(err, ErrTypedEquivocation) {
		t.Fatalf("equivocation accepted: %v", err)
	}
}

func TestTypedCoordinationRejectsSkippedAndInvalidViews(t *testing.T) {
	s, _ := open(t)
	if err := s.InitTyped(); err != nil {
		t.Fatal(err)
	}
	if err := s.AcceptTypedView("BTC/USD", 99, 2, []byte("proof")); !errors.Is(err, ErrTypedCoordinationConflict) {
		t.Fatalf("skipped view accepted: %v", err)
	}
	if err := s.ClaimTypedViewChangeVote("BTC/USD", 99, 0, 2, []byte("vote")); err == nil {
		t.Fatal("non-adjacent view-change accepted")
	}
	if err := s.AcceptTypedView("BTC/USD", 99, 1, nil); err == nil {
		t.Fatal("empty proof accepted")
	}
}

func TestTypedCoordinationMigratesLegacySigningLock(t *testing.T) {
	s, _ := open(t)
	if _, err := s.db.Exec(`CREATE TABLE typed_signing_locks(feed TEXT NOT NULL, round_id INTEGER NOT NULL, header BLOB NOT NULL, signature BLOB NOT NULL, PRIMARY KEY(feed,round_id))`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO typed_signing_locks(feed,round_id,header,signature) VALUES(?,?,?,?)`, "BTC/USD", 123, []byte("legacy-header"), []byte("legacy-signature")); err != nil {
		t.Fatal(err)
	}
	if err := s.InitTyped(); err != nil {
		t.Fatal(err)
	}
	state, err := s.TypedCoordination("BTC/USD", 123)
	if err != nil || state.HighestView != 0 || state.SignedView == nil || *state.SignedView != 0 || string(state.SignedHeader) != "legacy-header" || string(state.Signature) != "legacy-signature" {
		t.Fatalf("legacy signing lock was not migrated: %+v %v", state, err)
	}
	if _, err := s.ClaimTypedSignatureAtView("BTC/USD", 123, 0, []byte("legacy-header"), []byte("new-signature")); err != nil {
		t.Fatalf("legacy identical replay rejected: %v", err)
	}
	if _, err := s.ClaimTypedSignatureAtView("BTC/USD", 123, 0, []byte("different-header"), []byte("different-signature")); !errors.Is(err, ErrTypedEquivocation) {
		t.Fatalf("legacy equivocation was not preserved: %v", err)
	}
}

func TestTypedSigningRoundHighWaterMarkRejectsClockRollback(t *testing.T) {
	s, _ := open(t)
	if err := s.InitTyped(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClaimTypedSignature("BTC/USD", 100, []byte("header-100"), []byte("sig-100")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClaimTypedSignature("BTC/USD", 99, []byte("header-99"), []byte("sig-99")); !errors.Is(err, ErrTypedRoundRegression) {
		t.Fatalf("got %v, want ErrTypedRoundRegression", err)
	}
	// A lower round for a different feed is independent.
	if _, err := s.ClaimTypedSignature("ETH/USD", 1, []byte("header-1"), []byte("sig-1")); err != nil {
		t.Fatalf("different feed should have independent watermark: %v", err)
	}
}

func TestReservationSurvivesRestart(t *testing.T) {
	path := t.TempDir() + "/state.db"
	open := func() *Store {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.InitTyped(); err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	if sig, err := s.ReserveTypedHeader("BTC/USD", 9, []byte("a")); err != nil || len(sig) > 0 {
		t.Fatal(sig, err)
	}
	s.Close()
	s = open()
	defer s.Close()
	if _, err := s.ReserveTypedHeader("BTC/USD", 9, []byte("b")); err != ErrTypedEquivocation {
		t.Fatal(err)
	}
	if _, err := s.ClaimTypedSignature("BTC/USD", 9, []byte("a"), []byte("sig")); err != nil {
		t.Fatal(err)
	}
	if sig, err := s.ReserveTypedHeader("BTC/USD", 9, []byte("a")); err != nil || string(sig) != "sig" {
		t.Fatal(sig, err)
	}
}
