package store

import (
	"errors"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

type qc struct {
	set  *quorum.Set
	sks  map[uint8]*big.Int
	pol  quorum.Policy
	now  time.Time
	feed [32]byte
}

func newQC(t *testing.T) *qc {
	t.Helper()
	c := &qc{sks: map[uint8]*big.Int{}, now: time.Unix(1_800_000_000, 0)}
	var ops []quorum.Operator
	for i := 1; i <= 5; i++ {
		sk := big.NewInt(int64(2000 + i))
		c.sks[uint8(i)] = sk
		ops = append(ops, quorum.Operator{ID: uint8(i), PK: attest.SchnorrPublicKey(sk)})
	}
	set, err := quorum.NewSet(1, 3, ops)
	if err != nil {
		t.Fatal(err)
	}
	c.set = set
	c.pol = quorum.Policy{
		Feed: "BTC/USD", Decimals: 8, TTL: 20 * time.Minute, Tick: 5 * time.Minute,
		MaxReportAge: 10 * time.Minute, MaxClockSkew: 30 * time.Second, MaxLocalDeviationBps: 50,
	}
	c.feed = attest.FeedID("BTC/USD")
	return c
}

func (c *qc) round() uint64 { return c.pol.RoundAt(uint64(c.now.Unix())) }

func usd(n int64) *big.Int { return new(big.Int).Mul(big.NewInt(n), big.NewInt(100_000_000)) }

func (c *qc) report(t *testing.T, op uint8, v int64) quorum.Report {
	t.Helper()
	r := quorum.Report{
		Operator: op, SetID: 1, Feed: c.feed, Round: c.round(), Value: usd(v), Decimals: 8,
		ObservedAt: uint64(c.now.Unix()) - 10, SourceCount: 3, SpreadBps: 5,
	}
	if err := quorum.SignReport(c.sks[op], &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func (c *qc) proposal(rs ...quorum.Report) *quorum.Proposal {
	return &quorum.Proposal{
		SetID: 1, Feed: c.feed, Round: c.round(), IssuedAt: uint64(c.now.Unix()),
		Leader: c.pol.Leader(c.set, c.round()), Reports: rs,
	}
}

func TestGuardClaimComplete(t *testing.T) {
	s, _ := open(t)
	g := s.Guard()
	k := quorum.GuardKey{SetID: 1, Feed: attest.FeedID("BTC/USD"), Round: 42}
	h1, h2 := [32]byte{1}, [32]byte{2}

	if sig, err := g.Begin(k, h1); sig != nil || err != nil {
		t.Fatalf("free key: %v %v", sig, err)
	}
	want := quorum.Signature{Operator: 3, S: big.NewInt(111), E: big.NewInt(222)}
	if err := g.Complete(k, want); err != nil {
		t.Fatal(err)
	}
	if err := g.Complete(k, want); err != nil { // idempotent
		t.Fatalf("complete twice: %v", err)
	}
	if err := g.Complete(k, quorum.Signature{Operator: 3, S: big.NewInt(999), E: big.NewInt(1)}); err == nil {
		t.Fatal("a second, different signature must not overwrite the first")
	}

	got, err := g.Begin(k, h1)
	if err != nil || got == nil || got.Operator != 3 || got.S.Cmp(want.S) != 0 || got.E.Cmp(want.E) != 0 {
		t.Fatalf("replay: %+v %v", got, err)
	}
	if _, err := g.Begin(k, h2); !errors.Is(err, quorum.ErrConflict) {
		t.Fatalf("conflict: %v", err)
	}
	ev, err := s.Evidence(1, k.Feed, 42)
	if err != nil || len(ev) != 1 || ev[0].Kind != "payload" {
		t.Fatalf("evidence: %+v %v", ev, err)
	}
	if err := g.Complete(quorum.GuardKey{SetID: 1, Feed: k.Feed, Round: 7}, want); err == nil {
		t.Fatal("complete without begin must fail")
	}
}

func TestGuardSurvivesRestart(t *testing.T) {
	s, path := open(t)
	k := quorum.GuardKey{SetID: 1, Feed: attest.FeedID("ETH/USD"), Round: 9}
	h1, h2 := [32]byte{1}, [32]byte{2}

	// round 9: claimed AND completed
	s.Guard().Begin(k, h1)
	s.Guard().Complete(k, quorum.Signature{Operator: 2, S: big.NewInt(5), E: big.NewInt(6)})
	// round 10: claimed, process "crashes" before Complete
	k2 := quorum.GuardKey{SetID: 1, Feed: k.Feed, Round: 10}
	s.Guard().Begin(k2, h1)
	s.Close()

	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	g := s2.Guard()

	if sig, err := g.Begin(k, h1); err != nil || sig == nil || sig.S.Int64() != 5 {
		t.Fatalf("completed round after restart: %+v %v", sig, err)
	}
	if _, err := g.Begin(k, h2); !errors.Is(err, quorum.ErrConflict) {
		t.Fatalf("completed round, other payload: %v", err)
	}
	// crashed between claim and signature: the same payload may be signed again ...
	if sig, err := g.Begin(k2, h1); err != nil || sig != nil {
		t.Fatalf("crashed claim, same payload: %+v %v", sig, err)
	}
	// ... but a different one is still refused.
	if _, err := g.Begin(k2, h2); !errors.Is(err, quorum.ErrConflict) {
		t.Fatalf("crashed claim, other payload: %v", err)
	}
}

func TestVoterWithSQLiteGuard(t *testing.T) {
	c := newQC(t)
	s, _ := open(t)
	v, err := quorum.NewVoter(2, c.sks[2], c.set, s.Guard())
	if err != nil {
		t.Fatal(err)
	}
	own := c.report(t, 2, 90010)
	pA := c.proposal(c.report(t, 1, 90000), own, c.report(t, 3, 89995))
	pB := c.proposal(c.report(t, 3, 89995), own, c.report(t, 4, 90005))

	sig, err := v.Handle(c.pol, &own, pA, c.now)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := v.Handle(c.pol, &own, pA, c.now); err != nil || again.S.Cmp(sig.S) != 0 {
		t.Fatalf("retry: %v", err)
	}
	if _, err := v.Handle(c.pol, &own, pB, c.now); !errors.Is(err, quorum.ErrConflict) {
		t.Fatalf("got %v, want ErrConflict", err)
	}
}

func TestReportsRoundTripAndEquivocation(t *testing.T) {
	c := newQC(t)
	s, _ := open(t)
	r1, r2 := c.report(t, 1, 90000), c.report(t, 2, 90010)

	if err := s.SaveReport(&r2, false); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveReport(&r1, true); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveReport(&r1, true); err != nil { // identical again: no-op
		t.Fatalf("identical resave: %v", err)
	}
	got, err := s.Reports(1, c.feed, c.round())
	if err != nil || len(got) != 2 || got[0].Operator != 1 || got[1].Operator != 2 {
		t.Fatalf("reports: %+v %v", got, err)
	}
	for i := range got {
		if err := got[i].Verify(c.set); err != nil { // signature survived the round trip
			t.Fatalf("report %d: %v", i, err)
		}
	}
	if _, err := s.Report(1, c.feed, c.round(), 5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing report: %v", err)
	}

	// operator 1 now claims a different value for the same round
	other := c.report(t, 1, 95000)
	if err := s.SaveReport(&other, false); !errors.Is(err, quorum.ErrConflict) {
		t.Fatalf("got %v, want ErrConflict", err)
	}
	kept, _ := s.Report(1, c.feed, c.round(), 1)
	if kept.Value.Cmp(usd(90000)) != 0 {
		t.Fatalf("first report must win, got %s", kept.Value)
	}
	ev, _ := s.Evidence(1, c.feed, c.round())
	if len(ev) != 1 || ev[0].Kind != "report" || ev[0].Operator != 1 {
		t.Fatalf("evidence: %+v", ev)
	}
}

func TestCertificateRoundTrip(t *testing.T) {
	c := newQC(t)
	s, _ := open(t)

	rs := map[uint8]quorum.Report{}
	for op, v := range map[uint8]int64{1: 90000, 2: 90010, 3: 89995} {
		rs[op] = c.report(t, op, v)
	}
	p := c.proposal(rs[1], rs[2], rs[3])
	att, err := quorum.Derive(c.set, c.pol, p, c.now)
	if err != nil {
		t.Fatal(err)
	}
	col, _ := quorum.NewCollector(c.set, att)
	var sigs []quorum.Signature
	for _, op := range []uint8{1, 2, 3} {
		own := rs[op]
		v, _ := quorum.NewVoter(op, c.sks[op], c.set, quorum.NewMemGuard())
		sig, err := v.Handle(c.pol, &own, p, c.now)
		if err != nil {
			t.Fatal(err)
		}
		sigs = append(sigs, *sig)
		col.Add(*sig)
	}
	cert, err := col.Certificate()
	if err != nil {
		t.Fatal(err)
	}

	if err := s.SaveCertificate(cert); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveCertificate(cert); err != nil { // idempotent
		t.Fatalf("resave: %v", err)
	}
	loaded, err := s.Certificate(1, c.feed, c.round())
	if err != nil {
		t.Fatal(err)
	}
	if err := quorum.VerifyCertificate(c.set, loaded); err != nil {
		t.Fatalf("loaded certificate does not verify: %v", err)
	}
	if len(loaded.Signatures) != 3 || loaded.Attestation.Value.Cmp(att.Value) != 0 {
		t.Fatalf("loaded: %+v", loaded)
	}
	latest, err := s.LatestCertificate(1, c.feed)
	if err != nil || latest.Attestation.RoundID != c.round() {
		t.Fatalf("latest: %+v %v", latest, err)
	}
	if _, err := s.Certificate(1, c.feed, c.round()+1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing cert: %v", err)
	}

	// a different payload for the same round is refused and recorded
	bad := *cert
	bad.Attestation.Value = usd(1)
	if err := s.SaveCertificate(&bad); !errors.Is(err, quorum.ErrConflict) {
		t.Fatalf("got %v, want ErrConflict", err)
	}
}

// Many concurrent proposals for one round with two different payloads: exactly one payload
// may ever be claimed.
func TestGuardConcurrentClaims(t *testing.T) {
	s, _ := open(t)
	g := s.Guard()
	k := quorum.GuardKey{SetID: 1, Feed: attest.FeedID("BTC/USD"), Round: 77}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		free     = map[byte]int{}
		conflict int
	)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tag := byte(1 + i%2)
			sig, err := g.Begin(k, [32]byte{tag})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case errors.Is(err, quorum.ErrConflict):
				conflict++
			case err == nil && sig == nil:
				free[tag]++
			default:
				t.Errorf("unexpected: %v %v", sig, err)
			}
		}(i)
	}
	wg.Wait()
	if len(free) != 1 {
		t.Fatalf("payloads allowed to proceed: %v (must be exactly one)", free)
	}
	if conflict != 20 {
		t.Fatalf("conflicts %d, want 20", conflict)
	}
}
