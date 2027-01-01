// genkey generates a fresh operator key for VDI (Schnorr over Grumpkin).
//
// Run from the oracle/ directory:
//
//	go run ./cmd/genkey
//
// The secret key line goes to stdout, the public key to stderr, so you can do
//
//	go run ./cmd/genkey > /tmp/vdi_key.env
//
// and still see the public key in the terminal. Put the secret into oracle/.env
// (replace the old VDI_OPERATOR_SK line), then delete the temp file.
// NEVER paste the secret into chats, issues or commits.
package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"os"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
)

func fail(err error) {
	fmt.Fprintln(os.Stderr, "genkey:", err)
	os.Exit(1)
}

func main() {
	// sk uniformly in [1, n-1], n = Grumpkin group order
	max := new(big.Int).Sub(attest.GrumpkinOrder, big.NewInt(1))
	sk, err := rand.Int(rand.Reader, max) // [0, n-2]
	if err != nil {
		fail(err)
	}
	sk.Add(sk, big.NewInt(1)) // [1, n-1]

	pk := attest.SchnorrPublicKey(sk)
	if pk.Inf || !pk.OnCurve() {
		fail(fmt.Errorf("derived public key is invalid"))
	}

	// self-check with the same code the oracle uses
	msg := big.NewInt(42)
	sig, err := attestv2.SignDigest(sk, msg)
	if err != nil {
		fail(err)
	}
	if !attestv2.VerifyDigest(pk, msg, sig) {
		fail(fmt.Errorf("self-verification failed"))
	}

	fmt.Printf("VDI_OPERATOR_SK=0x%064x\n", sk)
	fmt.Fprintf(os.Stderr, "PUBKEY_X=0x%064x\n", pk.X)
	fmt.Fprintf(os.Stderr, "PUBKEY_Y=0x%064x\n", pk.Y)
}
