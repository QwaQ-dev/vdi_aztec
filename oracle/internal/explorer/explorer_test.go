package explorer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/pkg/vdiclient"
)

const (
	baseTime = 1_800_000_000 // a multiple of 300
	setID    = 100
	tickSec  = 300
)

type clock struct{ v atomic.Int64 }

func (c *clock) now() time.Time  { return time.Unix(c.v.Load(), 0) }
func (c *clock) advance(s int64) { c.v.Add(s) }

// fakeOp is an operator's PUBLIC API (the routes internal/node serves), serving whatever
// certificates a test hands it.
type fakeOp struct {
	id        uint8
	clk       *clock
	mu        sync.Mutex
	certs     map[string]map[uint64]*vdiclient.Attestation
	latest    map[string]uint64
	down      atomic.Bool
	delayMs   atomic.Int64
	statusOp  atomic.Int32 // identity the status claims (0 = honest)
	statusSet atomic.Int32
}

func (f *fakeOp) put(feed string, a *vdiclient.Attestation, asLatest bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.certs[feed] == nil {
		f.certs[feed] = map[uint64]*vdiclient.Attestation{}
	}
	f.certs[feed][a.RoundID] = a
	if asLatest {
		f.latest[feed] = a.RoundID
	}
}

func (f *fakeOp) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if f.down.Load() {
		if hj, ok := w.(http.Hijacker); ok {
			if c, _, err := hj.Hijack(); err == nil {
				c.Close()
			}
		}
		return
	}
	if d := f.delayMs.Load(); d > 0 {
		io.Copy(io.Discard, r.Body)
		select {
		case <-time.After(time.Duration(d) * time.Millisecond):
		case <-r.Context().Done():
			return
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/v1/status" {
		type feedSt struct {
			Feed        string `json:"feed"`
			LatestRound uint64 `json:"latest_round"`
			IssuedAt    uint64 `json:"latest_issued_at"`
			Expired     bool   `json:"expired"`
		}
		op, set := int(f.id), setID
		if v := f.statusOp.Load(); v != 0 {
			op = int(v)
		}
		if v := f.statusSet.Load(); v != 0 {
			set = int(v)
		}
		doc := map[string]any{"operator": op, "operator_set_id": set, "tick_seconds": tickSec, "equivocations": 0}
		feeds := []feedSt{}
		for feed, round := range f.latest {
			a := f.certs[feed][round]
			feeds = append(feeds, feedSt{Feed: feed, LatestRound: round, IssuedAt: a.IssuedAt, Expired: uint64(f.clk.v.Load()) > a.ValidUntil})
		}
		doc["feeds"] = feeds
		json.NewEncoder(w).Encode(doc)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/v1/attestations/")
	i := strings.LastIndex(rest, "/")
	if rest == r.URL.Path || i <= 0 {
		http.NotFound(w, r)
		return
	}
	feed, target := rest[:i], rest[i+1:]
	var round uint64
	if target == "latest" {
		var ok bool
		if round, ok = f.latest[feed]; !ok {
			http.NotFound(w, r)
			return
		}
	} else {
		round, _ = strconv.ParseUint(target, 10, 64)
	}
	a := f.certs[feed][round]
	if a == nil {
		http.NotFound(w, r)
		return
	}
	json.NewEncoder(w).Encode(a)
}

type env struct {
	t     *testing.T
	clk   *clock
	set   *quorum.Set
	sks   map[uint8]*big.Int
	ops   map[uint8]*fakeOp
	store *Store
	p     *Poller
	api   http.Handler
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{t: t, clk: &clock{}, sks: map[uint8]*big.Int{}, ops: map[uint8]*fakeOp{}}
	e.clk.v.Store(baseTime)
	var ops []quorum.Operator
	for id := uint8(1); id <= 5; id++ {
		sk := big.NewInt(7000 + int64(id))
		e.sks[id] = sk
		f := &fakeOp{id: id, clk: e.clk, certs: map[string]map[uint64]*vdiclient.Attestation{}, latest: map[string]uint64{}}
		e.ops[id] = f
		srv := httptest.NewServer(f)
		t.Cleanup(srv.Close)
		ops = append(ops, quorum.Operator{ID: id, PK: attest.SchnorrPublicKey(sk), URL: srv.URL})
	}
	set, err := quorum.NewSet(setID, 3, ops)
	if err != nil {
		t.Fatal(err)
	}
	e.set = set
	st, err := OpenStore(filepath.Join(t.TempDir(), "explorer.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e.store = st
	p, err := NewPoller(Config{
		Set: set, Store: st, NodeTimeout: 500 * time.Millisecond, Tick: tickSec * time.Second, Backfill: 2,
		MinRefreshGap: -1, Now: e.clk.now, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	e.p = p
	e.api = NewAPI(p, "*")
	return e
}

// cert builds a genuinely signed certificate. round r is issued at the start of slot r + 20s.
func (e *env) cert(feed string, round uint64, usd int64, signers ...uint8) *vdiclient.Attestation {
	e.t.Helper()
	issued := round*tickSec + 20
	a := attest.Attestation{
		Version: attest.Version, FeedID: attest.FeedID(feed),
		Value:    new(big.Int).Mul(big.NewInt(usd), big.NewInt(100_000_000)),
		Decimals: 8, ObservedAt: issued - 5, IssuedAt: issued, ValidUntil: issued + 4*tickSec, RoundID: round,
		SourceCount: 5, SpreadBps: 7, OperatorSetID: setID,
	}
	payload, err := a.Encode()
	if err != nil {
		e.t.Fatal(err)
	}
	d, _ := attest.Digest(payload)
	c := &quorum.Certificate{Attestation: a}
	for _, id := range signers {
		s, ee, err := attest.SchnorrSign(e.sks[id], d)
		if err != nil {
			e.t.Fatal(err)
		}
		c.Signatures = append(c.Signatures, quorum.Signature{Operator: id, S: s, E: ee})
	}
	out, err := vdiclient.FromCertificate(feed, "", 3, c)
	if err != nil {
		e.t.Fatal(err)
	}
	return out
}

func (e *env) currentRound() uint64 { return (baseTime - 20) / tickSec } // the slot whose cert is "now"

// healthy serves the same two feeds, two rounds each, from every operator.
func (e *env) healthy() {
	R := e.currentRound()
	signers := map[string]map[uint64][]uint8{
		"BTC/USD": {R: {1, 2, 3}, R - 1: {2, 3, 4}, R - 2: {3, 4, 5}},
		"ETH/USD": {R: {2, 4, 5}, R - 1: {1, 4, 5}, R - 2: {1, 2, 3}},
	}
	values := map[string]int64{"BTC/USD": 96940, "ETH/USD": 3200}
	for feed, rounds := range signers {
		for round, sg := range rounds {
			a := e.cert(feed, round, values[feed], sg...)
			for _, op := range e.ops {
				op.put(feed, a, round == R)
			}
		}
	}
}

func (e *env) poll() { e.p.Refresh(context.Background()) }

func (e *env) get(path string, headers ...string) (int, []byte, http.Header) {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.api.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes(), rec.Header()
}

func decodeInto[T any](t *testing.T, b []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("bad json: %v\n%s", err, b)
	}
	return v
}

func (e *env) operators() map[string]OperatorView {
	st, body, _ := e.get("/api/v1/operators")
	if st != 200 {
		e.t.Fatalf("operators: %d", st)
	}
	out := map[string]OperatorView{}
	for _, v := range decodeInto[[]OperatorView](e.t, body) {
		out[v.ID] = v
	}
	return out
}

func (e *env) overview() OverviewView {
	st, body, _ := e.get("/api/v1/overview")
	if st != 200 {
		e.t.Fatalf("overview: %d", st)
	}
	return decodeInto[OverviewView](e.t, body)
}

// ---------------------------------------------------------------------------

func TestBeforeTheFirstPollNothingIsClaimed(t *testing.T) {
	e := newEnv(t)
	ov := e.overview()
	if ov.NetworkStatus != Unknown || ov.LastUpdatedUTC != nil || ov.LatestAttestationRound != nil || ov.IsDemo {
		t.Fatalf("overview: %+v", ov)
	}
	ops := e.operators()
	if len(ops) != 5 {
		t.Fatalf("want 5 slots, got %d", len(ops))
	}
	for id, o := range ops {
		for _, s := range []string{o.OverallStatus, o.Connectivity, o.APIHealth, o.DataFreshness, o.SigningHealth, o.Verification, o.QuorumParticipation} {
			if s != Unknown {
				t.Fatalf("%s claims %q before any observation", id, s)
			}
		}
		if o.LastHeartbeat != nil || o.LatestRound != nil || o.PubKeyX == nil {
			t.Fatalf("%s: %+v", id, o)
		}
	}
	if st, body, _ := e.get("/api/v1/feeds"); st != 200 || strings.TrimSpace(string(body)) != "[]" {
		t.Fatalf("feeds: %d %s", st, body)
	}
}

func TestHealthyNetwork(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.poll()
	R := e.currentRound()

	ov := e.overview()
	if ov.NetworkStatus != Healthy || ov.ActiveOperators != 5 || ov.FeedsCount != 2 || ov.QuorumModel != "3-of-5" ||
		ov.LatestAttestationRound == nil || *ov.LatestAttestationRound != R || ov.LastUpdatedUTC == nil || ov.Conflicts != 0 {
		t.Fatalf("overview: %+v", ov)
	}
	if !strings.HasSuffix(*ov.LastUpdatedUTC, " UTC") || (*ov.LastUpdatedUTC)[11:19] != "08:00:00" {
		t.Fatalf("lastUpdatedUtc %q is not in the UI's format", *ov.LastUpdatedUTC)
	}

	for id, o := range e.operators() {
		if o.Connectivity != Reachable || o.APIHealth != Healthy || o.DataFreshness != Fresh || o.Verification != Verified ||
			o.SigningHealth != Healthy || o.QuorumParticipation != Participating || o.OverallStatus != Online {
			t.Fatalf("%s: %+v", id, o)
		}
		if o.LastHeartbeat == nil || o.LatestRound == nil || *o.LatestRound != R || len(o.ConfiguredFeeds) != 2 {
			t.Fatalf("%s: %+v", id, o)
		}
	}

	st, body, _ := e.get("/api/v1/feeds")
	feeds := decodeInto[[]FeedView](t, body)
	if st != 200 || len(feeds) != 2 || feeds[1].ID != "ETH-USD" {
		t.Fatalf("feeds: %d %+v", st, feeds)
	}
	eth := feeds[1]
	if *eth.LatestValue != "3,200.00000000" || *eth.RawValue != "320000000000" || eth.Freshness != Fresh || *eth.Decimals != 8 ||
		*eth.RoundID != R || *eth.AttestationID != fmt.Sprintf("ETH-USD:%d", R) || *eth.Signers != 3 ||
		!strings.HasPrefix(*eth.PayloadHex, "0x") || eth.FeedIDHex != "0x"+fmt.Sprintf("%x", attestFeedBytes("ETH/USD")) {
		t.Fatalf("eth feed: %+v", eth)
	}
	if len(*eth.PayloadHex) != 2+2*107 {
		t.Fatalf("payload hex has %d chars", len(*eth.PayloadHex))
	}

	st, body, _ = e.get("/api/v1/feeds/BTC-USD")
	btc := decodeInto[FeedView](t, body)
	if st != 200 || *btc.LatestValue != "96,940.00000000" || btc.Name != "BTC/USD" {
		t.Fatalf("btc: %d %+v", st, btc)
	}
	if st, _, _ := e.get("/api/v1/feeds/NOPE-USD"); st != 404 {
		t.Fatalf("unknown feed: %d", st)
	}

	// the operator's own page
	st, body, _ = e.get("/api/v1/operators/op-3")
	op := decodeInto[OperatorView](t, body)
	if st != 200 || len(op.Telemetry) != 1 || !op.Telemetry[0].OK {
		t.Fatalf("op-3: %d %+v", st, op)
	}
	if st, _, _ := e.get("/api/v1/operators/op-9"); st != 404 {
		t.Fatalf("unknown operator: %d", st)
	}
}

func TestAttestationListSearchAndDetail(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.poll()
	R := e.currentRound()

	list := func(q string) (items []AttestationView, next any) {
		st, body, _ := e.get("/api/v1/attestations" + q)
		if st != 200 {
			t.Fatalf("%s: %d %s", q, st, body)
		}
		var r struct {
			Items      []AttestationView `json:"items"`
			NextCursor any               `json:"nextCursor"`
		}
		return decodeInto[struct {
			Items      []AttestationView `json:"items"`
			NextCursor any               `json:"nextCursor"`
		}](t, body).Items, r.NextCursor
	}
	all, _ := list("")
	if len(all) != 6 {
		t.Fatalf("want 6 certificates (2 feeds x 3 rounds), got %d", len(all))
	}
	if eth, _ := list("?q=eth"); len(eth) != 3 || eth[0].FeedName != "ETH/USD" {
		t.Fatalf("q=eth: %+v", eth)
	}
	if byRound, _ := list("?q=" + strconv.FormatUint(R, 10)); len(byRound) != 2 {
		t.Fatalf("q=round: %d", len(byRound))
	}
	if byDigest, _ := list("?q=" + strings.ToUpper(all[0].Digest[:14])); len(byDigest) != 1 || byDigest[0].ID != all[0].ID {
		t.Fatalf("q=digest: %+v", byDigest)
	}
	if none, _ := list("?q=zzzz"); len(none) != 0 {
		t.Fatalf("q=zzzz: %d", len(none))
	}
	if inj, _ := list("?q=" + "%25%27%20OR%201%3D1%20--"); len(inj) != 0 {
		t.Fatalf("injection-looking query matched %d rows", len(inj))
	}

	id := fmt.Sprintf("ETH-USD:%d", R)
	st, body, hdr := e.get("/api/v1/attestations/" + id)
	d := decodeInto[AttestationView](t, body)
	if st != 200 || d.ID != id || d.Result != Verified || d.Signers != 3 || d.Threshold != 3 || len(d.Signatures) != 3 ||
		d.SigS != d.Signatures[0].S || d.Domain != "VDI-ATTEST-V1" || d.Version != 1 || d.Value != "3,200.00000000" ||
		d.RawValue != "320000000000" || !d.Telemetry.IsLive || d.OperatorSetID != setID || hdr.Get("ETag") == "" {
		t.Fatalf("detail: %d %+v", st, d)
	}
	for _, s := range d.Signatures {
		if !strings.HasPrefix(s.OperatorID, "op-") || len(s.S) != 66 {
			t.Fatalf("signature: %+v", s)
		}
	}

	// round ids are shared by all feeds: a bare number is ambiguous and says so
	st, body, _ = e.get("/api/v1/attestations/" + strconv.FormatUint(R, 10))
	amb := decodeInto[struct {
		Error      string   `json:"error"`
		Candidates []string `json:"candidates"`
	}](t, body)
	if st != 409 || len(amb.Candidates) != 2 {
		t.Fatalf("ambiguous: %d %s", st, body)
	}
	if st, _, _ := e.get("/api/v1/attestations/BTC-USD:1"); st != 404 {
		t.Fatalf("missing round: %d", st)
	}
	if st, _, _ := e.get("/api/v1/attestations/garbage"); st != 404 {
		t.Fatalf("garbage id: %d", st)
	}

	// the stored payload decodes with the same rules as the browser's decoder
	st, body, _ = e.get("/api/v1/decode?hex=" + d.PayloadHex)
	dec := decodeInto[Decoded](t, body)
	if st != 200 || !dec.OK || dec.Fields.OperatorSetID != setID || dec.Fields.ValueRaw != "320000000000" || dec.Fields.RoundID != strconv.FormatUint(R, 10) {
		t.Fatalf("decode: %d %+v", st, dec)
	}
}

func TestPublicResponsesCarryNoSecretsOrInfrastructure(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.poll()
	var all strings.Builder
	for _, p := range []string{"/api/v1/overview", "/api/v1/operators", "/api/v1/operators/op-1", "/api/v1/feeds", "/api/v1/attestations", "/health"} {
		_, body, _ := e.get(p)
		all.Write(body)
	}
	s := strings.ToLower(all.String())
	for _, bad := range []string{"127.0.0.1", "http://", "secret", "private", "operator_sk", "\"url\""} {
		if strings.Contains(s, bad) {
			t.Fatalf("responses contain %q", bad)
		}
	}
}

func TestDownOperatorsAreReportedAsMeasured(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.poll()

	e.ops[1].down.Store(true)
	e.poll()
	o := e.operators()["op-1"]
	if o.Connectivity != Unreachable || o.OverallStatus != Offline || o.APIHealth != Unknown || o.Verification != Unknown || o.DataFreshness != Unknown {
		t.Fatalf("op-1: %+v", o)
	}
	if o.LastHeartbeat == nil || o.LatestRound == nil { // last known, with the time it was known at
		t.Fatalf("op-1 lost its last known state: %+v", o)
	}
	_, body, _ := e.get("/api/v1/operators/op-1")
	tel := decodeInto[OperatorView](t, body).Telemetry
	if len(tel) != 2 || tel[0].OK || tel[0].Error == "" || !tel[1].OK {
		t.Fatalf("telemetry: %+v", tel)
	}
	if ov := e.overview(); ov.NetworkStatus != Healthy || ov.ActiveOperators != 4 {
		t.Fatalf("4 of 5 reachable must still be healthy: %+v", ov)
	}

	e.ops[2].down.Store(true)
	e.ops[3].down.Store(true)
	e.poll()
	if ov := e.overview(); ov.NetworkStatus != Degraded || ov.ActiveOperators != 2 {
		t.Fatalf("fewer than 3 reachable: %+v", ov)
	}
	for _, op := range e.ops {
		op.down.Store(true)
	}
	e.poll()
	if ov := e.overview(); ov.NetworkStatus != Offline || ov.ActiveOperators != 0 {
		t.Fatalf("all down: %+v", ov)
	}
}

func TestAForgedOrUnderSignedCertificateIsNeverStored(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	R := e.currentRound()

	// op 4 serves a NEWER round for BTC signed by only two operators, and op 5 serves one with a tampered value
	e.ops[4].put("BTC/USD", e.cert("BTC/USD", R+1, 1_000_000, 1, 2), true)
	forged := e.cert("BTC/USD", R+2, 96940, 1, 2, 3)
	forged.Value = "1"
	e.ops[5].put("BTC/USD", forged, true)
	e.poll()

	ops := e.operators()
	for _, id := range []string{"op-4", "op-5"} {
		if ops[id].Verification != Invalid || ops[id].OverallStatus != Degraded || !strings.Contains(ops[id].Note, "failed verification") {
			t.Fatalf("%s: %+v", id, ops[id])
		}
	}
	if ops["op-1"].Verification != Verified || ops["op-1"].OverallStatus != Online {
		t.Fatalf("an honest operator was blamed: %+v", ops["op-1"])
	}
	_, body, _ := e.get("/api/v1/feeds/BTC-USD")
	if f := decodeInto[FeedView](t, body); *f.RoundID != R || *f.LatestValue != "96,940.00000000" {
		t.Fatalf("forged data reached the feed: %+v", f)
	}
	if _, err := e.store.ByRound(setID, "BTC/USD", R+1); err != ErrNotFound {
		t.Fatalf("under-signed round was stored: %v", err)
	}
}

func TestExpiredDataIsNotHealthy(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.poll()
	if e.overview().NetworkStatus != Healthy {
		t.Fatal("precondition")
	}

	e.clk.advance(1300) // past valid_until (4 slots), operators are still answering HTTP 200
	e.poll()
	ov := e.overview()
	if ov.NetworkStatus != Degraded {
		t.Fatalf("expired data must not be Healthy: %+v", ov)
	}
	_, body, _ := e.get("/api/v1/feeds/ETH-USD")
	if f := decodeInto[FeedView](t, body); f.Freshness != Expired {
		t.Fatalf("freshness %q", f.Freshness)
	}
	for id, o := range e.operators() {
		// reachable, API fine - but the data they serve is expired, and nobody signed anything recently
		if o.Connectivity != Reachable || o.DataFreshness != Expired || o.OverallStatus != Degraded || o.SigningHealth != Unknown {
			t.Fatalf("%s: %+v", id, o)
		}
	}
	_, body, _ = e.get("/api/v1/attestations/ETH-USD:" + strconv.FormatUint(e.currentRound(), 10))
	if a := decodeInto[AttestationView](t, body); a.Telemetry.IsLive {
		t.Fatal("an expired attestation claims to be live")
	}
}

func TestStaleBeforeExpired(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.clk.advance(2 * tickSec) // 2 slots without a new certificate: stale, not yet expired (ttl = 4 slots)
	e.poll()
	_, body, _ := e.get("/api/v1/feeds/BTC-USD")
	if f := decodeInto[FeedView](t, body); f.Freshness != Stale {
		t.Fatalf("freshness %q", f.Freshness)
	}
	if ov := e.overview(); ov.NetworkStatus != Degraded {
		t.Fatalf("%+v", ov)
	}
}

func TestTwoValidCertificatesForOneRoundAreSurfaced(t *testing.T) {
	e := newEnv(t)
	R := e.currentRound()
	a := e.cert("BTC/USD", R, 96940, 1, 2, 3)
	b := e.cert("BTC/USD", R, 99999, 3, 4, 5) // the 3-of-5 weakness: op 3 signed both
	for _, id := range []uint8{1, 2, 3} {
		e.ops[id].put("BTC/USD", a, true)
	}
	for _, id := range []uint8{4, 5} {
		e.ops[id].put("BTC/USD", b, true)
	}
	e.poll()
	ov := e.overview()
	if ov.Conflicts != 1 || ov.NetworkStatus != Degraded {
		t.Fatalf("conflict not surfaced: %+v", ov)
	}
	st, err := e.store.Latest(setID, "BTC/USD")
	if err != nil {
		t.Fatal(err)
	}
	if st.Digest != a.DigestHex && st.Digest != b.DigestHex {
		t.Fatal("neither certificate was kept")
	}
	if n, _ := e.store.CountFeed(setID, "BTC/USD"); n != 1 {
		t.Fatalf("the conflicting certificate overwrote or duplicated the first: %d rows", n)
	}
}

func TestLatestNeverGoesBackwards(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	R := e.currentRound()
	e.poll()
	// op 1 now claims an OLD round is its latest (stale / rolled back)
	e.ops[1].mu.Lock()
	e.ops[1].latest["BTC/USD"] = R - 1
	e.ops[1].mu.Unlock()
	e.poll()
	if ov := e.overview(); *ov.LatestAttestationRound != R {
		t.Fatalf("latest moved to %d", *ov.LatestAttestationRound)
	}
	_, body, _ := e.get("/api/v1/feeds/BTC-USD")
	if f := decodeInto[FeedView](t, body); *f.RoundID != R {
		t.Fatalf("feed round %d", *f.RoundID)
	}
}

func TestAnOperatorOfAnotherSetOrIdentityIsNotTrusted(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.ops[2].statusSet.Store(7) // serves a different operator set
	e.ops[3].statusOp.Store(5)  // claims to be someone else
	e.poll()
	ops := e.operators()
	for _, id := range []string{"op-2", "op-3"} {
		o := ops[id]
		if o.Connectivity != Reachable || o.APIHealth != Degraded || o.OverallStatus != Degraded || o.Verification == Verified && id == "op-2" {
			t.Fatalf("%s: %+v", id, o)
		}
	}
	if !strings.Contains(ops["op-2"].Note, "operator set 7") || !strings.Contains(ops["op-3"].Note, "identifies as operator 5") {
		t.Fatalf("notes: %q / %q", ops["op-2"].Note, ops["op-3"].Note)
	}
}

func TestASlowOperatorCannotHangTheExplorer(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.ops[3].delayMs.Store(10_000)
	start := time.Now()
	e.poll()
	if d := time.Since(start); d > 4*time.Second {
		t.Fatalf("a poll cycle took %v with one operator stuck", d)
	}
	o := e.operators()["op-3"]
	if o.Connectivity != Unreachable || !strings.Contains(o.Note, "timeout") {
		t.Fatalf("op-3: %+v", o)
	}
	if ov := e.overview(); ov.NetworkStatus != Healthy || ov.ActiveOperators != 4 {
		t.Fatalf("%+v", ov)
	}
}

func TestPaginationIsStableAndComplete(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 25; i++ {
		feed := "BTC/USD"
		if i%2 == 1 {
			feed = "ETH/USD"
		}
		issued := int64(baseTime - 10_000 + (i/2)*300) // two feeds share each timestamp
		if _, err := e.store.Save(&Att{
			SetID: setID, Feed: feed, RoundID: uint64(issued / 300), Value: "100000000", Decimals: 8, ObservedAt: issued - 5,
			IssuedAt: issued, ValidUntil: issued + 1200, SourceCount: 3, SpreadBps: 1, PayloadHex: strings.Repeat("00", 107),
			Digest: fmt.Sprintf("0x%064x", i), Signatures: []SigRow{{SignerID: 1}}, Threshold: 3, SourceOperator: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	cursor, pages := "", 0
	var prevIssued int64 = 1 << 62
	for {
		path := "/api/v1/attestations?limit=10"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		st, body, _ := e.get(path)
		if st != 200 {
			t.Fatalf("%s: %d %s", path, st, body)
		}
		page := decodeInto[struct {
			Items      []AttestationView `json:"items"`
			NextCursor *string           `json:"nextCursor"`
		}](t, body)
		for _, it := range page.Items {
			if seen[it.ID] {
				t.Fatalf("duplicate %s across pages", it.ID)
			}
			seen[it.ID] = true
			ts, _ := time.Parse("2006-01-02T15:04:05Z", it.IssuedAt)
			if ts.Unix() > prevIssued {
				t.Fatal("not newest-first")
			}
			prevIssued = ts.Unix()
		}
		pages++
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	if len(seen) != 25 || pages != 3 {
		t.Fatalf("saw %d certificates in %d pages", len(seen), pages)
	}
	for path, want := range map[string]int{
		"/api/v1/attestations?limit=0":                       400,
		"/api/v1/attestations?limit=abc":                     400,
		"/api/v1/attestations?cursor=xyz!!":                  400,
		"/api/v1/attestations?q=" + strings.Repeat("a", 101): 400,
		"/api/v1/attestations?limit=100000":                  200, // clamped, not an error
		"/api/v1/decode?hex=" + strings.Repeat("ab", 400):    400,
	} {
		if st, _, _ := e.get(path); st != want {
			t.Fatalf("%s: got %d want %d", path[:min(len(path), 40)], st, want)
		}
	}
}

func TestCachingAndOperatorStyleRoutes(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	e.poll()
	R := e.currentRound()

	st, _, hdr := e.get("/v1/attestations/BTC/USD/latest")
	etag := hdr.Get("ETag")
	if st != 200 || etag == "" || !strings.Contains(hdr.Get("Cache-Control"), "max-age=2") {
		t.Fatalf("latest: %d etag=%q cc=%q", st, etag, hdr.Get("Cache-Control"))
	}
	if st, body, _ := e.get("/v1/attestations/BTC/USD/latest", "If-None-Match", etag); st != 304 || len(body) != 0 {
		t.Fatalf("conditional get: %d", st)
	}
	if st, _, h := e.get("/v1/attestations/BTC/USD/" + strconv.FormatUint(R, 10)); st != 200 || !strings.Contains(h.Get("Cache-Control"), "max-age=60") {
		t.Fatalf("round: %d %q", st, h.Get("Cache-Control"))
	}
	for path, want := range map[string]int{
		"/v1/attestations/NOPE/USD/latest": 404, "/v1/attestations/BTC/USD/notanumber": 400,
		"/v1/attestations/BTC": 400, "/v1/attestations/BTC/USD/12345": 404, "/v1/feeds": 200,
	} {
		if st, _, _ := e.get(path); st != want {
			t.Fatalf("%s: got %d want %d", path, st, want)
		}
	}
	// live status endpoints must never be cached
	for _, p := range []string{"/api/v1/overview", "/api/v1/operators", "/api/v1/feeds"} {
		if _, _, h := e.get(p); h.Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: Cache-Control %q", p, h.Get("Cache-Control"))
		}
	}
	// the served certificate verifies for a client that trusts only the operator set ...
	_, body, _ := e.get("/v1/attestations/ETH/USD/latest")
	a := decodeInto[vdiclient.Attestation](t, body)
	if err := a.Verify(e.set); err != nil {
		t.Fatalf("explorer served a certificate that does not verify: %v", err)
	}
	// ... including through the standard client, pointed at the Explorer like at an operator
	srv := httptest.NewServer(e.api)
	defer srv.Close()
	cl := &vdiclient.Client{Set: e.set, Endpoints: []string{srv.URL}, Now: e.clk.now}
	got, err := cl.Latest(context.Background(), "BTC/USD")
	if err != nil || got.RoundID != R {
		t.Fatalf("vdiclient against the Explorer: %v %+v", err, got)
	}
	_, body, _ = e.get("/v1/feeds")
	if !strings.Contains(string(body), `"feeds"`) || !strings.Contains(string(body), `"id":"BTC/USD"`) {
		t.Fatalf("/v1/feeds: %s", body)
	}
}

func TestCORS(t *testing.T) {
	e := newEnv(t)
	rec := httptest.NewRecorder()
	e.api.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/api/v1/overview", nil))
	if rec.Code != 204 || rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("preflight: %d %v", rec.Code, rec.Header())
	}
	strict := NewAPI(e.p, "https://explorer.example")
	rec = httptest.NewRecorder()
	strict.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://explorer.example" {
		t.Fatalf("origin: %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	rec = httptest.NewRecorder()
	strict.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/overview", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", rec.Code)
	}
}

func TestRefreshOnTheOverviewPollsNow(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	if ov := e.overview(); ov.NetworkStatus != Unknown {
		t.Fatalf("%+v", ov)
	}
	st, body, _ := e.get("/api/v1/overview?refresh=1")
	if ov := decodeInto[OverviewView](t, body); st != 200 || ov.NetworkStatus != Healthy || ov.LastUpdatedUTC == nil {
		t.Fatalf("refresh=1: %d %+v", st, ov)
	}
}

func TestRefreshIsRateLimited(t *testing.T) {
	e := newEnv(t)
	e.healthy()
	p, err := NewPoller(Config{Set: e.set, Store: e.store, NodeTimeout: 500 * time.Millisecond, Now: e.clk.now, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}) // default 1s gap
	if err != nil {
		t.Fatal(err)
	}
	p.Refresh(context.Background())
	p.Refresh(context.Background()) // within a second: must be a no-op
	st := p.snapshotOp(1)
	if hb, _ := e.store.Heartbeats(1, 10); len(hb) != 1 {
		t.Fatalf("a spammed refresh polled operators %d times (last attempt %v)", len(hb), st.lastAttempt)
	}
}

func TestDecodeRules(t *testing.T) {
	e := newEnv(t)
	a := e.cert("BTC/USD", 5, 100, 1, 2, 3)
	good := a.PayloadHex
	if d := DecodePayload("0x" + good); !d.OK || d.Fields.Version != 1 || d.Fields.DomainAscii != "VDI-ATTEST-V1" || d.Length != 107 {
		t.Fatalf("%+v", d)
	}
	cases := map[string]struct{ hex, want string }{
		"not hex":      {"zz", "not valid hexadecimal"},
		"empty":        {"", "not valid hexadecimal"},
		"odd length":   {"abc", "not valid hexadecimal"},
		"short":        {good[:200], "Invalid payload length"},
		"long":         {good + "00", "Invalid payload length"},
		"bad domain":   {"00" + good[2:], "Invalid domain separator"},
		"bad version":  {good[:32] + "02" + good[34:], "Unsupported version"},
		"zero value":   {good[:98] + strings.Repeat("0", 32) + good[130:], "value must be > 0"},
		"zero sources": {good[:196] + "00" + good[198:], "source_count must be >= 1"},
		"time order":   {good[:132] + good[148:164] + good[132:148] + good[164:], "issued_at < observed_at"},
	}
	for name, c := range cases {
		d := DecodePayload(c.hex)
		if d.OK || !strings.Contains(strings.Join(d.Errors, " "), c.want) {
			t.Errorf("%s: %+v (want %q)", name, d, c.want)
		}
	}
}

func TestFormatValue(t *testing.T) {
	for _, c := range []struct {
		raw  string
		dec  uint8
		want string
	}{
		{"320000000000", 8, "3,200.00000000"}, {"9694000000000", 8, "96,940.00000000"}, {"5", 8, "0.00000005"},
		{"100", 0, "100"}, {"123456789", 2, "1,234,567.89"}, {"100000000", 8, "1.00000000"}, {"nope", 8, "nope"},
	} {
		if got := formatValue(c.raw, c.dec); got != c.want {
			t.Errorf("formatValue(%s,%d) = %s, want %s", c.raw, c.dec, got, c.want)
		}
	}
}

// A leader stops at the threshold, so a healthy operator can be absent from a few
// certificates. That must not be painted as a fault.
func TestAbsenceFromAFewCertificatesIsNotAFault(t *testing.T) {
	e := newEnv(t)
	R := e.currentRound()
	for _, feed := range []string{"BTC/USD", "ETH/USD"} {
		for r := R; r > R-3; r-- { // 6 certificates, none signed by operator 5
			a := e.cert(feed, r, 100, 1, 2, 3)
			for _, op := range e.ops {
				op.put(feed, a, r == R)
			}
		}
	}
	e.poll()
	o := e.operators()["op-5"]
	if o.SigningHealth != Unknown || o.QuorumParticipation != Unknown || o.OverallStatus != Online {
		t.Fatalf("6 certificates are not enough evidence to call operator 5 faulty: %+v", o)
	}
	if o := e.operators()["op-1"]; o.SigningHealth != Healthy || o.QuorumParticipation != Participating {
		t.Fatalf("op-1: %+v", o)
	}
}

// With enough evidence, an operator that has never signed IS flagged.
func TestAnOperatorThatNeverSignsIsEventuallyFlagged(t *testing.T) {
	e := newEnv(t)
	e.p.cfg.Backfill = 3 // latest + 3 earlier rounds per feed
	R := e.currentRound()
	for _, feed := range []string{"BTC/USD", "ETH/USD", "SOL/USD"} {
		for r := R; r > R-4; r-- { // 12 certificates, none signed by operator 5
			a := e.cert(feed, r, 100, 1, 2, 3)
			for _, op := range e.ops {
				op.put(feed, a, r == R)
			}
		}
	}
	e.poll()
	o := e.operators()["op-5"]
	if o.SigningHealth != Degraded || o.QuorumParticipation != Degraded || o.OverallStatus != Degraded {
		t.Fatalf("op-5: %+v", o)
	}
	if o := e.operators()["op-3"]; o.SigningHealth != Healthy || o.OverallStatus != Online {
		t.Fatalf("op-3: %+v", o)
	}
}
