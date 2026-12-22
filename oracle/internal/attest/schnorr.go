package attest

import (
	"crypto/sha256"
	"errors"
	"math/big"
)

// SchnorrDST is poseidon2_hash("schnorr_grumpkin_poseidon2" packed little-endian into one field),
// pinned by noir-lang/schnorr as SCHNORR_CHALLENGE_DST.
var SchnorrDST, _ = new(big.Int).SetString("024c76938ed06b8ec1d9094b1013d190baa4011372f0604643bda812a63b832e", 16)

// challenge = Poseidon2(DST, R.x, pk.x, pk.y, msg)  (5 inputs), as in noir-lang/schnorr v0.4.0.
func challenge(rx *big.Int, pk Point, msg *big.Int) *big.Int {
	return Poseidon2Hash([]*big.Int{SchnorrDST, rx, pk.X, pk.Y, msg})
}

// SchnorrVerify checks R = s*G + e*P, e == H(DST, R.x, P.x, P.y, msg).
// s and e are the integers lo + hi*2^128 of the signature scalars.
func SchnorrVerify(pk Point, s, e, msg *big.Int) bool {
	if pk.Inf || !pk.OnCurve() || s.Sign() == 0 || e.Sign() == 0 {
		return false
	}
	r := Generator().Mul(s).Add(pk.Mul(e))
	if r.Inf {
		return false
	}
	return challenge(r.X, pk, msg).Cmp(new(big.Int).Mod(e, FieldR)) == 0
}

// SchnorrPublicKey returns sk*G.
func SchnorrPublicKey(sk *big.Int) Point { return Generator().Mul(sk) }

// SchnorrSign signs msg (a Field element). The nonce is derived deterministically from
// sk and msg with SHA-256 (domain separated) reduced mod the group order.
func SchnorrSign(sk, msg *big.Int) (s, e *big.Int, err error) {
	if sk.Sign() == 0 || sk.Cmp(GrumpkinOrder) >= 0 {
		return nil, nil, errors.New("attest: secret key out of range")
	}
	pk := SchnorrPublicKey(sk)
	for ctr := byte(0); ctr < 255; ctr++ {
		h := sha256.New()
		h.Write([]byte("VDI-SCHNORR-NONCE-V1"))
		h.Write(pad32(sk))
		h.Write(pad32(msg))
		h.Write([]byte{ctr})
		k := new(big.Int).SetBytes(h.Sum(nil))
		k.Mod(k, GrumpkinOrder)
		if k.Sign() == 0 {
			continue
		}
		r := Generator().Mul(k)
		e = challenge(r.X, pk, msg)
		// s = k - e*sk (mod n); e < FieldR < n so it embeds without reduction
		s = new(big.Int).Mul(e, sk)
		s.Sub(k, s)
		s.Mod(s, GrumpkinOrder)
		if s.Sign() != 0 && e.Sign() != 0 {
			return s, e, nil
		}
	}
	return nil, nil, errors.New("attest: could not derive nonce")
}

func pad32(x *big.Int) []byte {
	b := x.Bytes()
	out := make([]byte, 32)
	copy(out[32-len(b):], b)
	return out
}
