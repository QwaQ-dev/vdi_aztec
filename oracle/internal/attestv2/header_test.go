package attestv2

import (
	"bytes"
	"encoding/hex"
	"math/big"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"testing"
)

func sampleHeader() Header {
	network, _ := NetworkID(`{"ecosystem":"aztec","network":"testnet","deployment":"vdi-test"}`)
	feed, _ := FeedID("AZTEC/USD")
	schema := [32]byte{1, 2, 3}
	value := []byte{0x18, 0x2a} // canonical CBOR unsigned integer 42
	valueHash, _ := ValueHash(schema, value)
	manifest := []byte{0xa0} // canonical CBOR empty map
	sourceCommitment, _ := SourceCommitment(manifest)
	return Header{
		SuiteID: SuiteGrumpkin, NetworkID: network, FeedID: feed,
		SchemaHash: schema, ValueHash: valueHash,
		ObservedAt: 1_767_000_000, IssuedAt: 1_767_000_010,
		ValidUntil: 1_767_000_310, RoundID: 7, OperatorSetID: 100,
		SourceCount: 3, AggregationID: 1, SourceCommitment: sourceCommitment,
	}
}

func TestHeaderRoundTrip(t *testing.T) {
	want := sampleHeader()
	encoded, err := want.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) != HeaderLen {
		t.Fatalf("header length = %d", len(encoded))
	}
	got, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := got.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, gotBytes) {
		t.Fatal("encode/decode is not byte-stable")
	}
	if got != want {
		t.Fatal("decoded header differs from original")
	}
}

func TestDecodeRejectsMalformedHeader(t *testing.T) {
	encoded, _ := sampleHeader().Encode()
	if _, err := Decode(encoded[:len(encoded)-1]); err == nil {
		t.Fatal("expected length error")
	}
	bad := append([]byte(nil), encoded...)
	bad[0] ^= 1
	if _, err := Decode(bad); err == nil {
		t.Fatal("expected domain error")
	}
	bad = append([]byte(nil), encoded...)
	bad[16] = 1
	if _, err := Decode(bad); err == nil {
		t.Fatal("expected version error")
	}
	bad = append([]byte(nil), encoded...)
	bad[17] = 99
	if _, err := Decode(bad); err == nil {
		t.Fatal("expected suite error")
	}
}

func TestValueAndSourceCommitmentsBindExactBytes(t *testing.T) {
	schema := [32]byte{1, 2, 3}
	a, err := ValueHash(schema, []byte{0x18, 0x2a})
	if err != nil {
		t.Fatal(err)
	}
	b, err := ValueHash(schema, []byte{0x18, 0x2b})
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("different value bytes produced same commitment")
	}
	c, err := SourceCommitment([]byte{0xa0})
	if err != nil {
		t.Fatal(err)
	}
	d, err := SourceCommitment([]byte{0xa1, 0x61, 0x61, 0x01})
	if err != nil {
		t.Fatal(err)
	}
	if c == d {
		t.Fatal("different manifests produced same commitment")
	}
	zero, err := SourceCommitment(nil)
	if err != nil {
		t.Fatal(err)
	}
	if zero != zero32 {
		t.Fatal("empty manifest must map to zero commitment")
	}
}

func TestHeaderDigestDeterministic(t *testing.T) {
	h := sampleHeader()
	a, err := HeaderDigest(h)
	if err != nil {
		t.Fatal(err)
	}
	b, err := HeaderDigest(h)
	if err != nil {
		t.Fatal(err)
	}
	if a.Cmp(b) != 0 {
		t.Fatal("digest is not deterministic")
	}
	if a.Sign() <= 0 {
		t.Fatal("digest must be non-zero")
	}
}

func TestValidationPolicy(t *testing.T) {
	h := sampleHeader()
	network := h.NetworkID
	feed := h.FeedID
	schema := h.SchemaHash
	setID := h.OperatorSetID
	p := ValidationPolicy{
		ExpectedNetworkID: &network, ExpectedFeedID: &feed,
		ExpectedSchemaHash: &schema, ExpectedOperatorSetID: &setID,
		AllowedSuites: []uint8{SuiteGrumpkin}, Now: 1_767_000_020,
		MaxTTL: 600, MaxAge: 60, LastAcceptedRound: 6,
	}
	if err := h.Validate(p); err != nil {
		t.Fatalf("valid header rejected: %v", err)
	}
	p.LastAcceptedRound = 7
	if err := h.Validate(p); err == nil {
		t.Fatal("expected replay rejection")
	}
	p.LastAcceptedRound = 0
	wrong := [32]byte{9}
	p.ExpectedNetworkID = &wrong
	if err := h.Validate(p); err == nil {
		t.Fatal("expected wrong-network rejection")
	}
}

func TestFeedAndNetworkIDs(t *testing.T) {
	feed, err := FeedID("AZTEC/USD")
	if err != nil {
		t.Fatal(err)
	}
	if feed[0] != 0 {
		t.Fatal("feed id must be below 2^248")
	}
	n1, _ := NetworkID(`{"ecosystem":"aztec","network":"testnet","deployment":"a"}`)
	n2, _ := NetworkID(`{"ecosystem":"aztec","network":"testnet","deployment":"b"}`)
	if n1 == n2 {
		t.Fatal("different deployments must have different network IDs")
	}
	if _, err := hex.DecodeString("00"); err != nil {
		t.Fatal(err)
	}
}

func TestSignatureRejectsWrongDomain(t *testing.T) {
	secret := big.NewInt(123456789)
	h := sampleHeader()
	digest, err := HeaderDigest(h)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := SignDigest(secret, digest)
	if err != nil {
		t.Fatal(err)
	}
	pk := attest.SchnorrPublicKey(secret)
	if !VerifyDigest(pk, digest, sig) {
		t.Fatal("V2 signature did not verify")
	}
	if attest.SchnorrVerifyWithDST(pk, new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:]), digest, big.NewInt(1)) {
		t.Fatal("V2 signature unexpectedly verifies under another challenge domain")
	}
	mutated := new(big.Int).Add(digest, big.NewInt(1))
	if VerifyDigest(pk, mutated, sig) {
		t.Fatal("signature verified for modified digest")
	}
}

func TestCanonicalCBORSubset(t *testing.T) {
	got, err := EncodeCanonicalCBOR(map[string]any{"value": uint64(123456789), "scale": uint8(6)})
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0xa2, 0x65, 's', 'c', 'a', 'l', 'e', 0x06, 0x65, 'v', 'a', 'l', 'u', 'e', 0x1a, 0x07, 0x5b, 0xcd, 0x15}
	if !bytes.Equal(got, want) {
		t.Fatalf("canonical CBOR mismatch: got %x want %x", got, want)
	}
	negative, err := EncodeCanonicalCBOR(int64(-42))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(negative, []byte{0x38, 0x29}) {
		t.Fatalf("negative integer encoding: %x", negative)
	}
	boolean, err := EncodeCanonicalCBOR(true)
	if err != nil || !bytes.Equal(boolean, []byte{0xf5}) {
		t.Fatalf("boolean encoding: %x err=%v", boolean, err)
	}
	str, err := EncodeCanonicalCBOR("hello")
	if err != nil || !bytes.Equal(str, []byte{0x65, 'h', 'e', 'l', 'l', 'o'}) {
		t.Fatalf("string encoding: %x err=%v", str, err)
	}
	if _, err := EncodeCanonicalCBOR(1.25); err == nil {
		t.Fatal("expected float rejection")
	}
}

func TestEncodeRejectsInvalidTimeOrder(t *testing.T) {
	h := sampleHeader()
	h.IssuedAt = h.ObservedAt - 1
	if _, err := h.Encode(); err == nil {
		t.Fatal("expected observed/issued order rejection")
	}
}

func TestQuorumCertificateThreeOfFive(t *testing.T) {
	h := sampleHeader()
	secrets := []*big.Int{big.NewInt(11), big.NewInt(22), big.NewInt(33), big.NewInt(44), big.NewInt(55)}
	set := OperatorSet{ID: h.OperatorSetID, NetworkID: h.NetworkID, Threshold: 3, AllowedSuites: []uint8{SuiteGrumpkin}}
	for _, sk := range secrets {
		set.Operators = append(set.Operators, Operator{PublicKey: attest.SchnorrPublicKey(sk)})
	}
	if err := set.Validate(); err != nil {
		t.Fatal(err)
	}
	digest, err := HeaderDigest(h)
	if err != nil {
		t.Fatal(err)
	}
	cert := QuorumCertificate{Header: h, SignerBitmap: make([]byte, 1)}
	for _, index := range []int{0, 2, 4} {
		sig, err := SignDigest(secrets[index], digest)
		if err != nil {
			t.Fatal(err)
		}
		bitmapSet(cert.SignerBitmap, index)
		cert.Signatures = append(cert.Signatures, sig)
	}
	encoded, err := EncodeCertificate(set, cert)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCertificate(set, encoded)
	if err != nil {
		t.Fatal(err)
	}
	policy := ValidationPolicy{ExpectedNetworkID: &h.NetworkID, ExpectedFeedID: &h.FeedID,
		ExpectedSchemaHash: &h.SchemaHash, ExpectedOperatorSetID: &h.OperatorSetID,
		AllowedSuites: []uint8{SuiteGrumpkin}, Now: h.IssuedAt + 1, MaxTTL: 600, MaxAge: 60}
	if err := VerifyCertificate(set, decoded, policy); err != nil {
		t.Fatalf("valid 3-of-5 certificate rejected: %v", err)
	}
	decoded.Signatures[1][0] ^= 1
	if err := VerifyCertificate(set, decoded, policy); err == nil {
		t.Fatal("tampered quorum signature accepted")
	}
}

func TestQuorumRejectsDuplicateOperatorKeys(t *testing.T) {
	sk := big.NewInt(123)
	pk := attest.SchnorrPublicKey(sk)
	set := OperatorSet{ID: 1, Threshold: 1, Operators: []Operator{{PublicKey: pk}, {PublicKey: pk}}}
	if err := set.Validate(); err == nil {
		t.Fatal("duplicate operator key accepted")
	}
}

func TestCanonicalCBORDecodeRoundTripAndRejectsNonCanonical(t *testing.T) {
	original := map[string]any{"scale": uint8(6), "value": uint64(123456789), "source": []byte{1, 2, 3}, "verified": true}
	encoded, err := EncodeCanonicalCBOR(original)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCanonicalCBOR(encoded)
	if err != nil {
		t.Fatal(err)
	}
	reencoded, err := EncodeCanonicalCBOR(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, reencoded) {
		t.Fatalf("round-trip mismatch: %x != %x", encoded, reencoded)
	}
	if _, err := DecodeCanonicalCBOR([]byte{0x18, 0x01}); err == nil {
		t.Fatal("non-minimal integer encoding accepted")
	}
}
