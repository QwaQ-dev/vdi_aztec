package quorum

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

type cluster struct {
	set *Set
	sks map[uint8]*big.Int
	pol Policy
	now time.Time
}

func newCluster(t *testing.T) *cluster {
	t.Helper()
	sks := map[uint8]*big.Int{}
	var ops []Operator
	for i := 1; i <= 5; i++ {
		sk := big.NewInt(int64(1000 + i))
		sks[uint8(i)] = sk
		ops = append(ops, Operator{ID: uint8(i), PK: attest.SchnorrPublicKey(sk), URL: fmt.Sprintf("http://op%d", i)})
	}
	set, err := NewSet(1, 3, ops)
	if err != nil {
		t.Fatal(err)
	}
	return &cluster{
		set: set, sks: sks,
		pol: Policy{
			Feed: "BTC/USD", Decimals: 8,
			TTL: 15 * time.Minute, Tick: 5 * time.Minute,
			MaxReportAge: 10 * time.Minute, MaxClockSkew: 30 * time.Second,
			MaxLocalDeviationBps: 50,
		},
		now: time.Unix(1_800_000_000, 0),
	}
}

func usd(n int64) *big.Int { return new(big.Int).Mul(big.NewInt(n), big.NewInt(100_000_000)) }

func (c *cluster) issued() uint64 { return uint64(c.now.Unix()) }
func (c *cluster) round() uint64  { return c.pol.RoundAt(c.issued()) }
func (c *cluster) nextSlot()      { c.now = c.now.Add(c.pol.Tick) }

func (c *cluster) report(t *testing.T, op uint8, val *big.Int) Report {
	t.Helper()
	r := Report{
		Operator: op, SetID: c.set.ID, Feed: attest.FeedID(c.pol.Feed), Round: c.round(),
		Value: val, Decimals: 8, ObservedAt: c.issued() - 10, SourceCount: 3, SpreadBps: 5,
	}
	if err := SignReport(c.sks[op], &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func (c *cluster) proposal(reports ...Report) *Proposal {
	return &Proposal{
		SetID: c.set.ID, Feed: attest.FeedID(c.pol.Feed), Round: c.round(),
		IssuedAt: c.issued(), Leader: c.pol.Leader(c.set, c.round()), Reports: reports,
	}
}

func (c *cluster) voter(t *testing.T, op uint8, g Guard) *Voter {
	t.Helper()
	v, err := NewVoter(op, c.sks[op], c.set, g)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

var defaultVals = map[uint8]int64{1: 90000, 2: 90010, 3: 89995, 4: 90005, 5: 90100}

// runRound drives one full round with the given online operators and returns the certificate.
func (c *cluster) runRound(t *testing.T, online []uint8) (*Certificate, error) {
	t.Helper()
	var reports []Report
	own := map[uint8]Report{}
	for _, op := range online {
		r := c.report(t, op, usd(defaultVals[op]))
		own[op] = r
		reports = append(reports, r)
	}
	p := c.proposal(reports...)

	var col *Collector
	for _, op := range online {
		o := own[op]
		sig, err := c.voter(t, op, NewMemGuard()).Handle(c.pol, &o, p, c.now)
		if err != nil {
			return nil, err
		}
		if col == nil {
			att, err := Derive(c.set, c.pol, p, c.now)
			if err != nil {
				return nil, err
			}
			if col, err = NewCollector(c.set, att); err != nil {
				return nil, err
			}
		}
		if err := col.Add(*sig); err != nil {
			return nil, err
		}
	}
	return col.Certificate()
}

func TestHappyPath(t *testing.T) {
	c := newCluster(t)
	cert, err := c.runRound(t, []uint8{1, 2, 3, 4, 5})
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}
	a := cert.Attestation
	if a.Value.Cmp(usd(90005)) != 0 {
		t.Fatalf("value %s, want median 90005", a.Value)
	}
	if a.SourceCount != 5 || a.RoundID != c.round() || a.OperatorSetID != 1 {
		t.Fatalf("bad attestation %+v", a)
	}
	if a.ObservedAt != c.issued()-10 || a.ValidUntil != c.issued()+900 {
		t.Fatalf("bad times %+v", a)
	}
	// (90100-89995)/90005 = 0.1166% -> 11 bps (floor)
	if a.SpreadBps != 11 {
		t.Fatalf("spread_bps %d, want 11", a.SpreadBps)
	}
}

func TestDeriveIsOrderIndependent(t *testing.T) {
	c := newCluster(t)
	var rs []Report
	for op := uint8(1); op <= 5; op++ {
		rs = append(rs, c.report(t, op, usd(defaultVals[op])))
	}
	a1, err := Derive(c.set, c.pol, c.proposal(rs...), c.now)
	if err != nil {
		t.Fatal(err)
	}
	rev := []Report{rs[4], rs[2], rs[0], rs[3], rs[1]}
	a2, err := Derive(c.set, c.pol, c.proposal(rev...), c.now)
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := a1.Encode()
	b2, _ := a2.Encode()
	if string(b1) != string(b2) {
		t.Fatal("payload depends on report order")
	}
}

func TestEvenMedianFloors(t *testing.T) {
	c := newCluster(t)
	p := c.proposal(
		c.report(t, 1, big.NewInt(100)), c.report(t, 2, big.NewInt(101)),
		c.report(t, 3, big.NewInt(104)), c.report(t, 4, big.NewInt(200)),
	)
	a, err := Derive(c.set, c.pol, p, c.now)
	if err != nil {
		t.Fatal(err)
	}
	if a.Value.Int64() != 102 { // floor((101+104)/2)
		t.Fatalf("got %s", a.Value)
	}
}

func TestDeriveRejects(t *testing.T) {
	c := newCluster(t)
	good := func() []Report {
		return []Report{c.report(t, 1, usd(90000)), c.report(t, 2, usd(90010)), c.report(t, 3, usd(89995))}
	}

	cases := []struct {
		name string
		mut  func(p *Proposal)
		want error
	}{
		{"wrong leader", func(p *Proposal) { p.Leader = p.Leader%5 + 1 }, ErrWrongLeader},
		{"wrong set", func(p *Proposal) { p.SetID = 2 }, ErrWrongSet},
		{"wrong feed", func(p *Proposal) { p.Feed = attest.FeedID("ETH/USD") }, ErrWrongFeed},
		{"round != issued_at/tick", func(p *Proposal) { p.Round++ }, ErrWrongRound},
		{"stale issued_at", func(p *Proposal) {
			p.IssuedAt -= 3600
			p.Round = c.pol.RoundAt(p.IssuedAt)
			p.Leader = c.pol.Leader(c.set, p.Round)
		}, ErrStale},
		{"future issued_at", func(p *Proposal) {
			p.IssuedAt += 3600
			p.Round = c.pol.RoundAt(p.IssuedAt)
			p.Leader = c.pol.Leader(c.set, p.Round)
		}, ErrStale},
		{"two reports < threshold", func(p *Proposal) { p.Reports = p.Reports[:2] }, ErrNotEnoughReports},
		{"duplicate operator", func(p *Proposal) { p.Reports[2] = p.Reports[0] }, ErrDuplicateOperator},
		{"tampered value", func(p *Proposal) { p.Reports[1].Value = usd(1) }, ErrBadSignature},
		{"report for another round", func(p *Proposal) { p.Reports[0].Round-- }, ErrWrongRound},
		{"unknown operator", func(p *Proposal) {
			r := p.Reports[0]
			r.Operator = 9
			p.Reports[0] = r
		}, ErrUnknownOperator},
		{"stale observation", func(p *Proposal) {
			r := p.Reports[0]
			r.ObservedAt = c.issued() - 3600
			if err := SignReport(c.sks[1], &r); err != nil {
				t.Fatal(err)
			}
			p.Reports[0] = r
		}, ErrStale},
		{"report signed by someone else", func(p *Proposal) {
			r := p.Reports[0]
			if err := SignReport(c.sks[4], &r); err != nil { // op 4's key, claims op 1
				t.Fatal(err)
			}
			p.Reports[0] = r
		}, ErrBadSignature},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := c.proposal(good()...)
			tc.mut(p)
			_, err := Derive(c.set, c.pol, p, c.now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestFollowerChecksOwnObservation(t *testing.T) {
	c := newCluster(t)
	r1, r2, r3 := c.report(t, 1, usd(90000)), c.report(t, 2, usd(90010)), c.report(t, 3, usd(89995))
	p := c.proposal(r1, r2, r3)

	// op 4: own value 1% above the median (limit is 0.5%) -> refuses
	far := c.report(t, 4, usd(91000))
	if _, err := c.voter(t, 4, NewMemGuard()).Handle(c.pol, &far, p, c.now); !errors.Is(err, ErrDeviation) {
		t.Fatalf("got %v, want ErrDeviation", err)
	}
	// op 4: no local observation -> refuses
	if _, err := c.voter(t, 4, NewMemGuard()).Handle(c.pol, nil, p, c.now); !errors.Is(err, ErrNoLocalObservation) {
		t.Fatalf("got %v, want ErrNoLocalObservation", err)
	}
	// op 4: someone else's report passed as own -> refuses
	if _, err := c.voter(t, 4, NewMemGuard()).Handle(c.pol, &r1, p, c.now); !errors.Is(err, ErrNoLocalObservation) {
		t.Fatalf("got %v, want ErrNoLocalObservation", err)
	}
	// op 4: close enough -> signs
	near := c.report(t, 4, usd(90005))
	if _, err := c.voter(t, 4, NewMemGuard()).Handle(c.pol, &near, p, c.now); err != nil {
		t.Fatal(err)
	}
}

func TestGuardOneSignaturePerRound(t *testing.T) {
	c := newCluster(t)
	g := NewMemGuard()
	v := c.voter(t, 2, g)

	own := c.report(t, 2, usd(90010))
	pA := c.proposal(c.report(t, 1, usd(90000)), own, c.report(t, 3, usd(89995)))
	sig1, err := v.Handle(c.pol, &own, pA, c.now)
	if err != nil {
		t.Fatal(err)
	}
	// same proposal again (retry): same signature back, no conflict
	sig2, err := v.Handle(c.pol, &own, pA, c.now)
	if err != nil {
		t.Fatal(err)
	}
	if sig1.S.Cmp(sig2.S) != 0 || sig1.E.Cmp(sig2.E) != 0 {
		t.Fatal("retry returned a different signature")
	}
	// different report subset -> different payload for the same round -> refused
	pB := c.proposal(c.report(t, 3, usd(89995)), own, c.report(t, 4, usd(90005)))
	if _, err := v.Handle(c.pol, &own, pB, c.now); !errors.Is(err, ErrConflict) {
		t.Fatalf("got %v, want ErrConflict", err)
	}
}

func TestCollectorAndCertificate(t *testing.T) {
	c := newCluster(t)
	var reports []Report
	for _, op := range []uint8{1, 2, 3} {
		reports = append(reports, c.report(t, op, usd(defaultVals[op])))
	}
	p := c.proposal(reports...)
	att, err := Derive(c.set, c.pol, p, c.now)
	if err != nil {
		t.Fatal(err)
	}
	col, _ := NewCollector(c.set, att)

	sigOf := func(op uint8) Signature {
		o := reports[op-1]
		s, err := c.voter(t, op, NewMemGuard()).Handle(c.pol, &o, p, c.now)
		if err != nil {
			t.Fatal(err)
		}
		return *s
	}
	s1, s2, s3 := sigOf(1), sigOf(2), sigOf(3)

	if err := col.Add(s1); err != nil {
		t.Fatal(err)
	}
	if err := col.Add(s1); !errors.Is(err, ErrDuplicateSignature) {
		t.Fatalf("dup: %v", err)
	}
	if col.Count() != 1 {
		t.Fatalf("duplicate was counted: %d", col.Count())
	}
	forged := s2
	forged.Operator = 5 // op 2's signature claimed as op 5
	if err := col.Add(forged); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("forged: %v", err)
	}
	if err := col.Add(Signature{Operator: 9, S: s2.S, E: s2.E}); !errors.Is(err, ErrUnknownOperator) {
		t.Fatalf("unknown: %v", err)
	}
	if err := col.Add(s2); err != nil {
		t.Fatal(err)
	}
	if _, err := col.Certificate(); !errors.Is(err, ErrBelowThreshold) {
		t.Fatalf("2 of 3 must not certify: %v", err)
	}
	if err := col.Add(s3); err != nil {
		t.Fatal(err)
	}
	cert, err := col.Certificate()
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}

	// a verifier must not trust a padded/duplicated cert
	dup := *cert
	dup.Signatures = []Signature{s1, s1, s1}
	if err := VerifyCertificate(c.set, &dup); !errors.Is(err, ErrDuplicateSignature) {
		t.Fatalf("dup cert: %v", err)
	}
	// signatures over a different payload do not verify
	other := *cert
	other.Attestation.Value = usd(1)
	if err := VerifyCertificate(c.set, &other); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("tampered cert: %v", err)
	}
	short := *cert
	short.Signatures = cert.Signatures[:2]
	if err := VerifyCertificate(c.set, &short); !errors.Is(err, ErrBelowThreshold) {
		t.Fatalf("short cert: %v", err)
	}
}

// 3-of-5: two operators down is fine, but only a slot whose leader is online can succeed.
// With 3 online, at most 2 consecutive slots are lost before an online leader comes up.
func TestTwoOperatorsDownFailoverBySlot(t *testing.T) {
	c := newCluster(t)
	online := []uint8{1, 2, 3}
	isOnline := func(id uint8) bool {
		for _, o := range online {
			if o == id {
				return true
			}
		}
		return false
	}
	skipped := 0
	for !isOnline(c.pol.Leader(c.set, c.round())) {
		c.nextSlot()
		skipped++
		if skipped > 2 {
			t.Fatalf("more than 2 consecutive slots with an offline leader")
		}
	}
	cert, err := c.runRound(t, online)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}
	t.Logf("skipped slots before an online leader: %d", skipped)
}

func TestThreeDownCannotCertify(t *testing.T) {
	c := newCluster(t)
	for !(c.pol.Leader(c.set, c.round()) <= 2) {
		c.nextSlot()
	}
	if _, err := c.runRound(t, []uint8{1, 2}); !errors.Is(err, ErrNotEnoughReports) {
		t.Fatalf("got %v, want ErrNotEnoughReports", err)
	}
}

// Honest operators + an equivocating leader: the second proposal cannot gather a quorum,
// because the overlapping operator refuses to sign twice.
func TestEquivocatingLeaderHonestOperators(t *testing.T) {
	c := newCluster(t)
	r := map[uint8]Report{}
	for op := uint8(1); op <= 5; op++ {
		r[op] = c.report(t, op, usd(defaultVals[op]))
	}
	pA := c.proposal(r[1], r[2], r[3])
	pB := c.proposal(r[3], r[4], r[5])
	attA, _ := Derive(c.set, c.pol, pA, c.now)
	attB, _ := Derive(c.set, c.pol, pB, c.now)
	colA, _ := NewCollector(c.set, attA)
	colB, _ := NewCollector(c.set, attB)

	guards := map[uint8]Guard{}
	for op := uint8(1); op <= 5; op++ {
		guards[op] = NewMemGuard()
	}
	vote := func(op uint8, p *Proposal, col *Collector) {
		own := r[op]
		sig, err := c.voter(t, op, guards[op]).Handle(c.pol, &own, p, c.now)
		if err != nil {
			if !errors.Is(err, ErrConflict) {
				t.Fatalf("op %d: %v", op, err)
			}
			return
		}
		if err := col.Add(*sig); err != nil {
			t.Fatal(err)
		}
	}
	for _, op := range []uint8{1, 2, 3} {
		vote(op, pA, colA)
	}
	for _, op := range []uint8{3, 4, 5} { // op 3 already signed A
		vote(op, pB, colB)
	}
	if !colA.Reached() {
		t.Fatal("A should reach 3")
	}
	if colB.Reached() {
		t.Fatalf("B reached quorum with only %d sigs: safety broken", colB.Count())
	}
}

// Documents the known limitation of 3-of-5: ONE Byzantine operator (here op 3, with a
// guard that lets it sign both) lets two conflicting certificates exist for one round.
// With 4-of-5 this needs two Byzantine operators. If this test ever starts failing,
// something changed in the safety model - revisit the spec.
func TestKnownLimitation_OneByzantineBreaksSafety3of5(t *testing.T) {
	c := newCluster(t)
	r := map[uint8]Report{}
	for op := uint8(1); op <= 5; op++ {
		r[op] = c.report(t, op, usd(defaultVals[op]))
	}
	pA := c.proposal(r[1], r[2], r[3])
	pB := c.proposal(r[3], r[4], r[5])
	attA, _ := Derive(c.set, c.pol, pA, c.now)
	attB, _ := Derive(c.set, c.pol, pB, c.now)
	colA, _ := NewCollector(c.set, attA)
	colB, _ := NewCollector(c.set, attB)

	sign := func(op uint8, g Guard, p *Proposal, col *Collector) {
		own := r[op]
		sig, err := c.voter(t, op, g).Handle(c.pol, &own, p, c.now)
		if err != nil {
			t.Fatal(err)
		}
		if err := col.Add(*sig); err != nil {
			t.Fatal(err)
		}
	}
	sign(1, NewMemGuard(), pA, colA)
	sign(2, NewMemGuard(), pA, colA)
	sign(4, NewMemGuard(), pB, colB)
	sign(5, NewMemGuard(), pB, colB)
	// Byzantine op 3: fresh guard per proposal, signs both
	sign(3, NewMemGuard(), pA, colA)
	sign(3, NewMemGuard(), pB, colB)

	certA, errA := colA.Certificate()
	certB, errB := colB.Certificate()
	if errA != nil || errB != nil {
		t.Fatalf("expected two certificates, got %v / %v", errA, errB)
	}
	if VerifyCertificate(c.set, certA) != nil || VerifyCertificate(c.set, certB) != nil {
		t.Fatal("both conflicting certificates should verify")
	}
}

func TestSetValidation(t *testing.T) {
	pk := attest.SchnorrPublicKey(big.NewInt(7))
	ok := Operator{ID: 1, PK: pk}
	for name, tc := range map[string]struct {
		th  int
		ops []Operator
	}{
		"empty":         {1, nil},
		"threshold 0":   {0, []Operator{ok}},
		"threshold > n": {2, []Operator{ok}},
		"id 0":          {1, []Operator{{ID: 0, PK: pk}}},
		"duplicate id":  {1, []Operator{ok, ok}},
		"off-curve key": {1, []Operator{{ID: 1, PK: attest.Point{X: big.NewInt(1), Y: big.NewInt(1)}}}},
		"infinity key":  {1, []Operator{{ID: 1, PK: attest.Point{Inf: true}}}},
	} {
		if _, err := NewSet(1, tc.th, tc.ops); !errors.Is(err, ErrBadSet) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestLeaderRotation(t *testing.T) {
	c := newCluster(t)
	seen := map[uint8]bool{}
	for r := uint64(0); r < 5; r++ {
		seen[c.pol.Leader(c.set, 6_000_000+r)] = true
	}
	if len(seen) != 5 {
		t.Fatalf("round-robin did not cover all operators: %v", seen)
	}
}

func TestVoterKeyMustMatchSet(t *testing.T) {
	c := newCluster(t)
	if _, err := NewVoter(2, c.sks[3], c.set, NewMemGuard()); !errors.Is(err, ErrBadSet) {
		t.Fatalf("got %v", err)
	}
}

// Different feeds must not all be led by the same operator in the same slot.
func TestLeaderDiffersPerFeed(t *testing.T) {
	c := newCluster(t)
	seen := map[uint8]bool{}
	for _, f := range []string{"BTC/USD", "ETH/USD", "SOL/USD", "AAPL/USD", "EUR/USD", "TSLA/USD", "XRP/USD", "BNB/USD"} {
		p := c.pol
		p.Feed = f
		seen[p.Leader(c.set, c.round())] = true
		if p.Leader(c.set, c.round()) != p.Leader(c.set, c.round()) {
			t.Fatal("leader is not deterministic")
		}
	}
	if len(seen) < 3 {
		t.Fatalf("leaders for 8 feeds are not spread out: %v", seen)
	}
}

func benchProposal(b *testing.B) (*cluster, *Proposal) {
	t := &testing.T{}
	c := newCluster(t)
	var rs []Report
	for op := uint8(1); op <= 5; op++ {
		rs = append(rs, c.report(t, op, usd(defaultVals[op])))
	}
	return c, c.proposal(rs...)
}

// What a follower pays per proposal: verify 5 report signatures and derive the payload.
func BenchmarkDerive5Reports(b *testing.B) {
	c, p := benchProposal(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Derive(c.set, c.pol, p, c.now); err != nil {
			b.Fatal(err)
		}
	}
}

// What a consumer pays per attestation: verify 3 independent signatures.
func BenchmarkVerifyCertificate3(b *testing.B) {
	t := &testing.T{}
	c := newCluster(t)
	cert, err := c.runRound(t, []uint8{1, 2, 3})
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := VerifyCertificate(c.set, cert); err != nil {
			b.Fatal(err)
		}
	}
}

func TestSetRejectsSharedPublicKeys(t *testing.T) {
	pk := attest.SchnorrPublicKey(big.NewInt(7))
	other := attest.SchnorrPublicKey(big.NewInt(8))
	if _, err := NewSet(1, 1, []Operator{{ID: 1, PK: pk}, {ID: 2, PK: pk}}); !errors.Is(err, ErrBadSet) {
		t.Fatalf("shared key accepted: %v", err)
	}
	if _, err := NewSet(1, 1, []Operator{{ID: 1, PK: pk}, {ID: 2, PK: other}}); err != nil {
		t.Fatal(err)
	}
}

func TestNoirCapsuleLayout(t *testing.T) {
	c := newCluster(t)
	cert, err := c.runRound(t, []uint8{1, 2, 3, 4, 5}) // five signatures; the circuit takes three
	if err != nil {
		t.Fatal(err)
	}
	if len(cert.Signatures) < 3 {
		t.Fatal("need signatures")
	}
	f, err := CapsuleFields(c.set, cert)
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != CapsuleLen || CapsuleLen != 132 {
		t.Fatalf("capsule has %d fields", len(f))
	}
	payload, _ := cert.Attestation.Encode()
	for i, b := range payload {
		if f[i].Int64() != int64(b) {
			t.Fatalf("payload byte %d", i)
		}
	}
	ops := c.set.Operators()
	for i, o := range ops {
		if f[107+i].Cmp(o.PK.X) != 0 || f[112+i].Cmp(o.PK.Y) != 0 {
			t.Fatalf("operator %d key at the wrong position", i)
		}
	}
	// signer indices strictly increasing and in range, and every signature recomposes and verifies
	d, _ := attest.Digest(payload)
	prev := int64(-1)
	for k := 0; k < 3; k++ {
		idx := f[117+k].Int64()
		if idx <= prev || idx >= 5 {
			t.Fatalf("indices not strictly increasing: %d after %d", idx, prev)
		}
		prev = idx
		s := new(big.Int).Add(f[120+k], new(big.Int).Lsh(f[123+k], 128))
		e := new(big.Int).Add(f[126+k], new(big.Int).Lsh(f[129+k], 128))
		if !attest.SchnorrVerify(ops[idx].PK, s, e, d) {
			t.Fatalf("signature %d does not verify after the limb round trip", k)
		}
	}
}

func TestNoirRejectsOtherShapes(t *testing.T) {
	c := newCluster(t)
	sk := big.NewInt(5000)
	var ops []Operator
	for id := uint8(1); id <= 4; id++ {
		ops = append(ops, Operator{ID: id, PK: attest.SchnorrPublicKey(new(big.Int).Add(sk, big.NewInt(int64(id))))})
	}
	four, err := NewSet(1, 3, ops)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := four.Commitment(); !errors.Is(err, ErrBadSet) {
		t.Fatalf("4-operator set accepted: %v", err)
	}
	four4, _ := NewSet(1, 4, c.set.Operators())
	if err := four4.NoirCompatible(); !errors.Is(err, ErrBadSet) {
		t.Fatalf("4-of-5 accepted by the 3-of-5 circuit: %v", err)
	}
}

func TestCommitmentBindsIDKeysAndOrder(t *testing.T) {
	c := newCluster(t)
	base, err := c.set.Commitment()
	if err != nil {
		t.Fatal(err)
	}
	ops := c.set.Operators()
	other, _ := NewSet(c.set.ID+1, 3, ops)
	if o, _ := other.Commitment(); o.Cmp(base) == 0 {
		t.Fatal("commitment does not depend on the set id")
	}
	swapped := append([]Operator(nil), ops...)
	swapped[0].PK, swapped[1].PK = swapped[1].PK, swapped[0].PK
	sw, _ := NewSet(c.set.ID, 3, swapped)
	if o, _ := sw.Commitment(); o.Cmp(base) == 0 {
		t.Fatal("commitment does not depend on key order")
	}
}

// The values below were produced by this code and then CONFIRMED by the Noir verifier
// (vdi_verifier::quorum tests, `go run ./cmd/genquorum`). If this test fails, Go's idea of
// the commitment or the digest changed and the on-chain circuit would no longer accept
// Go-signed attestations.
func TestCommitmentPinnedAgainstNoir(t *testing.T) {
	var ops []Operator
	for id := 1; id <= 5; id++ {
		sum := sha256.Sum256([]byte(fmt.Sprintf("VDI-TEST-OPERATOR-KEY-%d", id)))
		k := new(big.Int).SetBytes(sum[:])
		k.Mod(k, new(big.Int).Sub(attest.GrumpkinOrder, big.NewInt(1)))
		k.Add(k, big.NewInt(1))
		ops = append(ops, Operator{ID: uint8(id), PK: attest.SchnorrPublicKey(k)})
	}
	set, err := NewSet(100, 3, ops)
	if err != nil {
		t.Fatal(err)
	}
	got, err := set.Commitment()
	if err != nil {
		t.Fatal(err)
	}
	const want = "0x246b12e4c1b30f22e1ad8eba3adc8d39e72b2f03b7aff684876fc7a95693b34b"
	if fmt.Sprintf("0x%064x", got) != want {
		t.Fatalf("commitment %064x, Noir confirmed %s", got, want)
	}
}
