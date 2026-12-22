// Package vdiclient is the consumer side of the VDI quorum: the JSON format an operator
// serves, a verifier that trusts nothing but the operator set, and a client that asks
// several operators and returns the freshest attestation that really verifies.
//
// The operator set (ids, public keys, threshold) must come from a source YOU trust (a file
// shipped with your app, a contract, a signed release) - never from the same server that
// serves the attestation.
package vdiclient

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

var (
	ErrMismatch = errors.New("vdiclient: response fields do not match the signed payload")
	ErrExpired  = errors.New("vdiclient: attestation expired")
	ErrNoResult = errors.New("vdiclient: no operator returned a verifiable attestation")
)

type Signature struct {
	SignerID uint8  `json:"signer_id"`
	S        string `json:"s"`
	E        string `json:"e"`
}

// Attestation is the REST representation of a quorum certificate. The first block keeps
// every field of the old single-signer format, so existing JSON parsers keep working.
type Attestation struct {
	Feed          string `json:"feed"`
	Group         string `json:"group,omitempty"`
	Value         string `json:"value"`
	Decimals      uint8  `json:"decimals"`
	RoundID       uint64 `json:"round_id"`
	ObservedAt    uint64 `json:"observed_at"`
	IssuedAt      uint64 `json:"issued_at"`
	ValidUntil    uint64 `json:"valid_until"`
	OperatorSetID uint32 `json:"operator_set_id"`
	PayloadHex    string `json:"payload_hex"`
	DigestHex     string `json:"digest_hex"`

	// Legacy single-signature fields: the signature of the lowest signer id, present ONLY
	// so old parsers do not break. It proves nothing on its own - a consumer must verify
	// Signatures against the operator set. The set id differs from any single-signer set,
	// so an old verifier fails closed.
	S string `json:"s"`
	E string `json:"e"`

	// Quorum fields.
	SourceCount uint8       `json:"source_count"`
	SpreadBps   uint32      `json:"spread_bps"`
	Threshold   int         `json:"threshold"` // informational: verifiers use their own set
	Signatures  []Signature `json:"signatures"`
}

func hexInt(x *big.Int) string { return fmt.Sprintf("0x%064x", x) }

func parseHexInt(s string) (*big.Int, error) {
	s = strings.TrimPrefix(s, "0x")
	v, ok := new(big.Int).SetString(s, 16)
	if !ok {
		return nil, fmt.Errorf("not a hex integer: %q", s)
	}
	return v, nil
}

// FromCertificate renders a certificate for the REST API.
func FromCertificate(feed, group string, threshold int, c *quorum.Certificate) (*Attestation, error) {
	a := &c.Attestation
	payload, err := a.Encode()
	if err != nil {
		return nil, err
	}
	digest, err := attest.Digest(payload)
	if err != nil {
		return nil, err
	}
	out := &Attestation{
		Feed: feed, Group: group, Value: a.Value.String(), Decimals: a.Decimals, RoundID: a.RoundID,
		ObservedAt: a.ObservedAt, IssuedAt: a.IssuedAt, ValidUntil: a.ValidUntil, OperatorSetID: a.OperatorSetID,
		PayloadHex: hex.EncodeToString(payload), DigestHex: hexInt(digest),
		SourceCount: a.SourceCount, SpreadBps: a.SpreadBps, Threshold: threshold,
	}
	for _, s := range c.Signatures {
		out.Signatures = append(out.Signatures, Signature{SignerID: s.Operator, S: hexInt(s.S), E: hexInt(s.E)})
	}
	if len(out.Signatures) > 0 {
		out.S, out.E = out.Signatures[0].S, out.Signatures[0].E
	}
	return out, nil
}

// certificate rebuilds the signed object from the response and refuses any response whose
// human-readable fields disagree with the payload that was actually signed.
func (a *Attestation) certificate() (*quorum.Certificate, error) {
	value, ok := new(big.Int).SetString(a.Value, 10)
	if !ok {
		return nil, fmt.Errorf("%w: value", ErrMismatch)
	}
	att := attest.Attestation{
		Version: attest.Version, FeedID: attest.FeedID(a.Feed), Value: value, Decimals: a.Decimals,
		ObservedAt: a.ObservedAt, IssuedAt: a.IssuedAt, ValidUntil: a.ValidUntil, RoundID: a.RoundID,
		SourceCount: a.SourceCount, SpreadBps: a.SpreadBps, OperatorSetID: a.OperatorSetID,
	}
	payload, err := att.Encode()
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(a.PayloadHex, hex.EncodeToString(payload)) {
		return nil, fmt.Errorf("%w: payload_hex", ErrMismatch)
	}
	digest, err := attest.Digest(payload)
	if err != nil {
		return nil, err
	}
	if got, err := parseHexInt(a.DigestHex); err != nil || got.Cmp(digest) != 0 {
		return nil, fmt.Errorf("%w: digest_hex", ErrMismatch)
	}
	c := &quorum.Certificate{Attestation: att}
	for _, s := range a.Signatures {
		sv, err1 := parseHexInt(s.S)
		ev, err2 := parseHexInt(s.E)
		if err := errors.Join(err1, err2); err != nil {
			return nil, fmt.Errorf("%w: signature of %d", ErrMismatch, s.SignerID)
		}
		c.Signatures = append(c.Signatures, quorum.Signature{Operator: s.SignerID, S: sv, E: ev})
	}
	return c, nil
}

// Verify checks, against the operator set you trust: field/payload consistency, the
// operator set id, signer membership and uniqueness, every signature, and the threshold.
// It does not look at freshness; see CheckFresh.
func (a *Attestation) Verify(set *quorum.Set) error {
	c, err := a.certificate()
	if err != nil {
		return err
	}
	return quorum.VerifyCertificate(set, c)
}

func (a *Attestation) CheckFresh(now time.Time) error {
	if uint64(now.Unix()) > a.ValidUntil {
		return fmt.Errorf("%w: valid_until %d", ErrExpired, a.ValidUntil)
	}
	return nil
}

// Client asks several operators and trusts none of them: every answer is verified against
// Set. Any single honest, reachable operator is enough to get a fresh result.
type Client struct {
	Set       *quorum.Set
	Endpoints []string // base URLs of operators' public API
	HTTP      *http.Client
	Now       func() time.Time
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Client) get(ctx context.Context, endpoint, path string) (*Attestation, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(endpoint, "/")+path, nil)
	if err != nil {
		return nil, err
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: status %d", endpoint, resp.StatusCode)
	}
	var a Attestation
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&a); err != nil {
		return nil, fmt.Errorf("%s: %w", endpoint, err)
	}
	return &a, nil
}

func (c *Client) fetch(ctx context.Context, feed, target string) (*Attestation, error) {
	if c.Set == nil || len(c.Endpoints) == 0 {
		return nil, errors.New("vdiclient: Set and Endpoints are required")
	}
	type res struct {
		a   *Attestation
		err error
	}
	out := make([]res, len(c.Endpoints))
	var wg sync.WaitGroup
	for i, ep := range c.Endpoints {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, err := c.get(ctx, ep, "/v1/attestations/"+feed+"/"+target)
			if err == nil && a.Feed != feed {
				err = fmt.Errorf("%s: answered for feed %q", ep, a.Feed)
			}
			if err == nil {
				err = a.Verify(c.Set)
			}
			if err == nil {
				err = a.CheckFresh(c.now())
			}
			out[i] = res{a, err}
		}()
	}
	wg.Wait()

	var best *Attestation
	var errs []error
	for _, r := range out {
		if r.err != nil {
			errs = append(errs, r.err)
			continue
		}
		if best == nil || r.a.RoundID > best.RoundID {
			best = r.a
		}
	}
	if best == nil {
		return nil, fmt.Errorf("%w: %w", ErrNoResult, errors.Join(errs...))
	}
	return best, nil
}

// Latest returns the freshest verified, unexpired attestation for a feed.
func (c *Client) Latest(ctx context.Context, feed string) (*Attestation, error) {
	return c.fetch(ctx, feed, "latest")
}

// CapsuleFields lays a response out as the 132 hex Fields the consumer contract's
// QuorumCapsule expects (payload bytes, operator keys, the three lowest-index signatures).
// The response is fully verified against the trusted set first. The operator keys come from
// YOUR set, never from the server; the contract checks them against its stored commitment.
func (a *Attestation) CapsuleFields(set *quorum.Set) ([]string, error) {
	c, err := a.certificate()
	if err != nil {
		return nil, err
	}
	fields, err := quorum.CapsuleFields(set, c)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = hexInt(f)
	}
	return out, nil
}
