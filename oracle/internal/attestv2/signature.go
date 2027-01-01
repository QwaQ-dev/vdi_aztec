package attestv2

import (
	"errors"
	"math/big"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

const (
	// SchnorrDSTText is packed little-endian into one BN254 field and hashed
	// with the pinned Poseidon2 implementation to produce SchnorrDST.
	SchnorrDSTText = "vdi_attest_v2_schnorr"
	NonceDomainV2  = "VDI-SCHNORR-NONCE-V2"
)

var schnorrDST = deriveDST(SchnorrDSTText)

// SchnorrChallengeDST returns a copy of the fixed V2 challenge domain separator.
func SchnorrChallengeDST() *big.Int { return new(big.Int).Set(schnorrDST) }

// deriveDST mirrors the frozen Noir packing convention: UTF-8 bytes are packed little-endian
// into one field, then Poseidon2-hashed as a one-element input.
func deriveDST(s string) *big.Int {
	b := []byte(s)
	if len(b) == 0 || len(b) > 31 {
		panic("attestv2: DST text must contain 1..31 bytes")
	}
	rev := make([]byte, len(b))
	for i := range b {
		rev[len(b)-1-i] = b[i]
	}
	packed := new(big.Int).SetBytes(rev)
	return attest.Poseidon2Hash([]*big.Int{packed})
}

// Signature is s || e, each scalar encoded as 32-byte big-endian.
type Signature [64]byte

func SignDigest(secretKey, digest *big.Int) (Signature, error) {
	var sig Signature
	if secretKey == nil || secretKey.Sign() <= 0 || digest == nil || digest.Sign() < 0 || digest.Cmp(attest.FieldR) >= 0 {
		return sig, errors.New("attestv2: digest is not a BN254 field element")
	}
	s, e, err := attest.SchnorrSignWithDST(secretKey, digest, schnorrDST, NonceDomainV2)
	if err != nil {
		return sig, err
	}
	s.FillBytes(sig[:32])
	e.FillBytes(sig[32:])
	return sig, nil
}

func VerifyDigest(publicKey attest.Point, digest *big.Int, sig Signature) bool {
	if digest == nil || digest.Sign() < 0 || digest.Cmp(attest.FieldR) >= 0 {
		return false
	}
	s := new(big.Int).SetBytes(sig[:32])
	e := new(big.Int).SetBytes(sig[32:])
	return attest.SchnorrVerifyWithDST(publicKey, s, e, digest, schnorrDST)
}

// PublicKeyBytes returns x || y, each coordinate encoded as 32-byte big-endian.
func PublicKeyBytes(publicKey attest.Point) ([64]byte, error) {
	var out [64]byte
	if publicKey.Inf || !publicKey.OnCurve() {
		return out, errors.New("attestv2: invalid Grumpkin public key")
	}
	publicKey.X.FillBytes(out[:32])
	publicKey.Y.FillBytes(out[32:])
	return out, nil
}
