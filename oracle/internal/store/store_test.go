package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/signer"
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

func sample(feed string, round uint64) *signer.Signed {
	return &signer.Signed{
		Feed: feed, Value: "320000000000", Decimals: 8, RoundID: round,
		ObservedAt: 1000, IssuedAt: 1003, ValidUntil: 1900, OperatorSetID: 1,
		PayloadHex: "aa", DigestHex: "0xbb", S: "0xcc", E: "0xdd",
	}
}

func TestNextRoundIsMonotonic(t *testing.T) {
	s, _ := open(t)

	r1, _ := s.NextRound("ETH/USD", 100)
	r2, _ := s.NextRound("ETH/USD", 100) // same second
	r3, _ := s.NextRound("ETH/USD", 50)  // clock went back
	r4, _ := s.NextRound("ETH/USD", 500)

	if r1 != 100 || r2 != 101 || r3 != 102 || r4 != 500 {
		t.Fatalf("got %d %d %d %d", r1, r2, r3, r4)
	}
}

func TestNextRoundPerFeed(t *testing.T) {
	s, _ := open(t)

	s.NextRound("ETH/USD", 900)
	r, _ := s.NextRound("BTC/USD", 100)
	if r != 100 {
		t.Fatalf("feeds must not share a counter, got %d", r)
	}
}

func TestNextRoundSurvivesRestart(t *testing.T) {
	s, path := open(t)
	s.NextRound("ETH/USD", 1000)
	s.Close()

	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()

	// clock rolled back after restart: must still go forward
	r, err := s2.NextRound("ETH/USD", 10)
	if err != nil || r != 1001 {
		t.Fatalf("round=%d err=%v", r, err)
	}
}

func TestSaveAndRead(t *testing.T) {
	s, _ := open(t)

	if _, err := s.Latest("ETH/USD"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty store: %v", err)
	}

	for _, r := range []uint64{10, 12, 11} {
		if err := s.Save(sample("ETH/USD", r)); err != nil {
			t.Fatal(err)
		}
	}
	s.Save(sample("BTC/USD", 99))

	latest, err := s.Latest("ETH/USD")
	if err != nil || latest.RoundID != 12 {
		t.Fatalf("latest: %+v %v", latest, err)
	}
	if *latest != *sample("ETH/USD", 12) {
		t.Fatalf("roundtrip mismatch: %+v", latest)
	}

	got, err := s.ByRound("ETH/USD", 11)
	if err != nil || got.RoundID != 11 {
		t.Fatalf("by round: %+v %v", got, err)
	}

	if _, err := s.ByRound("ETH/USD", 13); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing round: %v", err)
	}
}

func TestOneAttestationPerRound(t *testing.T) {
	s, _ := open(t)

	if err := s.Save(sample("ETH/USD", 10)); err != nil {
		t.Fatal(err)
	}
	other := sample("ETH/USD", 10)
	other.Value = "1" // a different payload for an already used round
	if err := s.Save(other); !errors.Is(err, ErrRoundExists) {
		t.Fatalf("got %v", err)
	}
}

func TestSignerWithPersistentRounds(t *testing.T) {
	s, path := open(t)

	sk, _ := signer.ParseSecretKey("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")
	newSigner := func(st *Store) *signer.Signer {
		sg, err := signer.New(signer.Config{SecretKey: sk, OperatorSetID: 1, TTL: 15 * time.Minute, Rounds: st})
		if err != nil {
			t.Fatal(err)
		}
		return sg
	}

	feed := config.Feeds[1] // ETH/USD
	now := time.Unix(1_800_000_000, 0)
	res := aggregator.Result{
		FeedID: feed.ID, Status: aggregator.OK, Price: 3200, SpreadPct: 0.12,
		ObservedAt: now.Unix() - 2, Used: []string{"a", "b", "c"},
	}

	sign := func(sg *signer.Signer, st *Store, at time.Time) *signer.Signed {
		a, err := sg.Sign(feed, res, at)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.Save(a); err != nil {
			t.Fatal(err)
		}
		return a
	}

	a1 := sign(newSigner(s), s, now)
	a2 := sign(newSigner(s), s, now) // same second
	if a2.RoundID != a1.RoundID+1 {
		t.Fatalf("rounds %d, %d", a1.RoundID, a2.RoundID)
	}

	// restart + clock rolled back 10 minutes
	s.Close()
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()

	a3 := sign(newSigner(s2), s2, now.Add(-10*time.Minute))
	if a3.RoundID != a2.RoundID+1 {
		t.Fatalf("round went backwards after restart: %d after %d", a3.RoundID, a2.RoundID)
	}

	latest, err := s2.Latest(feed.ID)
	if err != nil || latest.RoundID != a3.RoundID || latest.OperatorSetID != 1 {
		t.Fatalf("latest: %+v %v", latest, err)
	}
}
