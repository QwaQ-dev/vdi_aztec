package explorer

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/pkg/vdiclient"
)

// Status words. They are exactly the words the Explorer's StatusBadge knows; anything else
// would render as a neutral "unknown" badge.
const (
	Unknown       = "Unknown"
	Reachable     = "Reachable"
	Unreachable   = "Unreachable"
	Healthy       = "Healthy"
	Degraded      = "Degraded"
	Fresh         = "Fresh"
	Stale         = "Stale"
	Expired       = "Expired"
	Verified      = "Verified"
	Invalid       = "Invalid"
	Participating = "Participating"
	Online        = "Online"
	Offline       = "Offline"
)

// ---- formatting (the shapes the front end already prints) ----

func iso(unix int64) string { return time.Unix(unix, 0).UTC().Format("2006-01-02T15:04:05Z") }

// uiTime is the "YYYY-MM-DD HH:MM:SS UTC" form the header and tables use.
func uiTime(t time.Time) string { return t.UTC().Format("2006-01-02 15:04:05") + " UTC" }

func hex32(x *big.Int) string { return fmt.Sprintf("0x%064x", x) }

// formatValue renders a raw fixed-point integer the way the UI shows it: 320000000000 with
// 8 decimals -> "3,200.00000000".
func formatValue(raw string, decimals uint8) string {
	v, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		return raw
	}
	s, d := v.String(), int(decimals)
	for len(s) <= d {
		s = "0" + s
	}
	ip, fp := s[:len(s)-d], s[len(s)-d:]
	var b strings.Builder
	for i, c := range ip {
		if i > 0 && (len(ip)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if d == 0 {
		return b.String()
	}
	return b.String() + "." + fp
}

func feedSlug(name string) string { return strings.ReplaceAll(name, "/", "-") }
func opSlug(id uint8) string      { return fmt.Sprintf("op-%d", id) }

// ---- view types ----

type OperatorView struct {
	ID                  string         `json:"id"`
	Alias               string         `json:"alias"`
	SlotType            string         `json:"slotType"`
	OverallStatus       string         `json:"overallStatus"`
	Connectivity        string         `json:"connectivity"`
	APIHealth           string         `json:"apiHealth"`
	DataFreshness       string         `json:"dataFreshness"`
	SigningHealth       string         `json:"signingHealth"`
	Verification        string         `json:"verification"`
	QuorumParticipation string         `json:"quorumParticipation"`
	LastHeartbeat       *string        `json:"lastHeartbeat"`
	LatestRound         *uint64        `json:"latestRound"`
	OperatorSetID       *uint32        `json:"operatorSetId"`
	PubKeyX             *string        `json:"pubKeyX"`
	PubKeyY             *string        `json:"pubKeyY"`
	ConfiguredFeeds     []string       `json:"configuredFeeds"`
	Note                string         `json:"note"`
	Telemetry           []TelemetryRow `json:"telemetry,omitempty"`
}

type TelemetryRow struct {
	At          string `json:"at"`
	OK          bool   `json:"ok"`
	LatencyMs   int64  `json:"latencyMs"`
	Error       string `json:"error,omitempty"`
	LatestRound uint64 `json:"latestRound,omitempty"`
}

type FeedView struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	FeedIDHex     string  `json:"feedIdHex"`
	Category      string  `json:"category"`
	Description   string  `json:"description"`
	LatestValue   *string `json:"latestValue"`
	RawValue      *string `json:"rawValue"`
	Decimals      *uint8  `json:"decimals"`
	ObservedAt    *string `json:"observedAt"`
	IssuedAt      *string `json:"issuedAt"`
	ValidUntil    *string `json:"validUntil"`
	SourceCount   *uint8  `json:"sourceCount"`
	SpreadBps     *uint32 `json:"spreadBps"`
	RoundID       *uint64 `json:"roundId"`
	Freshness     string  `json:"freshness"`
	OperatorSetID *uint32 `json:"operatorSetId"`
	PayloadHex    *string `json:"payloadHex"`
	Signers       *int    `json:"signers"`
	Threshold     *int    `json:"threshold"`
	AttestationID *string `json:"attestationId"`
}

type SignatureView struct {
	SignerID   uint8  `json:"signerId"`
	OperatorID string `json:"operatorId"`
	S          string `json:"s"`
	E          string `json:"e"`
}

type AttestationView struct {
	// ID is unique across feeds ("BTC-USD:6000123"). round ids are shared by all feeds, so
	// the round number alone cannot identify an attestation.
	ID            string          `json:"id"`
	RoundID       uint64          `json:"roundId"`
	VectorName    string          `json:"vectorName"`
	FeedID        string          `json:"feedId"`
	FeedName      string          `json:"feedName"`
	Value         string          `json:"value"`
	RawValue      string          `json:"rawValue"`
	Decimals      uint8           `json:"decimals"`
	ObservedAt    string          `json:"observedAt"`
	IssuedAt      string          `json:"issuedAt"`
	ValidUntil    string          `json:"validUntil"`
	SourceCount   uint8           `json:"sourceCount"`
	SpreadBps     uint32          `json:"spreadBps"`
	OperatorSetID uint32          `json:"operatorSetId"`
	Domain        string          `json:"domain"`
	Version       int             `json:"version"`
	Result        string          `json:"result"`
	Digest        string          `json:"digest"`
	PayloadHex    string          `json:"payloadHex"`
	SigS          string          `json:"sigS"` // first signature, kept for the single-signature UI
	SigE          string          `json:"sigE"`
	Signers       int             `json:"signers"`
	Threshold     int             `json:"threshold"`
	Signatures    []SignatureView `json:"signatures"`
	Telemetry     struct {
		Source string `json:"source"`
		IsLive bool   `json:"isLive"`
	} `json:"telemetry"`
}

type OverviewView struct {
	NetworkStatus          string   `json:"networkStatus"`
	ActiveOperators        int      `json:"activeOperators"`
	ConfiguredOperators    int      `json:"configuredOperators"`
	QuorumModel            string   `json:"quorumModel"`
	Threshold              int      `json:"threshold"`
	OperatorSetID          uint32   `json:"operatorSetId"`
	FeedsCount             int      `json:"feedsCount"`
	Feeds                  []string `json:"feeds"`
	LatestAttestationRound *uint64  `json:"latestAttestationRound"`
	LatestAttestationFeed  *string  `json:"latestAttestationFeed"`
	LastUpdatedUTC         *string  `json:"lastUpdatedUtc"`
	Conflicts              int      `json:"conflicts"`
	IsDemo                 bool     `json:"isDemo"`
}

// ---- derived state ----

func (p *Poller) tickNow() time.Duration {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.tick
}

func freshness(issuedAt, validUntil int64, now time.Time, tick time.Duration) string {
	n := now.Unix()
	if n >= validUntil {
		return Expired
	}
	if n-issuedAt > int64(tick/time.Second)*3/2 {
		return Stale
	}
	return Fresh
}

const (
	shareMin    = 6  // certificates needed before a participation share means anything
	evidenceMin = 12 // certificates needed before "never signed" counts as a fault
)

type signingStats struct {
	any         bool           // at least one certificate issued recently
	newest      map[uint8]bool // signed the newest certificate of at least one feed
	window      map[uint8]int  // signatures among the newest certificates
	windowTotal int
}

// signing looks only at RECENT certificates (those still inside their lifetime, 4 slots).
// Old signatures say nothing about whether an operator is signing now.
//
// IMPORTANT: a leader stops collecting at the threshold, so a healthy but slightly slower
// operator can be left out of many certificates. Absence from a few certificates is NOT
// evidence of a fault; see evidenceMin below.
func (p *Poller) signing(tick time.Duration) signingStats {
	st := signingStats{newest: map[uint8]bool{}, window: map[uint8]int{}}
	since := p.now().Add(-4 * tick).Unix()
	recent, err := p.cfg.Store.Recent(p.cfg.Set.ID, since, 60)
	if err != nil || len(recent) == 0 {
		return st
	}
	st.any = true
	seen := map[string]bool{}
	for i := range recent {
		a := &recent[i]
		if !seen[a.Feed] {
			seen[a.Feed] = true
			for _, s := range a.Signatures {
				st.newest[s.SignerID] = true
			}
		}
		if i < 12 {
			st.windowTotal++
			for _, s := range a.Signatures {
				st.window[s.SignerID]++
			}
		}
	}
	return st
}

func (p *Poller) feedNames() []string {
	set := map[string]bool{}
	p.mu.RLock()
	for f := range p.knownFeed {
		set[f] = true
	}
	p.mu.RUnlock()
	if stored, err := p.cfg.Store.Feeds(p.cfg.Set.ID); err == nil {
		for _, f := range stored {
			set[f] = true
		}
	}
	out := make([]string, 0, len(set))
	for f := range set {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

func (p *Poller) resolveFeed(slug string) (string, bool) {
	for _, f := range p.feedNames() {
		if feedSlug(f) == slug || f == slug {
			return f, true
		}
	}
	return "", false
}

// ---- operators ----

func (p *Poller) buildOperator(op OperatorInfo, st *opState, sig signingStats, tick time.Duration) OperatorView {
	v := OperatorView{
		ID: opSlug(op.ID), Alias: fmt.Sprintf("operator-%d", op.ID),
		SlotType:     fmt.Sprintf("Operator (%d-of-%d)", p.cfg.Set.Threshold, p.cfg.Set.Size()),
		Connectivity: Unknown, APIHealth: Unknown, DataFreshness: Unknown,
		SigningHealth: Unknown, Verification: Unknown, QuorumParticipation: Unknown, OverallStatus: Unknown,
		ConfiguredFeeds: []string{},
	}
	setID, x, y := p.cfg.Set.ID, hex32(op.X), hex32(op.Y)
	v.OperatorSetID, v.PubKeyX, v.PubKeyY = &setID, &x, &y

	if st.polled {
		if st.reachable {
			v.Connectivity = Reachable
		} else {
			v.Connectivity = Unreachable
		}
	}
	if !st.lastOK.IsZero() {
		hb := uiTime(st.lastOK)
		v.LastHeartbeat = &hb
	}
	if st.status != nil {
		var latest uint64
		for _, f := range st.status.Feeds {
			v.ConfiguredFeeds = append(v.ConfiguredFeeds, f.Feed)
			if f.LatestRound > latest {
				latest = f.LatestRound
			}
		}
		sort.Strings(v.ConfiguredFeeds)
		if latest > 0 {
			v.LatestRound = &latest // last known; lastHeartbeat says how old that knowledge is
		}
	}

	if st.reachable {
		if st.apiOK {
			v.APIHealth = Healthy
		} else {
			v.APIHealth = Degraded
		}
		// freshness of what THIS operator serves
		worst := Unknown
		for _, f := range st.status.Feeds {
			if f.LatestRound == 0 {
				continue
			}
			// the operator reports whether its latest certificate has expired; staleness is
			// the age of that certificate against the slot length
			fr := Fresh
			switch {
			case f.Expired:
				fr = Expired
			case p.now().Unix()-int64(f.IssuedAt) > int64(tick/time.Second)*3/2:
				fr = Stale
			}
			switch {
			case fr == Expired:
				worst = Expired
			case fr == Stale && worst != Expired:
				worst = Stale
			case fr == Fresh && worst == Unknown:
				worst = Fresh
			}
		}
		v.DataFreshness = worst
		switch {
		case st.fetchBad > 0:
			v.Verification = Invalid
		case st.fetchOK > 0:
			v.Verification = Verified
		}
	}

	// Signing and quorum participation come from the certificates themselves. Presence in a
	// recent certificate is proof of signing; absence only counts once there is enough
	// evidence (evidenceMin certificates) - before that the honest answer is Unknown.
	signed := sig.window[op.ID]
	switch {
	case signed > 0:
		v.SigningHealth = Healthy
	case sig.windowTotal >= evidenceMin:
		v.SigningHealth = Degraded
	}
	switch {
	case sig.windowTotal < shareMin:
		// too few certificates to say anything about a share
	case float64(signed)/float64(sig.windowTotal) >= 0.2:
		v.QuorumParticipation = Participating
	case sig.windowTotal >= evidenceMin:
		v.QuorumParticipation = Degraded
	}

	switch {
	case v.Connectivity == Unreachable:
		v.OverallStatus = Offline
	case v.Connectivity == Reachable:
		bad := v.APIHealth == Degraded || v.DataFreshness == Stale || v.DataFreshness == Expired ||
			v.Verification == Invalid || v.SigningHealth == Degraded || v.QuorumParticipation == Degraded
		if bad {
			v.OverallStatus = Degraded
		} else if v.APIHealth == Healthy {
			v.OverallStatus = Online
		}
	}

	switch {
	case !st.polled:
		v.Note = fmt.Sprintf("Operator %d of the %d-of-%d set. Not polled yet.", op.ID, p.cfg.Set.Threshold, p.cfg.Set.Size())
	case !st.reachable:
		v.Note = fmt.Sprintf("Operator %d of the %d-of-%d set. Last poll failed: %s. Status fields that need a live answer are Unknown.",
			op.ID, p.cfg.Set.Threshold, p.cfg.Set.Size(), st.lastError)
	case !st.apiOK:
		v.Note = fmt.Sprintf("Operator %d of the %d-of-%d set. API answers but %s.", op.ID, p.cfg.Set.Threshold, p.cfg.Set.Size(), st.apiProblem)
	case st.fetchBad > 0:
		v.Note = fmt.Sprintf("Operator %d of the %d-of-%d set. Served a certificate that failed verification: %s.", op.ID, p.cfg.Set.Threshold, p.cfg.Set.Size(), st.badReason)
	default:
		v.Note = fmt.Sprintf("Operator %d of the %d-of-%d set (operator set %d). Statuses are measured: reachability and API from polling, signing from recent certificates.",
			op.ID, p.cfg.Set.Threshold, p.cfg.Set.Size(), p.cfg.Set.ID)
	}
	return v
}

type OperatorInfo struct {
	ID   uint8
	X, Y *big.Int
}

func (p *Poller) operatorInfos() []OperatorInfo {
	var out []OperatorInfo
	for _, o := range p.cfg.Set.Operators() {
		out = append(out, OperatorInfo{ID: o.ID, X: o.PK.X, Y: o.PK.Y})
	}
	return out
}

func (p *Poller) snapshotOp(id uint8) opState {
	p.mu.RLock()
	defer p.mu.RUnlock()
	cp := *p.ops[id]
	if cp.status != nil {
		s := *cp.status
		cp.status = &s
	}
	return cp
}

func (p *Poller) Operators() []OperatorView {
	tick := p.tickNow()
	sig := p.signing(tick)
	var out []OperatorView
	for _, info := range p.operatorInfos() {
		st := p.snapshotOp(info.ID)
		out = append(out, p.buildOperator(info, &st, sig, tick))
	}
	return out
}

func (p *Poller) Operator(slug string) (*OperatorView, error) {
	tick := p.tickNow()
	sig := p.signing(tick)
	for _, info := range p.operatorInfos() {
		if opSlug(info.ID) != slug {
			continue
		}
		st := p.snapshotOp(info.ID)
		v := p.buildOperator(info, &st, sig, tick)
		v.Telemetry = []TelemetryRow{}
		if hb, err := p.cfg.Store.Heartbeats(info.ID, 50); err == nil {
			for _, h := range hb {
				v.Telemetry = append(v.Telemetry, TelemetryRow{At: iso(h.At), OK: h.OK, LatencyMs: h.LatencyMs, Error: h.Error, LatestRound: h.LatestRound})
			}
		}
		return &v, nil
	}
	return nil, ErrNotFound
}

// ---- feeds ----

func (p *Poller) feedView(name string, a *Att, tick time.Duration) FeedView {
	fid := attestFeedID(name)
	v := FeedView{
		ID: feedSlug(name), Name: name, FeedIDHex: fid, Category: "Market",
		Description: fmt.Sprintf("%s price feed, certified by a %d-of-%d operator quorum: each operator observes the market independently and signs the same canonical 107-byte Attestation v1.",
			name, p.cfg.Set.Threshold, p.cfg.Set.Size()),
		Freshness: Unknown,
	}
	if a == nil {
		return v
	}
	val, raw := formatValue(a.Value, a.Decimals), a.Value
	oa, ia, vu := iso(a.ObservedAt), iso(a.IssuedAt), iso(a.ValidUntil)
	ph, id := "0x"+strings.TrimPrefix(a.PayloadHex, "0x"), fmt.Sprintf("%s:%d", feedSlug(name), a.RoundID)
	signers, thr := len(a.Signatures), a.Threshold
	v.LatestValue, v.RawValue, v.Decimals = &val, &raw, &a.Decimals
	v.ObservedAt, v.IssuedAt, v.ValidUntil = &oa, &ia, &vu
	v.SourceCount, v.SpreadBps, v.RoundID, v.OperatorSetID = &a.SourceCount, &a.SpreadBps, &a.RoundID, &a.SetID
	v.PayloadHex, v.Signers, v.Threshold, v.AttestationID = &ph, &signers, &thr, &id
	v.Freshness = freshness(a.IssuedAt, a.ValidUntil, p.now(), tick)
	return v
}

func (p *Poller) Feeds() []FeedView {
	tick := p.tickNow()
	out := []FeedView{}
	for _, name := range p.feedNames() {
		a, err := p.cfg.Store.Latest(p.cfg.Set.ID, name)
		if err != nil {
			a = nil
		}
		out = append(out, p.feedView(name, a, tick))
	}
	return out
}

func (p *Poller) Feed(slug string) (*FeedView, error) {
	name, ok := p.resolveFeed(slug)
	if !ok {
		return nil, ErrNotFound
	}
	a, err := p.cfg.Store.Latest(p.cfg.Set.ID, name)
	if err != nil {
		a = nil
	}
	v := p.feedView(name, a, p.tickNow())
	return &v, nil
}

// ---- attestations ----

func (p *Poller) attView(a *Att) AttestationView {
	v := AttestationView{
		ID: fmt.Sprintf("%s:%d", feedSlug(a.Feed), a.RoundID), RoundID: a.RoundID, VectorName: "live",
		FeedID: feedSlug(a.Feed), FeedName: a.Feed, Value: formatValue(a.Value, a.Decimals), RawValue: a.Value,
		Decimals: a.Decimals, ObservedAt: iso(a.ObservedAt), IssuedAt: iso(a.IssuedAt), ValidUntil: iso(a.ValidUntil),
		SourceCount: a.SourceCount, SpreadBps: a.SpreadBps, OperatorSetID: a.SetID, Domain: domainText, Version: 1,
		Result: Verified, Digest: a.Digest, PayloadHex: "0x" + strings.TrimPrefix(a.PayloadHex, "0x"),
		Signers: len(a.Signatures), Threshold: a.Threshold, Signatures: []SignatureView{},
	}
	for _, s := range a.Signatures {
		v.Signatures = append(v.Signatures, SignatureView{SignerID: s.SignerID, OperatorID: opSlug(s.SignerID), S: s.S, E: s.E})
	}
	if len(v.Signatures) > 0 {
		v.SigS, v.SigE = v.Signatures[0].S, v.Signatures[0].E
	}
	v.Telemetry.Source = "operator " + opSlug(a.SourceOperator)
	v.Telemetry.IsLive = p.now().Unix() < a.ValidUntil
	return v
}

func (p *Poller) Attestations(q string, limit int, cursor string) ([]AttestationView, string, error) {
	cur, err := DecodeCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	rows, next, err := p.cfg.Store.List(p.cfg.Set.ID, q, limit, cur)
	if err != nil {
		return nil, "", err
	}
	out := make([]AttestationView, 0, len(rows))
	for i := range rows {
		out = append(out, p.attView(&rows[i]))
	}
	nc := ""
	if next != nil {
		nc = next.Encode()
	}
	return out, nc, nil
}

// ErrAmbiguous is returned for a bare round number that exists for several feeds.
type ErrAmbiguous struct{ Candidates []string }

func (e *ErrAmbiguous) Error() string { return "round id exists for several feeds" }

// Attestation resolves "BTC-USD:6000123", or a bare round number when it is unambiguous.
func (p *Poller) Attestation(id string) (*AttestationView, error) {
	if i := strings.LastIndex(id, ":"); i > 0 {
		slug, roundStr := id[:i], id[i+1:]
		name, ok := p.resolveFeed(slug)
		var round uint64
		if _, err := fmt.Sscan(roundStr, &round); !ok || err != nil {
			return nil, ErrNotFound
		}
		a, err := p.cfg.Store.ByRound(p.cfg.Set.ID, name, round)
		if err != nil {
			return nil, err
		}
		v := p.attView(a)
		return &v, nil
	}
	var round uint64
	if _, err := fmt.Sscan(id, &round); err != nil {
		return nil, ErrNotFound
	}
	rows, err := p.cfg.Store.ByRoundAnyFeed(p.cfg.Set.ID, round)
	if err != nil {
		return nil, err
	}
	switch len(rows) {
	case 0:
		return nil, ErrNotFound
	case 1:
		v := p.attView(&rows[0])
		return &v, nil
	}
	amb := &ErrAmbiguous{}
	for _, r := range rows {
		amb.Candidates = append(amb.Candidates, fmt.Sprintf("%s:%d", feedSlug(r.Feed), r.RoundID))
	}
	return nil, amb
}

// ---- overview ----

func (p *Poller) Overview() OverviewView {
	p.mu.RLock()
	cycles, lastDone := p.cycles, p.lastDone
	reachable := 0
	for _, s := range p.ops {
		if s.polled && s.reachable {
			reachable++
		}
	}
	p.mu.RUnlock()

	set := p.cfg.Set
	v := OverviewView{
		NetworkStatus: Unknown, ActiveOperators: reachable, ConfiguredOperators: set.Size(),
		QuorumModel: fmt.Sprintf("%d-of-%d", set.Threshold, set.Size()), Threshold: set.Threshold, OperatorSetID: set.ID,
		Feeds: p.feedNames(),
	}
	v.FeedsCount = len(v.Feeds)
	if cycles > 0 {
		ts := uiTime(lastDone)
		v.LastUpdatedUTC = &ts
	}
	if n, err := p.cfg.Store.Conflicts(set.ID); err == nil {
		v.Conflicts = n
	}

	var newest *Att
	allFresh, anyData := true, false
	tick := p.tickNow()
	for _, f := range v.Feeds {
		a, err := p.cfg.Store.Latest(set.ID, f)
		if err != nil {
			allFresh = false
			continue
		}
		anyData = true
		if freshness(a.IssuedAt, a.ValidUntil, p.now(), tick) != Fresh {
			allFresh = false
		}
		if newest == nil || a.IssuedAt > newest.IssuedAt {
			newest = a
		}
	}
	if newest != nil {
		r, name := newest.RoundID, newest.Feed
		v.LatestAttestationRound, v.LatestAttestationFeed = &r, &name
	}

	switch {
	case cycles == 0:
		v.NetworkStatus = Unknown
	case reachable == 0:
		v.NetworkStatus = Offline
	case reachable < set.Threshold || v.Conflicts > 0:
		v.NetworkStatus = Degraded
	case len(v.Feeds) == 0 || !anyData:
		v.NetworkStatus = Unknown
	case allFresh:
		v.NetworkStatus = Healthy
	default:
		v.NetworkStatus = Degraded
	}
	return v
}

func (p *Poller) Ready() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.cycles > 0
}

func attestFeedID(name string) string {
	return "0x" + fmt.Sprintf("%x", attestFeedBytes(name))
}

// operatorFormat renders a stored certificate exactly as an operator's own public API does
// (raw integer value, payload_hex without 0x, snake_case JSON), so a client that trusts only
// the operator set can verify what the Explorer serves.
func (p *Poller) operatorFormat(a *Att) *vdiclient.Attestation {
	out := &vdiclient.Attestation{
		Feed: a.Feed, Value: a.Value, Decimals: a.Decimals, RoundID: a.RoundID,
		ObservedAt: uint64(a.ObservedAt), IssuedAt: uint64(a.IssuedAt), ValidUntil: uint64(a.ValidUntil),
		OperatorSetID: a.SetID, PayloadHex: strings.TrimPrefix(a.PayloadHex, "0x"), DigestHex: a.Digest,
		SourceCount: a.SourceCount, SpreadBps: a.SpreadBps, Threshold: a.Threshold,
	}
	for _, s := range a.Signatures {
		out.Signatures = append(out.Signatures, vdiclient.Signature{SignerID: s.SignerID, S: s.S, E: s.E})
	}
	if len(out.Signatures) > 0 {
		out.S, out.E = out.Signatures[0].S, out.Signatures[0].E
	}
	return out
}
