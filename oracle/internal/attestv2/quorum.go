package attestv2

import (
	"errors"
	"fmt"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

const MaxOperators = 256

type Operator struct{ PublicKey attest.Point }

type OperatorSet struct {
	ID            uint32
	NetworkID     [32]byte
	Threshold     uint16
	AllowedSuites []uint8
	Operators     []Operator // stable index order; bitmap indices refer to this order
}

type QuorumCertificate struct {
	Header       Header
	SignerBitmap []byte
	Signatures   []Signature // one per set bit, ascending operator index
}

func (s OperatorSet) Validate() error {
	n := len(s.Operators)
	if n == 0 || n > MaxOperators {
		return fmt.Errorf("attestv2: operator count must be 1..%d", MaxOperators)
	}
	if s.Threshold == 0 || int(s.Threshold) > n {
		return errors.New("attestv2: invalid quorum threshold")
	}
	if len(s.AllowedSuites) == 0 {
		return errors.New("attestv2: operator set must allow at least one signature suite")
	}
	for i, suite := range s.AllowedSuites {
		if suite != SuiteGrumpkin && suite != SuiteMLDSA65 {
			return fmt.Errorf("attestv2: unknown allowed suite 0x%02x", suite)
		}
		for j := 0; j < i; j++ {
			if s.AllowedSuites[j] == suite {
				return errors.New("attestv2: duplicate allowed suite")
			}
		}
	}
	seen := make(map[string]struct{}, n)
	for i, op := range s.Operators {
		p := op.PublicKey
		if p.Inf || p.X == nil || p.Y == nil || p.X.Sign() < 0 || p.Y.Sign() < 0 || p.X.Cmp(attest.FieldR) >= 0 || p.Y.Cmp(attest.FieldR) >= 0 || !p.OnCurve() {
			return fmt.Errorf("attestv2: operator %d has invalid public key", i)
		}
		key := p.X.String() + ":" + p.Y.String()
		if _, ok := seen[key]; ok {
			return fmt.Errorf("attestv2: duplicate operator public key at index %d", i)
		}
		seen[key] = struct{}{}
	}
	return nil
}

func bitmapLength(operatorCount int) int      { return (operatorCount + 7) / 8 }
func bitmapHas(bitmap []byte, index int) bool { return bitmap[index/8]&(1<<uint(index%8)) != 0 }
func bitmapSet(bitmap []byte, index int)      { bitmap[index/8] |= 1 << uint(index%8) }
func bitmapCount(bitmap []byte) int {
	n := 0
	for _, b := range bitmap {
		for b != 0 {
			b &= b - 1
			n++
		}
	}
	return n
}

// EncodeCertificate emits header || fixed-width signer bitmap || signatures.
// Signature ordering is ascending operator index, with each signature s||e (64 bytes).
func EncodeCertificate(set OperatorSet, cert QuorumCertificate) ([]byte, error) {
	if err := set.Validate(); err != nil {
		return nil, err
	}
	if cert.Header.OperatorSetID != set.ID || cert.Header.NetworkID != set.NetworkID {
		return nil, errors.New("attestv2: certificate does not match operator set")
	}
	if !contains(set.AllowedSuites, cert.Header.SuiteID) {
		return nil, errors.New("attestv2: suite is not allowed by operator set")
	}
	if cert.Header.SuiteID != SuiteGrumpkin {
		return nil, errors.New("attestv2: selected signature suite is registered but not implemented")
	}
	bitmapLen := bitmapLength(len(set.Operators))
	if len(cert.SignerBitmap) != bitmapLen {
		return nil, fmt.Errorf("attestv2: signer bitmap length %d, want %d", len(cert.SignerBitmap), bitmapLen)
	}
	if len(cert.Signatures) != bitmapCount(cert.SignerBitmap) {
		return nil, errors.New("attestv2: signature count does not match signer bitmap")
	}
	if len(cert.Signatures) < int(set.Threshold) {
		return nil, errors.New("attestv2: certificate below quorum threshold")
	}
	if rem := len(set.Operators) % 8; rem != 0 && cert.SignerBitmap[bitmapLen-1]>>uint(rem) != 0 {
		return nil, errors.New("attestv2: signer bitmap has out-of-range bits")
	}
	header, err := cert.Header.Encode()
	if err != nil {
		return nil, err
	}
	digest, err := HeaderDigest(cert.Header)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, HeaderLen+bitmapLen+64*len(cert.Signatures))
	out = append(out, header...)
	out = append(out, cert.SignerBitmap...)
	last := -1
	for i, sig := range cert.Signatures {
		// Each signature maps to the next set bit. This makes duplicate/reordered
		// signer identities impossible to hide in the variable-length certificate.
		index := nextSigner(cert.SignerBitmap, last+1)
		if index < 0 {
			return nil, errors.New("attestv2: signature without signer bit")
		}
		if index <= last {
			return nil, errors.New("attestv2: signer indices are not strictly increasing")
		}
		if !VerifyDigest(set.Operators[index].PublicKey, digest, sig) {
			return nil, fmt.Errorf("attestv2: invalid signature at signer index %d (position %d)", index, i)
		}
		out = append(out, sig[:]...)
		last = index
	}
	return out, nil
}

func nextSigner(bitmap []byte, start int) int {
	for i := start; i < len(bitmap)*8; i++ {
		if bitmapHas(bitmap, i) {
			return i
		}
	}
	return -1
}

func DecodeCertificate(set OperatorSet, encoded []byte) (QuorumCertificate, error) {
	var cert QuorumCertificate
	if err := set.Validate(); err != nil {
		return cert, err
	}
	bitmapLen := bitmapLength(len(set.Operators))
	if len(encoded) < HeaderLen+bitmapLen {
		return cert, errors.New("attestv2: truncated certificate")
	}
	h, err := Decode(encoded[:HeaderLen])
	if err != nil {
		return cert, err
	}
	if h.OperatorSetID != set.ID || h.NetworkID != set.NetworkID {
		return cert, errors.New("attestv2: certificate does not match operator set")
	}
	bitmap := append([]byte(nil), encoded[HeaderLen:HeaderLen+bitmapLen]...)
	if rem := len(set.Operators) % 8; rem != 0 && bitmap[bitmapLen-1]>>uint(rem) != 0 {
		return cert, errors.New("attestv2: signer bitmap has out-of-range bits")
	}
	count := bitmapCount(bitmap)
	if count < int(set.Threshold) {
		return cert, errors.New("attestv2: certificate below quorum threshold")
	}
	wantLen := HeaderLen + bitmapLen + count*64
	if len(encoded) != wantLen {
		return cert, fmt.Errorf("attestv2: certificate length %d, want %d", len(encoded), wantLen)
	}
	cert.Header = h
	cert.SignerBitmap = bitmap
	cert.Signatures = make([]Signature, count)
	offset := HeaderLen + bitmapLen
	for i := range cert.Signatures {
		copy(cert.Signatures[i][:], encoded[offset:offset+64])
		offset += 64
	}
	return cert, nil
}

// VerifyCertificate validates set binding, header policy, bitmap, and every
// selected operator signature over one identical V2 header digest.
func VerifyCertificate(set OperatorSet, cert QuorumCertificate, policy ValidationPolicy) error {
	if err := set.Validate(); err != nil {
		return err
	}
	if cert.Header.OperatorSetID != set.ID || cert.Header.NetworkID != set.NetworkID {
		return errors.New("attestv2: certificate does not match operator set")
	}
	if cert.Header.SuiteID != SuiteGrumpkin {
		return errors.New("attestv2: selected signature suite is registered but not implemented")
	}
	if err := cert.Header.Validate(policy); err != nil {
		return err
	}
	if !contains(set.AllowedSuites, cert.Header.SuiteID) {
		return errors.New("attestv2: suite is not allowed by operator set")
	}
	bitmapLen := bitmapLength(len(set.Operators))
	if len(cert.SignerBitmap) != bitmapLen {
		return errors.New("attestv2: invalid signer bitmap length")
	}
	if rem := len(set.Operators) % 8; rem != 0 && cert.SignerBitmap[bitmapLen-1]>>uint(rem) != 0 {
		return errors.New("attestv2: signer bitmap has out-of-range bits")
	}
	if bitmapCount(cert.SignerBitmap) != len(cert.Signatures) {
		return errors.New("attestv2: signature count does not match signer bitmap")
	}
	if len(cert.Signatures) < int(set.Threshold) {
		return errors.New("attestv2: certificate below quorum threshold")
	}
	digest, err := HeaderDigest(cert.Header)
	if err != nil {
		return err
	}
	pos := 0
	for index := 0; index < len(set.Operators); index++ {
		if !bitmapHas(cert.SignerBitmap, index) {
			continue
		}
		if pos >= len(cert.Signatures) {
			return errors.New("attestv2: missing signer signature")
		}
		if !VerifyDigest(set.Operators[index].PublicKey, digest, cert.Signatures[pos]) {
			return fmt.Errorf("attestv2: invalid signature for operator index %d", index)
		}
		pos++
	}
	return nil
}
