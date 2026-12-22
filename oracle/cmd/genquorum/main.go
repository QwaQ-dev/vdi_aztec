// genquorum prints a deterministic 3-of-5 test vector for the Noir verifier: five fixed TEST
// operator keys, one attestation payload, the set commitment, and three genuine Go
// signatures from three different operators. Everything is reproducible, so the Noir tests
// can pin it and Go/Noir drift shows up immediately.
//
//	go run ./cmd/genquorum > quorum_vector.json
//
// The keys are public test keys. Never use them for anything real.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

func h(x *big.Int) string { return fmt.Sprintf("0x%064x", x) }

func fail(err error) {
	fmt.Fprintln(os.Stderr, "genquorum:", err)
	os.Exit(1)
}

func testKey(id int) *big.Int {
	sum := sha256.Sum256([]byte(fmt.Sprintf("VDI-TEST-OPERATOR-KEY-%d", id)))
	k := new(big.Int).SetBytes(sum[:])
	k.Mod(k, new(big.Int).Sub(attest.GrumpkinOrder, big.NewInt(1)))
	return k.Add(k, big.NewInt(1))
}

func main() {
	const setID = 100
	sks := map[uint8]*big.Int{}
	var ops []quorum.Operator
	for id := 1; id <= 5; id++ {
		sks[uint8(id)] = testKey(id)
		ops = append(ops, quorum.Operator{ID: uint8(id), PK: attest.SchnorrPublicKey(sks[uint8(id)])})
	}
	set, err := quorum.NewSet(setID, 3, ops)
	if err != nil {
		fail(err)
	}
	commitment, err := set.Commitment()
	if err != nil {
		fail(err)
	}

	a := attest.Attestation{
		Version: attest.Version, FeedID: attest.FeedID("ETH/USD"), Value: big.NewInt(320000000000), Decimals: 8,
		ObservedAt: 1796640000, IssuedAt: 1796640003, ValidUntil: 1796640060, RoundID: 10042,
		SourceCount: 3, SpreadBps: 12, OperatorSetID: setID,
	}
	payload, err := a.Encode()
	if err != nil {
		fail(err)
	}
	digest, err := attest.Digest(payload)
	if err != nil {
		fail(err)
	}

	// operators 1, 3 and 5 sign (indices 0, 2, 4)
	cert := &quorum.Certificate{Attestation: a}
	for _, id := range []uint8{1, 3, 5} {
		s, e, err := attest.SchnorrSign(sks[id], digest)
		if err != nil {
			fail(err)
		}
		cert.Signatures = append(cert.Signatures, quorum.Signature{Operator: id, S: s, E: e})
	}
	sigs, err := quorum.NoirSignatures(set, cert)
	if err != nil {
		fail(err)
	}
	fields, err := quorum.CapsuleFields(set, cert)
	if err != nil {
		fail(err)
	}

	type op struct {
		Index int    `json:"index"`
		ID    uint8  `json:"id"`
		PKX   string `json:"pk_x"`
		PKY   string `json:"pk_y"`
	}
	type sg struct {
		Index uint32 `json:"index"`
		SLo   string `json:"s_lo"`
		SHi   string `json:"s_hi"`
		ELo   string `json:"e_lo"`
		EHi   string `json:"e_hi"`
	}
	type attack struct {
		Payload    []int  `json:"payload"`
		Signatures []sg   `json:"signatures"`
		Why        string `json:"why"`
	}
	signedBy := func(payload []byte, why string) attack {
		d, err := attest.Digest(payload)
		if err != nil {
			fail(err)
		}
		at := attack{Why: why}
		for _, b := range payload {
			at.Payload = append(at.Payload, int(b))
		}
		for _, id := range []uint8{1, 3, 5} {
			s, e, err := attest.SchnorrSign(sks[id], d)
			if err != nil {
				fail(err)
			}
			i, _ := set.Index(id)
			sLo, sHi := quorum.Limbs(s)
			eLo, eHi := quorum.Limbs(e)
			at.Signatures = append(at.Signatures, sg{Index: uint32(i), SLo: h(sLo), SHi: h(sHi), ELo: h(eLo), EHi: h(eHi)})
		}
		return at
	}
	out := struct {
		Note          string `json:"note"`
		OperatorSetID uint32 `json:"operator_set_id"`
		Feed          string `json:"feed"`
		FeedID        string `json:"feed_id"`
		Decimals      uint8  `json:"decimals"`
		RoundID       uint64 `json:"round_id"`
		Value         string `json:"value"`
		Payload       []int  `json:"payload"`
		PayloadHex    string `json:"payload_hex"`
		Digest        string `json:"digest"`
		Operators     []op   `json:"operators"`
		Commitment    string `json:"commitment"`
		Signatures    []sg   `json:"signatures"`
		AllSignatures []sg   `json:"all_signatures"`
		// Attestations that are GENUINELY signed by the same operators, but must be refused by a
		// consumer of set 100: the circuit's payload checks are the only defence against them.
		OtherSet      attack   `json:"other_set"`    // same keys, payload says operator_set_id 101
		WrongDomain   attack   `json:"wrong_domain"` // payload with a foreign domain tag
		CapsuleFields []string `json:"capsule_fields"`
	}{
		Note:          "TEST VECTOR. Keys are derived from public strings and are worthless.",
		OperatorSetID: setID, Feed: "ETH/USD", FeedID: h(new(big.Int).SetBytes(a.FeedID[:])), Decimals: 8,
		RoundID: a.RoundID, Value: a.Value.String(), PayloadHex: hex.EncodeToString(payload), Digest: h(digest),
		Commitment: h(commitment),
	}
	for _, b := range payload {
		out.Payload = append(out.Payload, int(b))
	}
	for i, o := range set.Operators() {
		out.Operators = append(out.Operators, op{Index: i, ID: o.ID, PKX: h(o.PK.X), PKY: h(o.PK.Y)})
	}
	for _, s := range sigs {
		out.Signatures = append(out.Signatures, sg{Index: s.Index, SLo: h(s.SLo), SHi: h(s.SHi), ELo: h(s.ELo), EHi: h(s.EHi)})
	}
	// one valid signature per operator, so tests can try every 3-subset
	for _, id := range []uint8{1, 2, 3, 4, 5} {
		s, e, err := attest.SchnorrSign(sks[id], digest)
		if err != nil {
			fail(err)
		}
		i, _ := set.Index(id)
		sLo, sHi := quorum.Limbs(s)
		eLo, eHi := quorum.Limbs(e)
		out.AllSignatures = append(out.AllSignatures, sg{Index: uint32(i), SLo: h(sLo), SHi: h(sHi), ELo: h(eLo), EHi: h(eHi)})
	}
	for _, f := range fields {
		out.CapsuleFields = append(out.CapsuleFields, h(f))
	}

	otherSet := a
	otherSet.OperatorSetID = setID + 1
	otherPayload, err := otherSet.Encode()
	if err != nil {
		fail(err)
	}
	out.OtherSet = signedBy(otherPayload, "same operators, same keys, but the payload belongs to operator set 101")

	wrongDomain := append([]byte(nil), payload...)
	copy(wrongDomain[:16], []byte("VDI-ATTEST-V2\x00\x00\x00"))
	out.WrongDomain = signedBy(wrongDomain, "payload carries a different domain tag")

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fail(err)
	}
}
