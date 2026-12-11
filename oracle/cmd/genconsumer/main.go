// genconsumer prints signed attestations used by contracts/vdi_consumer tests.
//
//	cd oracle && go run ./cmd/genconsumer
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

const base = 4_000_000_000

type vec struct {
	name       string
	round      uint64
	validUntil uint64
}

func main() {
	raw, err := os.ReadFile("../../../spec/vectors.json")
	if err != nil {
		log.Fatal(err)
	}

	var f struct {
		TestKey struct {
			Secret string `json:"secret_key"`
		} `json:"test_key"`
	}

	if err := json.Unmarshal(raw, &f); err != nil {
		log.Fatal(err)
	}

	skHex := strings.TrimPrefix(strings.Fields(f.TestKey.Secret)[0], "0x")
	sk, _ := new(big.Int).SetString(skHex, 16)

	pk := attest.SchnorrPublicKey(sk)

	vecs := []vec{
		{"R100", 100, base + 60},
		{"R101", 101, base + 60},
		{"R99", 99, base + 60},
		{"R0", 0, base + 60},
		{"SHORT", 200, base + 20},
	}

	mk := func(v vec) []byte {
		a := attest.Attestation{
			Version:       attest.Version,
			FeedID:        attest.FeedID("ETH/USD"),
			Value:         big.NewInt(320000000000),
			Decimals:      8,
			ObservedAt:    base,
			IssuedAt:      base + 3,
			ValidUntil:    v.validUntil,
			RoundID:       v.round,
			SourceCount:   3,
			SpreadBps:     12,
			OperatorSetID: 1,
		}

		p, err := a.Encode()
		if err != nil {
			log.Fatal(err)
		}

		return p
	}

	basePayload := mk(vecs[0])
	fmt.Printf("// base payload (R100)\nfn base_payload() -> [u8; 107] {\n    [")

	for i, b := range basePayload {
		if i%20 == 0 {
			fmt.Printf("\n        ")
		}
		fmt.Printf("%d, ", b)
	}
	fmt.Printf("\n    ]\n}\n\n")

	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))
	limbs := func(x *big.Int) (string, string) {
		lo := new(big.Int).And(x, mask)
		hi := new(big.Int).Rsh(x, 128)

		return fmt.Sprintf("0x%032x", lo), fmt.Sprintf("0x%032x", hi)
	}

	for _, v := range vecs {
		p := mk(v)

		// Noir tests build payloads by patching valid_until/round_id in the base one;
		// make sure that equals the real encoder output.

		q := bytes.Clone(basePayload)
		binary.BigEndian.PutUint64(q[82:90], v.validUntil)
		binary.BigEndian.PutUint64(q[90:98], v.round)
		if !bytes.Equal(p, q) {
			log.Fatalf("%s: patch offsets do not match encoder", v.name)
		}

		d, err := attest.Digest(p)
		if err != nil {
			log.Fatal(err)
		}

		s, e, err := attest.SchnorrSign(sk, d)
		if err != nil {
			log.Fatal(err)
		}

		if !attest.SchnorrVerify(pk, s, e, d) {
			log.Fatalf("%s: self-verify failed", v.name)
		}

		sLo, sHi := limbs(s)
		eLo, eHi := limbs(e)
		fmt.Printf("// %s: round=%d valid_until=%d\n", v.name, v.round, v.validUntil)
		fmt.Printf("global %s_S_LO: Field = %s;\nglobal %s_S_HI: Field = %s;\n", v.name, sLo, v.name, sHi)
		fmt.Printf("global %s_E_LO: Field = %s;\nglobal %s_E_HI: Field = %s;\n\n", v.name, eLo, v.name, eHi)
	}
	fmt.Printf("// pk: x=0x%064x y=0x%064x\n", pk.X, pk.Y)
}
