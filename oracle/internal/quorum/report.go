package quorum

import (
	"encoding/binary"
	"fmt"
	"math/big"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

const (
	reportVersion = 1
	ReportLen     = 92
)

// "VDI-REPORT-V1" zero-padded to 16 bytes. Different from the attestation domain, and the
// message is 92 bytes (3 fields) vs 107 bytes (4 fields), so a report signature can never
// be replayed as an attestation signature.
var reportDomain = [16]byte{'V', 'D', 'I', '-', 'R', 'E', 'P', 'O', 'R', 'T', '-', 'V', '1'}

var maxU128 = new(big.Int).Lsh(big.NewInt(1), 128)

// Report is one operator's independent, signed observation for a round.
type Report struct {
	Operator    uint8
	SetID       uint32
	Feed        [32]byte
	Round       uint64
	Value       *big.Int // u128, scaled by 10^Decimals
	Decimals    uint8
	ObservedAt  uint64
	SourceCount uint8
	SpreadBps   uint32

	S, E *big.Int
}

func (r *Report) Encode() ([]byte, error) {
	if r.Value == nil || r.Value.Sign() <= 0 || r.Value.Cmp(maxU128) >= 0 {
		return nil, fmt.Errorf("%w: value out of range", ErrBadReport)
	}
	if r.SourceCount == 0 {
		return nil, fmt.Errorf("%w: source_count == 0", ErrBadReport)
	}
	b := make([]byte, 0, ReportLen)
	b = append(b, reportDomain[:]...)
	b = append(b, reportVersion, r.Operator)
	b = binary.BigEndian.AppendUint32(b, r.SetID)
	b = append(b, r.Feed[:]...)
	b = binary.BigEndian.AppendUint64(b, r.Round)
	v := make([]byte, 16)
	r.Value.FillBytes(v)
	b = append(b, v...)
	b = append(b, r.Decimals)
	b = binary.BigEndian.AppendUint64(b, r.ObservedAt)
	b = append(b, r.SourceCount)
	b = binary.BigEndian.AppendUint32(b, r.SpreadBps)
	if len(b) != ReportLen {
		return nil, fmt.Errorf("quorum: internal error, report len %d", len(b))
	}
	return b, nil
}

func (r *Report) Digest() (*big.Int, error) {
	b, err := r.Encode()
	if err != nil {
		return nil, err
	}
	return attest.Poseidon2Hash(attest.Pack31(b)), nil
}

// SignReport fills r.S / r.E with the operator's Schnorr signature and self-verifies.
func SignReport(sk *big.Int, r *Report) error {
	d, err := r.Digest()
	if err != nil {
		return err
	}
	s, e, err := attest.SchnorrSign(sk, d)
	if err != nil {
		return err
	}
	if !attest.SchnorrVerify(attest.SchnorrPublicKey(sk), s, e, d) {
		return fmt.Errorf("%w: self-verification failed", ErrBadSignature)
	}
	r.S, r.E = s, e
	return nil
}

// Verify checks the report signature against the operator's key in the set.
func (r *Report) Verify(set *Set) error {
	op, ok := set.Get(r.Operator)
	if !ok {
		return fmt.Errorf("%w: %d", ErrUnknownOperator, r.Operator)
	}
	if r.S == nil || r.E == nil {
		return fmt.Errorf("%w: operator %d: missing signature", ErrBadSignature, r.Operator)
	}
	d, err := r.Digest()
	if err != nil {
		return err
	}
	if !attest.SchnorrVerify(op.PK, r.S, r.E, d) {
		return fmt.Errorf("%w: report of operator %d", ErrBadSignature, r.Operator)
	}
	return nil
}
