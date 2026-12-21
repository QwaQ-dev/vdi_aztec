package node

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
	"github.com/QwaQ-dev/vdi_aztec/pkg/vdiclient"
)

const feedName = "BTC/USD"

func usd(n int64) *big.Int { return new(big.Int).Mul(big.NewInt(n), big.NewInt(100_000_000)) }

type fakeClock struct {
	v    atomic.Int64
	real bool // use the wall clock (scheduler tests)
}

func (c *fakeClock) now() time.Time { return time.Unix(c.unix(), 0) }

func (c *fakeClock) unix() int64 {
	if c.real {
		return time.Now().Unix()
	}
	return c.v.Load()
}

// how old the fake observation is relative to "now"
func (c *fakeClock) lag() int64 {
	if c.real {
		return 1
	}
	return 10
}

type fakeSource struct {
	clk   *fakeClock
	value atomic.Int64
	fail  atomic.Bool
}

func (s *fakeSource) Observe(_ context.Context, _ string) (Observation, error) {
	if s.fail.Load() {
		return Observation{}, errors.New("provider down")
	}
	return Observation{
		Value: usd(s.value.Load()), Decimals: 8, ObservedAt: uint64(s.clk.unix() - s.clk.lag()),
		SourceCount: 3, SpreadBps: 5,
	}, nil
}

// fwd lets a test take a node's HTTP server "down" (connection dropped) or slow it down.
type fwd struct {
	inner http.Handler
	down  atomic.Bool
	delay atomic.Int64 // ms
	failN atomic.Int32 // answer the next N propose requests with 503
}

func (f *fwd) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if f.down.Load() {
		if hj, ok := w.(http.Hijacker); ok {
			if conn, _, err := hj.Hijack(); err == nil {
				conn.Close()
			}
		}
		return
	}
	if strings.HasPrefix(r.URL.Path, "/p2p/propose") && f.failN.Load() > 0 {
		f.failN.Add(-1)
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if d := f.delay.Load(); d > 0 {
		io.Copy(io.Discard, r.Body) // without this Go does not notice the client hanging up
		select {
		case <-time.After(time.Duration(d) * time.Millisecond):
		case <-r.Context().Done():
			return
		}
	}
	f.inner.ServeHTTP(w, r)
}

type tc struct {
	t      *testing.T
	clk    *fakeClock
	set    *quorum.Set
	pol    quorum.Policy
	pols   []quorum.Policy
	sks    map[uint8]*big.Int
	nodes  map[uint8]*Node
	srcs   map[uint8]*fakeSource
	fwds   map[uint8]*fwd
	srvs   map[uint8]*httptest.Server
	stores map[uint8]*store.Store
}

var vals = map[uint8]int64{1: 90000, 2: 90010, 3: 89995, 4: 90005, 5: 90100}

func newTC(t *testing.T) *tc { return newTCWith(t, false, []string{feedName}, 5*time.Minute) }

func newTCWith(t *testing.T, real bool, feeds []string, tick time.Duration) *tc {
	t.Helper()
	c := &tc{
		t: t, clk: &fakeClock{real: real}, sks: map[uint8]*big.Int{}, nodes: map[uint8]*Node{},
		srcs: map[uint8]*fakeSource{}, fwds: map[uint8]*fwd{}, srvs: map[uint8]*httptest.Server{},
		stores: map[uint8]*store.Store{},
	}
	c.clk.v.Store(1_800_000_000)
	for _, f := range feeds {
		c.pols = append(c.pols, quorum.Policy{
			Feed: f, Decimals: 8, TTL: 4 * tick, Tick: tick,
			MaxReportAge: 2 * tick, MaxClockSkew: 30 * time.Second, MaxLocalDeviationBps: 50,
		})
	}
	c.pol = c.pols[0]

	var ops []quorum.Operator
	for id := uint8(1); id <= 5; id++ {
		sk := big.NewInt(3000 + int64(id))
		c.sks[id] = sk
		f := &fwd{}
		c.fwds[id] = f
		srv := httptest.NewServer(f)
		t.Cleanup(srv.Close)
		c.srvs[id] = srv
		ops = append(ops, quorum.Operator{ID: id, PK: attest.SchnorrPublicKey(sk), URL: srv.URL})
	}
	set, err := quorum.NewSet(1, 3, ops)
	if err != nil {
		t.Fatal(err)
	}
	c.set = set

	clock := c.clk.now
	if real {
		clock = nil // the node's default: time.Now
	}
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	for id := uint8(1); id <= 5; id++ {
		st, err := store.Open(filepath.Join(t.TempDir(), fmt.Sprintf("n%d.db", id)))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		c.stores[id] = st
		src := &fakeSource{clk: c.clk}
		src.value.Store(vals[id])
		c.srcs[id] = src
		n, err := New(Config{
			ID: id, SecretKey: c.sks[id], Set: set, Store: st, Source: src, Policies: c.pols,
			Clock: clock, Log: quiet, ObserveTimeout: 5 * time.Second, VoteTimeout: 5 * time.Second,
			ReportGrace: 50 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		c.nodes[id] = n
		c.fwds[id].inner = n.FullHandler()
	}
	return c
}

func (c *tc) round() uint64 { return c.pol.RoundAt(uint64(c.clk.v.Load())) }
func (c *tc) leader() uint8 { return c.pol.Leader(c.set, c.round()) }
func (c *tc) nextSlot()     { c.clk.v.Add(int64(c.pol.Tick / time.Second)) }
func (c *tc) down(ids ...uint8) {
	for _, id := range ids {
		c.fwds[id].down.Store(true)
	}
}

func (c *tc) others(except ...uint8) []uint8 {
	var out []uint8
outer:
	for id := uint8(1); id <= 5; id++ {
		for _, e := range except {
			if id == e {
				continue outer
			}
		}
		out = append(out, id)
	}
	return out
}

func (c *tc) run(ctx context.Context) (*quorum.Certificate, error) {
	return c.nodes[c.leader()].RunRound(ctx, feedName, c.round())
}

func (c *tc) post(from, to uint8, path, typ string, body any) (int, apiError) {
	c.t.Helper()
	payload, err := c.nodes[from].seal(typ, body)
	if err != nil {
		c.t.Fatal(err)
	}
	return c.postRaw(to, path, payload)
}

func (c *tc) postRaw(to uint8, path string, payload []byte) (int, apiError) {
	c.t.Helper()
	resp, err := http.Post(c.srvs[to].URL+path, "application/json", bytes.NewReader(payload))
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	var ae apiError
	data, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(data, &ae)
	return resp.StatusCode, ae
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

func signers(c *quorum.Certificate) map[uint8]bool {
	m := map[uint8]bool{}
	for _, s := range c.Signatures {
		m[s.Operator] = true
	}
	return m
}

func TestHappyPathAndCertificateBroadcast(t *testing.T) {
	c := newTC(t)
	cert, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := quorum.VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}
	if cert.Attestation.Value.Cmp(usd(90005)) != 0 || cert.Attestation.SourceCount < 3 {
		t.Fatalf("attestation: %+v", cert.Attestation)
	}
	if len(cert.Signatures) < 3 {
		t.Fatalf("signatures: %d", len(cert.Signatures))
	}
	feed := attest.FeedID(feedName)
	for _, id := range c.others(c.leader()) {
		id := id
		waitFor(t, fmt.Sprintf("certificate on node %d", id), func() bool {
			got, err := c.stores[id].Certificate(1, feed, c.round())
			return err == nil && quorum.VerifyCertificate(c.set, got) == nil
		})
	}
}

func TestRoundIsIdempotent(t *testing.T) {
	c := newTC(t)
	a, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if a.Attestation.Value.Cmp(b.Attestation.Value) != 0 || len(a.Signatures) != len(b.Signatures) {
		t.Fatal("second run produced a different certificate")
	}
}

func TestNonLeaderCannotRun(t *testing.T) {
	c := newTC(t)
	other := c.others(c.leader())[0]
	if _, err := c.nodes[other].RunRound(context.Background(), feedName, c.round()); !errors.Is(err, ErrNotLeader) {
		t.Fatalf("got %v", err)
	}
}

func TestTwoNodesDownStillCertifies(t *testing.T) {
	c := newTC(t)
	l := c.leader()
	dead := c.others(l)[:2]
	c.down(dead...)
	cert, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := quorum.VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}
	for _, d := range dead {
		if signers(cert)[d] {
			t.Fatalf("node %d was down but signed", d)
		}
	}
}

func TestThreeNodesDownNoQuorum(t *testing.T) {
	c := newTC(t)
	c.down(c.others(c.leader())[:3]...)
	if _, err := c.run(context.Background()); !errors.Is(err, quorum.ErrNotEnoughReports) {
		t.Fatalf("got %v", err)
	}
}

// With two operators down, the leader of some slots is offline. Those slots are lost, and
// the next online leader finishes its own slot: failover is nothing but the next slot.
func TestOfflineLeaderSlotIsSkipped(t *testing.T) {
	c := newTC(t)
	c.down(1, 2)
	for c.leader() != 1 && c.leader() != 2 { // start at a slot whose leader is offline
		c.nextSlot()
	}
	skipped := 0
	for c.leader() == 1 || c.leader() == 2 {
		// the offline leader produces nothing; nobody else may run the round in its place
		other := c.others(c.leader())[0]
		if _, err := c.nodes[other].RunRound(context.Background(), feedName, c.round()); !errors.Is(err, ErrNotLeader) {
			t.Fatalf("got %v", err)
		}
		c.nextSlot()
		skipped++
		if skipped > 2 {
			t.Fatal("more than 2 consecutive slots with an offline leader")
		}
	}
	cert, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := quorum.VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}
	if skipped == 0 {
		t.Fatal("test did not exercise an offline leader")
	}
	t.Logf("skipped slots: %d", skipped)
}

func TestSlowNodeDoesNotBlockTheRound(t *testing.T) {
	c := newTC(t)
	for _, n := range c.nodes {
		n.observeTimeout = 10 * time.Second
	}
	slow := c.others(c.leader())[0]
	c.fwds[slow].delay.Store(30_000)
	start := time.Now()
	cert, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 6*time.Second {
		t.Fatalf("round waited for the slow node: %v", d)
	}
	if signers(cert)[slow] {
		t.Fatal("slow node should not be in the certificate")
	}
}

func TestProviderFailureOnOneNode(t *testing.T) {
	c := newTC(t)
	l := c.leader()
	rest := c.others(l)
	c.srcs[rest[0]].fail.Store(true)
	c.down(rest[1])
	cert, err := c.run(context.Background()) // exactly 3 operators left: leader + 2
	if err != nil {
		t.Fatal(err)
	}
	if len(cert.Signatures) != 3 {
		t.Fatalf("signatures: %d", len(cert.Signatures))
	}
}

func TestFollowerRefusesFarValue(t *testing.T) {
	c := newTC(t)
	for c.leader() == 5 {
		c.nextSlot()
	}
	c.srcs[5].value.Store(95000) // ~5% away from everybody else
	cert, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if signers(cert)[5] {
		t.Fatal("node 5 signed a value 5% away from its own observation")
	}
	if err := quorum.VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}
}

func TestAuthRejections(t *testing.T) {
	c := newTC(t)
	l := c.leader()
	o := c.others(l)
	target, stranger := o[0], o[1]
	req := observeReq{Feed: hex32(attest.FeedID(feedName)), Round: c.round()}

	// a real operator that is NOT the leader of this round
	if st, e := c.post(stranger, target, "/p2p/observe", "observe", req); st != http.StatusForbidden || e.Code != "wrong_leader" {
		t.Fatalf("non-leader observe: %d %+v", st, e)
	}
	// the actual leader is accepted
	if st, e := c.post(l, target, "/p2p/observe", "observe", req); st != http.StatusOK {
		t.Fatalf("leader observe: %d %+v", st, e)
	}

	valid, err := c.nodes[l].seal("observe", req)
	if err != nil {
		t.Fatal(err)
	}
	var env Envelope
	if err := json.Unmarshal(valid, &env); err != nil {
		t.Fatal(err)
	}
	repost := func(mut func(*Envelope)) (int, apiError) {
		e := env
		mut(&e)
		b, _ := json.Marshal(e)
		return c.postRaw(target, "/p2p/observe", b)
	}
	if st, e := repost(func(e *Envelope) { e.Body = append([]byte(nil), e.Body...); e.Body[len(e.Body)-2] ^= 1 }); st != 401 || e.Code != "bad_signature" {
		t.Fatalf("tampered body: %d %+v", st, e)
	}
	if st, e := repost(func(e *Envelope) { e.From = 9 }); st != 401 || e.Code != "unknown_operator" {
		t.Fatalf("unknown sender: %d %+v", st, e)
	}
	if st, e := repost(func(e *Envelope) { e.From = stranger }); st != 401 || e.Code != "bad_signature" {
		t.Fatalf("impersonation: %d %+v", st, e)
	}
	if st, e := repost(func(e *Envelope) { e.SetID = 2 }); st != 401 || e.Code != "wrong_set" {
		t.Fatalf("wrong set: %d %+v", st, e)
	}
	if st, e := repost(func(e *Envelope) { e.Type = "propose" }); st != 400 || e.Code != "bad_type" {
		t.Fatalf("wrong type: %d %+v", st, e)
	}
	c.clk.v.Add(600) // the same message, ten minutes later
	if st, e := c.postRaw(target, "/p2p/observe", valid); st != 401 || e.Code != "stale_message" {
		t.Fatalf("replay: %d %+v", st, e)
	}
}

// A malicious leader gives one follower two different proposals for the same round.
// Over real HTTP, the second is refused and recorded.
func TestEquivocatingLeaderOverHTTP(t *testing.T) {
	c := newTC(t)
	l := c.leader()
	f := c.others(l)

	get := func(op uint8) quorum.Report {
		req := observeReq{Feed: hex32(attest.FeedID(feedName)), Round: c.round()}
		payload, _ := c.nodes[l].seal("observe", req)
		resp, err := http.Post(c.srvs[op].URL+"/p2p/observe", "application/json", bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var w wireReport
		if err := json.NewDecoder(resp.Body).Decode(&w); err != nil {
			t.Fatal(err)
		}
		r, err := w.toReport()
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := map[uint8]quorum.Report{}
	for _, op := range f {
		r[op] = get(op)
	}
	mk := func(ops ...uint8) wireProposal {
		p := &quorum.Proposal{
			SetID: 1, Feed: attest.FeedID(feedName), Round: c.round(), IssuedAt: uint64(c.clk.v.Load()), Leader: l,
		}
		for _, op := range ops {
			p.Reports = append(p.Reports, r[op])
		}
		return toWireProposal(p)
	}
	A, B := mk(f[0], f[1], f[2]), mk(f[1], f[2], f[3])

	if st, e := c.post(l, f[1], "/p2p/propose", "propose", A); st != http.StatusOK {
		t.Fatalf("A: %d %+v", st, e)
	}
	if st, e := c.post(l, f[1], "/p2p/propose", "propose", A); st != http.StatusOK { // retry is fine
		t.Fatalf("A again: %d %+v", st, e)
	}
	if st, e := c.post(l, f[1], "/p2p/propose", "propose", B); st != http.StatusConflict || e.Code != "conflict" {
		t.Fatalf("B: %d %+v", st, e)
	}
	ev, err := c.stores[f[1]].Evidence(1, attest.FeedID(feedName), c.round())
	if err != nil || len(ev) != 1 || ev[0].Kind != "payload" {
		t.Fatalf("evidence: %+v %v", ev, err)
	}
	// a follower that has not signed anything yet would sign B, but B alone cannot reach 3
	// when the overlap operator refuses: only f[2] (and f[3]) can vote for it.
	if st, _ := c.post(l, f[3], "/p2p/propose", "propose", B); st != http.StatusOK {
		t.Fatalf("B at f3: %d", st)
	}
}

func TestOnlyTheLeaderMayProposeAndPublish(t *testing.T) {
	c := newTC(t)
	l := c.leader()
	o := c.others(l)
	wp := wireProposal{SetID: 1, Feed: hex32(attest.FeedID(feedName)), Round: c.round(), IssuedAt: uint64(c.clk.v.Load()), Leader: l}
	// sender claims to be the leader in the body but signs as another operator
	if st, e := c.post(o[0], o[1], "/p2p/propose", "propose", wp); st != http.StatusForbidden || e.Code != "wrong_leader" {
		t.Fatalf("propose: %d %+v", st, e)
	}
	// a valid certificate pushed by a non-leader is refused
	cert, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st, e := c.post(o[0], o[1], "/p2p/certificate", "certificate", toWireCert(cert)); st != http.StatusForbidden || e.Code != "wrong_leader" {
		t.Fatalf("certificate: %d %+v", st, e)
	}
	// a forged certificate from the real leader is refused
	forged := *cert
	forged.Attestation.Value = usd(1)
	if st, e := c.post(l, o[1], "/p2p/certificate", "certificate", toWireCert(&forged)); st == http.StatusOK {
		t.Fatalf("forged certificate accepted: %+v", e)
	}
}

func TestOwnReportIsStable(t *testing.T) {
	c := newTC(t)
	l := c.leader()
	f := c.others(l)[0]
	req := observeReq{Feed: hex32(attest.FeedID(feedName)), Round: c.round()}
	ask := func() wireReport {
		payload, _ := c.nodes[l].seal("observe", req)
		resp, err := http.Post(c.srvs[f].URL+"/p2p/observe", "application/json", bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var w wireReport
		json.NewDecoder(resp.Body).Decode(&w)
		return w
	}
	first := ask()
	c.srcs[f].value.Store(1) // the market "moves" - the stored report for this round must not
	second := ask()
	if first != second {
		t.Fatalf("operator produced two different reports for one round:\n%+v\n%+v", first, second)
	}
}

func TestRegistryRoundTrip(t *testing.T) {
	c := newTC(t)
	data, err := quorum.MarshalSet(c.set)
	if err != nil {
		t.Fatal(err)
	}
	got, err := quorum.ParseSet(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != c.set.ID || got.Threshold != 3 || got.Size() != 5 {
		t.Fatalf("set: %+v", got)
	}
	for _, o := range c.set.Operators() {
		g, ok := got.Get(o.ID)
		if !ok || g.URL != o.URL || g.PK.X.Cmp(o.PK.X) != 0 || g.PK.Y.Cmp(o.PK.Y) != 0 {
			t.Fatalf("operator %d changed in the round trip", o.ID)
		}
	}
	if _, err := quorum.ParseSet([]byte(`{"id":1,"threshold":9,"operators":[]}`)); err == nil {
		t.Fatal("invalid set accepted")
	}
}

func (c *tc) get(id uint8, path string) (int, []byte) {
	c.t.Helper()
	resp, err := http.Get(c.srvs[id].URL + path)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func (c *tc) endpoints() []string {
	var eps []string
	for id := uint8(1); id <= 5; id++ {
		eps = append(eps, c.srvs[id].URL)
	}
	return eps
}

// Peers that are unreachable at first but come back within the slot: the leader keeps
// asking instead of giving the slot up.
func TestRetriesCoverATransientOutage(t *testing.T) {
	c := newTC(t)
	l := c.leader()
	peers := c.others(l)
	c.down(peers[:3]...)
	n := c.nodes[l]
	n.retryDelay, n.retries = 100*time.Millisecond, 30
	go func() {
		time.Sleep(400 * time.Millisecond)
		c.fwds[peers[0]].down.Store(false)
		c.fwds[peers[1]].down.Store(false)
	}()
	cert, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := quorum.VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}
}

// Every peer fails its first vote request. The leader re-sends the SAME proposal and gets
// the signatures; no second payload is ever created for the round.
func TestVoteRetryResendsTheSameProposal(t *testing.T) {
	c := newTC(t)
	l := c.leader()
	for _, p := range c.others(l) {
		c.fwds[p].failN.Store(1)
	}
	c.nodes[l].retryDelay = 50 * time.Millisecond
	cert, err := c.run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := quorum.VerifyCertificate(c.set, cert); err != nil {
		t.Fatal(err)
	}
	for _, p := range c.others(l) {
		ev, _ := c.stores[p].Evidence(1, attest.FeedID(feedName), c.round())
		if len(ev) != 0 {
			t.Fatalf("node %d recorded evidence after a plain retry: %+v", p, ev)
		}
	}
}

func TestPublicAPIAndClient(t *testing.T) {
	c := newTC(t)
	if _, err := c.run(context.Background()); err != nil {
		t.Fatal(err)
	}
	feed := attest.FeedID(feedName)
	for _, id := range c.others(c.leader()) {
		id := id
		waitFor(t, fmt.Sprintf("certificate on node %d", id), func() bool {
			_, err := c.stores[id].Certificate(1, feed, c.round())
			return err == nil
		})
	}

	// the consumer trusts only the operator set; every operator is asked, every answer verified
	cl := &vdiclient.Client{Set: c.set, Endpoints: c.endpoints(), Now: c.clk.now}
	got, err := cl.Latest(context.Background(), feedName)
	if err != nil {
		t.Fatal(err)
	}
	if got.RoundID != c.round() || got.Value != usd(90005).String() || len(got.Signatures) < 3 {
		t.Fatalf("got %+v", got)
	}

	for _, path := range []string{
		"/v1/attestations/BTC/USD/latest",
		"/v1/attestations/BTC-USD/latest", // legacy dash form
		"/v1/attestations/BTC%2FUSD/latest",
		"/v1/attestations/BTC/USD/" + strconv.FormatUint(c.round(), 10),
	} {
		st, body := c.get(2, path)
		if st != 200 {
			t.Fatalf("%s: %d %s", path, st, body)
		}
		var a vdiclient.Attestation
		if err := json.Unmarshal(body, &a); err != nil || a.Verify(c.set) != nil {
			t.Fatalf("%s: does not verify: %v", path, err)
		}
	}
	for path, want := range map[string]int{
		"/v1/attestations/NOPE/USD/latest":    404,
		"/v1/attestations/BTC/USD/notanumber": 400,
		"/v1/attestations/BTC/USD/12345":      404,
		"/v1/attestations/BTC":                400,
		"/health":                             200,
		"/v1/feeds":                           200,
		"/v1/feeds/BTC/USD":                   200,
		"/v1/feeds/NOPE":                      404,
		"/v1/operator-set":                    200,
		"/v1/status":                          200,
	} {
		if st, body := c.get(3, path); st != want {
			t.Fatalf("%s: got %d want %d (%s)", path, st, want, body)
		}
	}

	_, body := c.get(1, "/v1/operator-set")
	set, err := quorum.ParseSet(body)
	if err != nil || set.ID != c.set.ID || set.Threshold != 3 {
		t.Fatalf("operator-set: %v", err)
	}
	_, body = c.get(1, "/v1/status")
	var status struct {
		Operator  uint8 `json:"operator"`
		Threshold int   `json:"threshold"`
		Feeds     []struct {
			Feed      string `json:"feed"`
			LeaderNow uint8  `json:"leader_now"`
			Signers   int    `json:"signers"`
			Expired   bool   `json:"expired"`
		} `json:"feeds"`
	}
	if err := json.Unmarshal(body, &status); err != nil || len(status.Feeds) != 1 {
		t.Fatalf("status: %v %s", err, body)
	}
	if status.Feeds[0].LeaderNow != c.leader() || status.Feeds[0].Signers < 3 || status.Feeds[0].Expired {
		t.Fatalf("status: %+v", status)
	}

	// /p2p must stay authenticated even though it shares a port with the public API
	if st, _ := c.postRaw(1, "/p2p/observe", []byte(`{}`)); st == http.StatusOK {
		t.Fatal("unauthenticated /p2p request accepted")
	}
}

// The real scheduler on the real clock: three feeds, five operators, slots of 3 seconds.
// Nobody calls RunRound by hand; a consumer only sees verified certificates arrive.
func TestSchedulerEndToEndRealClock(t *testing.T) {
	if testing.Short() || raceEnabled {
		t.Skip("real-time test (skipped with -short and under -race)")
	}
	feeds := []string{"BTC/USD", "ETH/USD", "SOL/USD"}
	c := newTCWith(t, true, feeds, 3*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	for _, n := range c.nodes {
		go n.Run(ctx)
	}

	cl := &vdiclient.Client{Set: c.set, Endpoints: c.endpoints()}
	seen := map[string]map[uint64]bool{}
	for _, f := range feeds {
		seen[f] = map[uint64]bool{}
	}
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		done := true
		for _, f := range feeds {
			if a, err := cl.Latest(ctx, f); err == nil {
				seen[f][a.RoundID] = true
			}
			if len(seen[f]) < 2 {
				done = false
			}
		}
		if done {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	for _, f := range feeds {
		if len(seen[f]) < 2 {
			t.Fatalf("feed %s: only rounds %v were certified in time", f, seen[f])
		}
	}
	// different feeds are led by different operators
	leaders := map[uint8]bool{}
	for _, p := range c.pols {
		leaders[p.Leader(c.set, c.pol.RoundAt(uint64(time.Now().Unix())))] = true
	}
	t.Logf("distinct leaders for %d feeds in one slot: %d", len(feeds), len(leaders))
}
