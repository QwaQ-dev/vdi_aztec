package attest

import "math/big"

// FieldR is the BN254 scalar field modulus = Noir's Field = Grumpkin's base field.
var FieldR, _ = new(big.Int).SetString("30644e72e131a029b85045b68181585d2833e84879b9709143e1f593f0000001", 16)

var (
	p2Diag [4]*big.Int
	p2RC   [64][4]*big.Int
)

func init() {
	for i, h := range poseidon2DiagMinusOneHex {
		p2Diag[i], _ = new(big.Int).SetString(h, 16)
	}
	for r := range poseidon2RoundConstantsHex {
		for j, h := range poseidon2RoundConstantsHex[r] {
			p2RC[r][j], _ = new(big.Int).SetString(h, 16)
		}
	}
}

func mod(x *big.Int) *big.Int { return x.Mod(x, FieldR) }

func sbox(x *big.Int) *big.Int {
	x2 := mod(new(big.Int).Mul(x, x))
	x4 := mod(new(big.Int).Mul(x2, x2))
	return mod(new(big.Int).Mul(x, x4))
}

// external layer: M4 from the Poseidon2 paper, same operation order as Barretenberg.
func mulExternal(s *[4]*big.Int) {
	add := func(a, b *big.Int) *big.Int { return mod(new(big.Int).Add(a, b)) }
	t0 := add(s[0], s[1])
	t1 := add(s[2], s[3])
	t2 := add(add(s[1], s[1]), t1)
	t3 := add(add(s[3], s[3]), t0)
	t4 := add(t1, t1)
	t4 = add(t4, t4)
	t4 = add(t4, t3)
	t5 := add(t0, t0)
	t5 = add(t5, t5)
	t5 = add(t5, t2)
	t6 := add(t3, t5)
	t7 := add(t2, t4)
	s[0], s[1], s[2], s[3] = t6, t5, t7, t4
}

func mulInternal(s *[4]*big.Int) {
	sum := new(big.Int)
	for i := 0; i < 4; i++ {
		sum.Add(sum, s[i])
	}
	mod(sum)
	for i := 0; i < 4; i++ {
		v := new(big.Int).Mul(s[i], p2Diag[i])
		v.Add(v, sum)
		s[i] = mod(v)
	}
}

func p2Permute(in [4]*big.Int) [4]*big.Int {
	var s [4]*big.Int
	for i := range s {
		s[i] = new(big.Int).Set(in[i])
	}
	mulExternal(&s)
	for r := 0; r < 4; r++ {
		for j := 0; j < 4; j++ {
			s[j] = sbox(mod(new(big.Int).Add(s[j], p2RC[r][j])))
		}
		mulExternal(&s)
	}
	for r := 4; r < 60; r++ {
		s[0] = sbox(mod(new(big.Int).Add(s[0], p2RC[r][0])))
		mulInternal(&s)
	}
	for r := 60; r < 64; r++ {
		for j := 0; j < 4; j++ {
			s[j] = sbox(mod(new(big.Int).Add(s[j], p2RC[r][j])))
		}
		mulExternal(&s)
	}
	return s
}

// Poseidon2Hash mirrors noir-lang/poseidon `Poseidon2::hash(input, input.len())`:
// rate 3, capacity element = len << 64, one extra permutation unless the input
// is a non-empty multiple of 3.
func Poseidon2Hash(in []*big.Int) *big.Int {
	n := len(in)
	var s [4]*big.Int
	for i := range s {
		s[i] = new(big.Int)
	}
	s[3].Lsh(big.NewInt(int64(n)), 64)
	mod(s[3])
	for i := 0; i < n/3; i++ {
		for j := 0; j < 3; j++ {
			s[j] = mod(new(big.Int).Add(s[j], in[i*3+j]))
		}
		s = p2Permute(s)
	}
	if extra := n % 3; extra != 0 {
		start := n - extra
		for j := 0; j < extra; j++ {
			s[j] = mod(new(big.Int).Add(s[j], in[start+j]))
		}
	}
	if n == 0 || n%3 != 0 {
		s = p2Permute(s)
	}
	return s[0]
}
