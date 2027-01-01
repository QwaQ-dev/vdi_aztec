package attest

import (
	"crypto/sha256"
	"errors"
	"math/big"
)

// challenge = Poseidon2(DST, R.x, pk.x, pk.y, msg)  (5 inputs), as in noir-lang/schnorr v0.4.0.
func challenge(rx *big.Int, pk Point, msg, dst *big.Int) *big.Int {
	return Poseidon2Hash([]*big.Int{dst, rx, pk.X, pk.Y, msg})
}

// SchnorrPublicKey returns sk*G.
func SchnorrPublicKey(sk *big.Int) Point { return Generator().Mul(sk) }

func pad32(x *big.Int) []byte {
	b := x.Bytes()
	out := make([]byte, 32)
	copy(out[32-len(b):], b)
	return out
}

// SchnorrVerifyWithDST verifies a Grumpkin Schnorr signature using an explicit
// challenge domain separator. It is intended for protocol-version separation.
func SchnorrVerifyWithDST(pk Point, s, e, msg, dst *big.Int) bool {
	if dst == nil || pk.Inf || pk.X == nil || pk.Y == nil || pk.X.Sign() < 0 || pk.Y.Sign() < 0 || pk.X.Cmp(FieldR) >= 0 || pk.Y.Cmp(FieldR) >= 0 || !pk.OnCurve() || s.Sign() == 0 || e.Sign() == 0 || s.Sign() < 0 || e.Sign() < 0 {
		return false
	}
	if s.Cmp(GrumpkinOrder) >= 0 || e.Cmp(FieldR) >= 0 {
		return false
	}
	r := Generator().Mul(s).Add(pk.Mul(e))
	if r.Inf {
		return false
	}
	return challenge(r.X, pk, msg, dst).Cmp(e) == 0
}

// SchnorrSignWithDST is a deterministic, non-constant-time reference signer.
// It MUST NOT be used for production secret keys.
func SchnorrSignWithDST(sk, msg, dst *big.Int, nonceDomain string) (s, e *big.Int, err error) {
	if dst == nil || nonceDomain == "" || sk.Sign() <= 0 || sk.Cmp(GrumpkinOrder) >= 0 {
		return nil, nil, errors.New("attest: invalid V2 Schnorr signing input")
	}
	pk := SchnorrPublicKey(sk)
	for ctr := byte(0); ctr < 255; ctr++ {
		h := sha256.New()
		h.Write([]byte(nonceDomain))
		h.Write([]byte{0})
		h.Write(pad32(sk))
		h.Write(pad32(msg))
		h.Write([]byte{ctr})
		k := new(big.Int).SetBytes(h.Sum(nil))
		k.Mod(k, GrumpkinOrder)
		if k.Sign() == 0 {
			continue
		}
		r := Generator().Mul(k)
		e = challenge(r.X, pk, msg, dst)
		s = new(big.Int).Mul(e, sk)
		s.Sub(k, s)
		s.Mod(s, GrumpkinOrder)
		if s.Sign() != 0 && e.Sign() != 0 {
			return s, e, nil
		}
	}
	return nil, nil, errors.New("attest: could not derive V2 nonce")
}
