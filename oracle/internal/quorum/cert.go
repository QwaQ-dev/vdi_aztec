package quorum

import (
	"fmt"
	"sort"

	"math/big"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

// Certificate is the attestation plus >= threshold independent signatures.
type Certificate struct {
	Attestation attest.Attestation
	Signatures  []Signature // sorted by operator id
}

func checkSig(set *Set, digest *big.Int, sig Signature) error {
	op, ok := set.Get(sig.Operator)
	if !ok {
		return fmt.Errorf("%w: %d", ErrUnknownOperator, sig.Operator)
	}
	if sig.S == nil || sig.E == nil || !attest.SchnorrVerify(op.PK, sig.S, sig.E, digest) {
		return fmt.Errorf("%w: operator %d", ErrBadSignature, sig.Operator)
	}
	return nil
}

// VerifyCertificate is the Go mirror of what the Noir verifier must do: signer membership,
// uniqueness, every signature, threshold, set id binding.
func VerifyCertificate(set *Set, c *Certificate) error {
	if c.Attestation.OperatorSetID != set.ID {
		return ErrWrongSet
	}
	payload, err := c.Attestation.Encode()
	if err != nil {
		return err
	}
	digest, err := attest.Digest(payload)
	if err != nil {
		return err
	}
	seen := map[uint8]struct{}{}
	for _, sig := range c.Signatures {
		if _, dup := seen[sig.Operator]; dup {
			return fmt.Errorf("%w: %d", ErrDuplicateSignature, sig.Operator)
		}
		seen[sig.Operator] = struct{}{}
		if err := checkSig(set, digest, sig); err != nil {
			return err
		}
	}
	if len(seen) < set.Threshold {
		return fmt.Errorf("%w: %d < %d", ErrBelowThreshold, len(seen), set.Threshold)
	}
	return nil
}

// Collector is the leader-side signature accumulator for one attestation.
type Collector struct {
	set    *Set
	att    attest.Attestation
	digest *big.Int
	sigs   map[uint8]Signature
}

func NewCollector(set *Set, att *attest.Attestation) (*Collector, error) {
	if att.OperatorSetID != set.ID {
		return nil, ErrWrongSet
	}
	payload, err := att.Encode()
	if err != nil {
		return nil, err
	}
	d, err := attest.Digest(payload)
	if err != nil {
		return nil, err
	}
	return &Collector{set: set, att: *att, digest: d, sigs: map[uint8]Signature{}}, nil
}

// Add verifies and stores a signature. A second signature from the same operator is
// rejected and not counted.
func (c *Collector) Add(sig Signature) error {
	if err := checkSig(c.set, c.digest, sig); err != nil {
		return err
	}
	if _, dup := c.sigs[sig.Operator]; dup {
		return fmt.Errorf("%w: %d", ErrDuplicateSignature, sig.Operator)
	}
	c.sigs[sig.Operator] = sig
	return nil
}

func (c *Collector) Count() int { return len(c.sigs) }

// Has reports whether a valid signature from the operator is already collected.
func (c *Collector) Has(id uint8) bool { _, ok := c.sigs[id]; return ok }

func (c *Collector) Reached() bool { return len(c.sigs) >= c.set.Threshold }

func (c *Collector) Certificate() (*Certificate, error) {
	if !c.Reached() {
		return nil, fmt.Errorf("%w: %d < %d", ErrBelowThreshold, len(c.sigs), c.set.Threshold)
	}
	out := &Certificate{Attestation: c.att}
	for _, s := range c.sigs {
		out.Signatures = append(out.Signatures, s)
	}
	sort.Slice(out.Signatures, func(i, j int) bool { return out.Signatures[i].Operator < out.Signatures[j].Operator })
	return out, nil
}
