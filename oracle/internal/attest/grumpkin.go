package attest

import "math/big"

// Grumpkin: y^2 = x^3 - 17 over FieldR (BN254 scalar field).
// Group order is the BN254 base field modulus.
var GrumpkinOrder, _ = new(big.Int).SetString("30644e72e131a029b85045b68181585d97816a916871ca8d3c208c16d87cfd47", 16)

type Point struct {
	X, Y *big.Int
	Inf  bool
}

var grumpkinG = Point{X: big.NewInt(1)}

func init() {
	// y = sqrt(-16); the generator uses the root that Barretenberg/Noir use.
	// Noir's EmbeddedCurvePoint::generator() y coordinate:
	y, _ := new(big.Int).SetString("2cf135e7506a45d632d270d45f1181294833fc48d823f272c", 16)
	grumpkinG.Y = y
}

func Generator() Point {
	return Point{X: new(big.Int).Set(grumpkinG.X), Y: new(big.Int).Set(grumpkinG.Y)}
}

func (p Point) OnCurve() bool {
	if p.Inf {
		return true
	}
	l := mod(new(big.Int).Mul(p.Y, p.Y))
	r := new(big.Int).Mul(p.X, p.X)
	r.Mul(r, p.X)
	r.Sub(r, big.NewInt(17))
	return l.Cmp(mod(r)) == 0
}

func inv(x *big.Int) *big.Int { return new(big.Int).ModInverse(x, FieldR) }

func (p Point) Neg() Point {
	if p.Inf {
		return p
	}
	return Point{X: p.X, Y: mod(new(big.Int).Neg(p.Y))}
}

func (p Point) Add(q Point) Point {
	if p.Inf {
		return q
	}
	if q.Inf {
		return p
	}
	var lam *big.Int
	if p.X.Cmp(q.X) == 0 {
		if p.Y.Cmp(q.Y) != 0 || p.Y.Sign() == 0 {
			return Point{Inf: true}
		}
		num := mod(new(big.Int).Mul(big.NewInt(3), new(big.Int).Mul(p.X, p.X)))
		den := mod(new(big.Int).Mul(big.NewInt(2), p.Y))
		lam = mod(new(big.Int).Mul(num, inv(den)))
	} else {
		num := mod(new(big.Int).Sub(q.Y, p.Y))
		den := mod(new(big.Int).Sub(q.X, p.X))
		lam = mod(new(big.Int).Mul(num, inv(den)))
	}
	x := new(big.Int).Mul(lam, lam)
	x.Sub(x, p.X)
	x.Sub(x, q.X)
	mod(x)
	y := new(big.Int).Sub(p.X, x)
	y.Mul(y, lam)
	y.Sub(y, p.Y)
	mod(y)
	return Point{X: x, Y: y}
}

// Mul is a plain double-and-add (not constant time; fine for tests and the PoC signer
// only if keys are not exposed to timing attacks - see README limitations).
func (p Point) Mul(k *big.Int) Point {
	res := Point{Inf: true}
	add := p
	kk := new(big.Int).Mod(k, GrumpkinOrder)
	for i := 0; i < kk.BitLen(); i++ {
		if kk.Bit(i) == 1 {
			res = res.Add(add)
		}
		add = add.Add(add)
	}
	return res
}
