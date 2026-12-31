package explorer

import (
	"fmt"
	"math/big"

	"time"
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
func opSlug(id uint8) string  { return fmt.Sprintf("op-%d", id) }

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
	V2Connectivity      string         `json:"v2Connectivity"`
	V2Verification      string         `json:"v2Verification"`
	V2DataFreshness     string         `json:"v2DataFreshness"`
	V2CertificatesOK    int            `json:"v2CertificatesOk"`
	V2CertificatesBad   int            `json:"v2CertificatesBad"`
	V2Error             string         `json:"v2Error,omitempty"`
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

type OverviewView struct {
	TickSeconds            int64    `json:"tickSeconds"`
	CurrentRound           uint64   `json:"currentRound"`
	NextRoundAt            string   `json:"nextRoundAt"`
	CurrentRoundCount      int      `json:"currentRoundCount"`
	MissingFeeds           []string `json:"missingFeeds"`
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
	V2Enabled              bool     `json:"v2Enabled"`
	V2NetworkStatus        string   `json:"v2NetworkStatus"`
	V2ActiveOperators      int      `json:"v2ActiveOperators"`
	V2FeedsCount           int      `json:"v2FeedsCount"`
	V2AttestationsCount    int      `json:"v2AttestationsCount"`
	V2InvalidCertificates  int      `json:"v2InvalidCertificates"`
	V2Conflicts            int      `json:"v2Conflicts"`
	IsDemo                 bool     `json:"isDemo"`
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

func (p *Poller) Operators() []OperatorView {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := []OperatorView{}
	for _, op := range p.cfg.Set.Operators() {
		st := p.ops[op.ID]
		x, y := hex32(op.PK.X), hex32(op.PK.Y)
		v := OperatorView{ID: opSlug(op.ID), Alias: fmt.Sprintf("operator-%d", op.ID), SlotType: fmt.Sprintf("Operator (%d-of-%d)", p.cfg.Set.Threshold, p.cfg.Set.Size()), PubKeyX: &x, PubKeyY: &y, V2Connectivity: Unknown, V2Verification: Unknown, V2DataFreshness: Unknown, V2CertificatesOK: st.v2FetchOK, V2CertificatesBad: st.v2FetchBad, V2Error: st.v2LastError}
		if st.v2Reachable {
			v.V2Connectivity = Reachable
		} else if st.v2APIProblem != "" {
			v.V2Connectivity = Unreachable
		}
		if st.v2FetchBad > 0 {
			v.V2Verification = Invalid
		} else if st.v2FetchOK > 0 {
			v.V2Verification = Verified
		}
		if st.v2Reachable && st.v2FetchOK > 0 {
			v.V2DataFreshness = freshness(st.v2LatestIssued, st.v2LatestExpiry, p.now(), st.v2ObservedTick)
		}
		out = append(out, v)
	}
	return out
}
func (p *Poller) Operator(id string) (*OperatorView, error) {
	for _, op := range p.Operators() {
		if op.ID == id {
			return &op, nil
		}
	}
	return nil, ErrNotFound
}
func (p *Poller) Overview() OverviewView {
	p.mu.RLock()
	cycles, lastDone := p.cycles, p.lastDone
	v2Tick := p.v2Tick
	v2Observed := p.v2TickObserved
	p.mu.RUnlock()
	v := OverviewView{V2NetworkStatus: Unknown}
	if cycles > 0 {
		ts := uiTime(lastDone)
		v.LastUpdatedUTC = &ts
	}

	if p.cfg.V2Set != nil {
		v.V2Enabled = true
		p.mu.RLock()
		for _, state := range p.ops {
			if state.v2Reachable {
				v.V2ActiveOperators++
			}
			v.V2InvalidCertificates += state.v2FetchBad
		}
		p.mu.RUnlock()
		v2Feeds := p.V2Feeds()
		v.V2FeedsCount = len(v2Feeds)
		if count, err := p.cfg.Store.V2Count(p.cfg.V2Set.ID); err == nil {
			v.V2AttestationsCount = count
		}
		if conflicts, err := p.cfg.Store.V2Conflicts(p.cfg.V2Set.ID); err == nil {
			v.V2Conflicts = conflicts
		}
		now := p.now().Unix()
		v.TickSeconds = int64(v2Tick / time.Second)
		v.MissingFeeds = []string{}
		if v.TickSeconds > 0 {
			v.CurrentRound = uint64(now / v.TickSeconds)
			v.NextRoundAt = iso((int64(v.CurrentRound) + 1) * v.TickSeconds)
		}
		v2Any, v2Fresh := false, len(v2Feeds) > 0
		for _, feed := range v2Feeds {
			row, err := p.cfg.Store.V2Latest(p.cfg.V2Set.ID, feed.ID)
			if err == nil && row.RoundID == v.CurrentRound && row.IssuedAt <= now && now < row.ValidUntil {
				v.CurrentRoundCount++
			} else {
				v.MissingFeeds = append(v.MissingFeeds, feed.ID)
			}
			if err != nil {
				v2Fresh = false
				continue
			}
			v2Any = true
			if now < row.IssuedAt || now >= row.ValidUntil || now-row.IssuedAt > v.TickSeconds*3/2 {
				v2Fresh = false
			}
		}
		switch {
		case !v2Observed:
			v.V2NetworkStatus = Unknown
		case v.V2ActiveOperators == 0:
			v.V2NetworkStatus = Offline
		case v.V2ActiveOperators < int(p.cfg.V2Set.Threshold) || v.V2Conflicts > 0 || v.V2InvalidCertificates > 0:
			v.V2NetworkStatus = Degraded
		case !v2Any:
			v.V2NetworkStatus = Unknown
		case v2Fresh:
			v.V2NetworkStatus = Healthy
		default:
			v.V2NetworkStatus = Degraded
		}
	}
	return v
}
func (p *Poller) Ready() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.cycles > 0
}
