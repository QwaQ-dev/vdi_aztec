package attest

import (
	"testing"
)

func TestGeneratorOnCurveAndOrder(t *testing.T) {
	g := Generator()
	if !g.OnCurve() {
		t.Fatal("generator not on curve")
	}
	if !g.Mul(GrumpkinOrder).Inf {
		t.Fatal("order * G != infinity")
	}
}
