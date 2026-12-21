package node

import (
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

type wireReport struct {
	Operator    uint8  `json:"operator"`
	SetID       uint32 `json:"set_id"`
	Feed        string `json:"feed"` // hex of the 32-byte feed id
	Round       uint64 `json:"round"`
	Value       string `json:"value"` // decimal
	Decimals    uint8  `json:"decimals"`
	ObservedAt  uint64 `json:"observed_at"`
	SourceCount uint8  `json:"source_count"`
	SpreadBps   uint32 `json:"spread_bps"`
	S           string `json:"s"`
	E           string `json:"e"`
}

type wireProposal struct {
	SetID    uint32       `json:"set_id"`
	Feed     string       `json:"feed"`
	Round    uint64       `json:"round"`
	IssuedAt uint64       `json:"issued_at"`
	Leader   uint8        `json:"leader"`
	Reports  []wireReport `json:"reports"`
}

type wireSig struct {
	Operator uint8  `json:"operator"`
	S        string `json:"s"`
	E        string `json:"e"`
}

type wireCert struct {
	SetID       uint32    `json:"set_id"`
	Feed        string    `json:"feed"`
	Round       uint64    `json:"round"`
	Value       string    `json:"value"`
	Decimals    uint8     `json:"decimals"`
	ObservedAt  uint64    `json:"observed_at"`
	IssuedAt    uint64    `json:"issued_at"`
	ValidUntil  uint64    `json:"valid_until"`
	SourceCount uint8     `json:"source_count"`
	SpreadBps   uint32    `json:"spread_bps"`
	Signatures  []wireSig `json:"signatures"`
}

type observeReq struct {
	Feed  string `json:"feed"`
	Round uint64 `json:"round"`
}

func hex32(b [32]byte) string { return hex.EncodeToString(b[:]) }

func parseHex32(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 {
		return out, fmt.Errorf("bad 32-byte hex %q", s)
	}
	copy(out[:], b)
	return out, nil
}

func parseDec(s string) (*big.Int, error) {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, fmt.Errorf("bad decimal %q", s)
	}
	return v, nil
}

func toWireReport(r quorum.Report) wireReport {
	w := wireReport{
		Operator: r.Operator, SetID: r.SetID, Feed: hex32(r.Feed), Round: r.Round,
		Decimals: r.Decimals, ObservedAt: r.ObservedAt, SourceCount: r.SourceCount, SpreadBps: r.SpreadBps,
	}
	if r.Value != nil {
		w.Value = r.Value.String()
	}
	if r.S != nil && r.E != nil {
		w.S, w.E = hexInt(r.S), hexInt(r.E)
	}
	return w
}

func (w wireReport) toReport() (quorum.Report, error) {
	feed, err := parseHex32(w.Feed)
	if err != nil {
		return quorum.Report{}, err
	}
	v, err := parseDec(w.Value)
	if err != nil {
		return quorum.Report{}, err
	}
	s, err := parseHexInt(w.S)
	if err != nil {
		return quorum.Report{}, err
	}
	e, err := parseHexInt(w.E)
	if err != nil {
		return quorum.Report{}, err
	}
	return quorum.Report{
		Operator: w.Operator, SetID: w.SetID, Feed: feed, Round: w.Round, Value: v, Decimals: w.Decimals,
		ObservedAt: w.ObservedAt, SourceCount: w.SourceCount, SpreadBps: w.SpreadBps, S: s, E: e,
	}, nil
}

func toWireProposal(p *quorum.Proposal) wireProposal {
	w := wireProposal{SetID: p.SetID, Feed: hex32(p.Feed), Round: p.Round, IssuedAt: p.IssuedAt, Leader: p.Leader}
	for _, r := range p.Reports {
		w.Reports = append(w.Reports, toWireReport(r))
	}
	return w
}

func (w wireProposal) toProposal() (*quorum.Proposal, error) {
	feed, err := parseHex32(w.Feed)
	if err != nil {
		return nil, err
	}
	p := &quorum.Proposal{SetID: w.SetID, Feed: feed, Round: w.Round, IssuedAt: w.IssuedAt, Leader: w.Leader}
	for _, wr := range w.Reports {
		r, err := wr.toReport()
		if err != nil {
			return nil, err
		}
		p.Reports = append(p.Reports, r)
	}
	return p, nil
}

func toWireSig(s quorum.Signature) wireSig {
	return wireSig{Operator: s.Operator, S: hexInt(s.S), E: hexInt(s.E)}
}

func (w wireSig) toSig() (quorum.Signature, error) {
	s, err := parseHexInt(w.S)
	if err != nil {
		return quorum.Signature{}, err
	}
	e, err := parseHexInt(w.E)
	if err != nil {
		return quorum.Signature{}, err
	}
	return quorum.Signature{Operator: w.Operator, S: s, E: e}, nil
}

func toWireCert(c *quorum.Certificate) wireCert {
	a := c.Attestation
	w := wireCert{
		SetID: a.OperatorSetID, Feed: hex32(a.FeedID), Round: a.RoundID, Value: a.Value.String(),
		Decimals: a.Decimals, ObservedAt: a.ObservedAt, IssuedAt: a.IssuedAt, ValidUntil: a.ValidUntil,
		SourceCount: a.SourceCount, SpreadBps: a.SpreadBps,
	}
	for _, s := range c.Signatures {
		w.Signatures = append(w.Signatures, toWireSig(s))
	}
	return w
}

func (w wireCert) toCert() (*quorum.Certificate, error) {
	feed, err := parseHex32(w.Feed)
	if err != nil {
		return nil, err
	}
	v, err := parseDec(w.Value)
	if err != nil {
		return nil, err
	}
	c := &quorum.Certificate{Attestation: attest.Attestation{
		Version: attest.Version, FeedID: feed, Value: v, Decimals: w.Decimals, ObservedAt: w.ObservedAt,
		IssuedAt: w.IssuedAt, ValidUntil: w.ValidUntil, RoundID: w.Round, SourceCount: w.SourceCount,
		SpreadBps: w.SpreadBps, OperatorSetID: w.SetID,
	}}
	for _, ws := range w.Signatures {
		s, err := ws.toSig()
		if err != nil {
			return nil, err
		}
		c.Signatures = append(c.Signatures, s)
	}
	return c, nil
}
