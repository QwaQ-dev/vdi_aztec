// genv2vectors emits deterministic VDI Attestation V2 encoding, commitment,
// and frozen signature vectors. All private keys are TEST ONLY.
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
)

type vector struct {
	Name              string `json:"name"`
	NetworkDescriptor string `json:"network_descriptor"`
	SchemaCBORHex     string `json:"schema_cbor_hex"`
	SchemaHashHex     string `json:"schema_hash_hex"`
	ValueCBORHex      string `json:"value_cbor_hex"`
	ValueHashHex      string `json:"value_hash_hex"`
	ManifestCBORHex   string `json:"manifest_cbor_hex"`
	SourceCommitHex   string `json:"source_commitment_hex"`
	HeaderHex         string `json:"header_hex"`
	HeaderDigestHex   string `json:"header_digest_hex"`
	SchnorrDSTText    string `json:"schnorr_dst_text"`
	SchnorrDSTHex     string `json:"schnorr_dst_hex"`
	TestSecretKeyHex  string `json:"test_secret_key_hex"`
	TestPublicKeyHex  string `json:"test_public_key_hex"`
	SignatureHex      string `json:"signature_hex"`
}

type quorumVector struct {
	CertificateHex        string   `json:"certificate_hex"`
	SignerBitmapHex       string   `json:"signer_bitmap_hex"`
	OperatorSetID         uint32   `json:"operator_set_id"`
	OperatorSetCommitment string   `json:"operator_set_commitment_hex"`
	PublicKeys            []string `json:"public_keys_hex"`
	SignerIndices         []int    `json:"signer_indices"`
	Signatures            []string `json:"signatures_hex"`
	TestSecretKeys        []string `json:"test_secret_keys_hex"`
}

type testCase struct {
	name     string
	schema   []byte
	value    []byte
	manifest []byte
}

func hx(b []byte) string     { return "0x" + hex.EncodeToString(b) }
func hx32(b [32]byte) string { return hx(b[:]) }

func makeVector(tc testCase, round uint64, network [32]byte, feed [32]byte) vector {
	schemaHash, err := attestv2.SchemaHash(tc.schema)
	must(err)
	valueHash, err := attestv2.ValueHash(schemaHash, tc.value)
	must(err)
	sourceCommitment, err := attestv2.SourceCommitment(tc.manifest)
	must(err)
	sourceCount := uint16(3)
	if len(tc.manifest) == 0 {
		sourceCount = 1
	}
	h := attestv2.Header{
		SuiteID: attestv2.SuiteGrumpkin, NetworkID: network, FeedID: feed,
		SchemaHash: schemaHash, ValueHash: valueHash,
		ObservedAt: 1_767_000_000 + round*10, IssuedAt: 1_767_000_010 + round*10,
		ValidUntil: 1_767_000_310 + round*10, RoundID: round, OperatorSetID: 100,
		SourceCount: sourceCount, AggregationID: 1, SourceCommitment: sourceCommitment,
	}
	header, err := h.Encode()
	must(err)
	digest, err := attestv2.HeaderDigest(h)
	must(err)
	secret := big.NewInt(123456789)
	sig, err := attestv2.SignDigest(secret, digest)
	must(err)
	pub, err := attestv2.PublicKeyBytes(attest.SchnorrPublicKey(secret))
	must(err)
	return vector{
		Name: tc.name, NetworkDescriptor: `{"deployment":"vdi-test","ecosystem":"aztec","network":"testnet"}`,
		SchemaCBORHex: hx(tc.schema), SchemaHashHex: hx32(schemaHash),
		ValueCBORHex: hx(tc.value), ValueHashHex: hx32(valueHash),
		ManifestCBORHex: hx(tc.manifest), SourceCommitHex: hx32(sourceCommitment),
		HeaderHex: hx(header), HeaderDigestHex: fmt.Sprintf("0x%064x", digest),
		SchnorrDSTText: attestv2.SchnorrDSTText, SchnorrDSTHex: fmt.Sprintf("0x%064x", attestv2.SchnorrChallengeDST()),
		TestSecretKeyHex: fmt.Sprintf("0x%064x", secret), TestPublicKeyHex: hx(pub[:]), SignatureHex: hx(sig[:]),
	}
}

func main() {
	descriptor := `{"deployment":"vdi-test","ecosystem":"aztec","network":"testnet"}`
	network, err := attestv2.NetworkID(descriptor)
	must(err)
	feed, err := attestv2.FeedID("AZTEC/USD")
	must(err)
	manifest := []byte{0xa1, 0x64, 's', 'o', 'u', 'r', 'c', 'e', 0x6b, 'e', 'x', 'a', 'm', 'p', 'l', 'e', '.', 'c', 'o', 'm'}
	cases := []testCase{
		{
			name: "numeric_fixed_point",
			// {"type":"uint","unit":"USD","scale":6}
			schema: []byte{0xa3, 0x64, 't', 'y', 'p', 'e', 0x64, 'u', 'i', 'n', 't', 0x64, 'u', 'n', 'i', 't', 0x63, 'U', 'S', 'D', 0x65, 's', 'c', 'a', 'l', 'e', 0x06},
			// {"scale":6,"value":123456789}
			value: []byte{0xa2, 0x65, 's', 'c', 'a', 'l', 'e', 0x06, 0x65, 'v', 'a', 'l', 'u', 'e', 0x1a, 0x07, 0x5b, 0xcd, 0x15}, manifest: manifest,
		},
		{name: "negative_integer", schema: []byte{0x6a, 's', 'i', 'g', 'n', 'e', 'd', '-', 'i', 'n', 't'}, value: []byte{0x38, 0x29}, manifest: manifest},
		{name: "boolean", schema: []byte{0x67, 'b', 'o', 'o', 'l', 'e', 'a', 'n'}, value: []byte{0xf5}, manifest: manifest},
		{name: "utf8_string", schema: []byte{0x6b, 'u', 't', 'f', '8', '-', 's', 't', 'r', 'i', 'n', 'g'}, value: []byte{0x65, 'h', 'e', 'l', 'l', 'o'}, manifest: manifest},
		{name: "structured_map", schema: []byte{0x6a, 'r', 'e', 'c', 'o', 'r', 'd', '-', 'a', 'b'}, value: []byte{0xa2, 0x61, 'a', 0x01, 0x61, 'b', 0xf5}, manifest: manifest},
		{name: "empty_source_manifest", schema: []byte{0x67, 'b', 'o', 'o', 'l', 'e', 'a', 'n'}, value: []byte{0xf4}, manifest: nil},
	}
	vectors := make([]vector, 0, len(cases))
	for i, tc := range cases {
		vectors = append(vectors, makeVector(tc, uint64(i+1), network, feed))
	}
	quorum := makeQuorumVector(vectors[0], network)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	must(enc.Encode(map[string]any{
		"spec": "VDI Attestation V2", "version": "2.0.0",
		"status":           "frozen-wire-contract",
		"test_key_warning": "All secret keys in this file are public test fixtures. Never use them outside tests.",
		"vectors":          vectors,
		"quorum_vector":    quorum,
	}))
	fmt.Fprintf(os.Stderr, "generated %d deterministic V2 vectors and a TEST-ONLY 3-of-5 quorum vector\n", len(vectors))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func makeQuorumVector(v vector, network [32]byte) quorumVector {
	headerBytes, err := hex.DecodeString(v.HeaderHex[2:])
	must(err)
	header, err := attestv2.Decode(headerBytes)
	must(err)
	digest, err := attestv2.HeaderDigest(header)
	must(err)

	secrets := []*big.Int{big.NewInt(11111), big.NewInt(22222), big.NewInt(33333), big.NewInt(44444), big.NewInt(55555)}
	publicKeys := make([]attest.Point, len(secrets))
	publicHex := make([]string, len(secrets))
	secretHex := make([]string, len(secrets))
	poseidonInputs := make([]*big.Int, 0, 11)
	poseidonInputs = append(poseidonInputs, new(big.Int).SetUint64(uint64(header.OperatorSetID)))
	for i, secret := range secrets {
		publicKeys[i] = attest.SchnorrPublicKey(secret)
		pk, err := attestv2.PublicKeyBytes(publicKeys[i])
		must(err)
		publicHex[i] = hx(pk[:])
		secretHex[i] = fmt.Sprintf("0x%064x", secret)
		poseidonInputs = append(poseidonInputs, publicKeys[i].X, publicKeys[i].Y)
	}
	commitment := attest.Poseidon2Hash(poseidonInputs)

	indices := []int{0, 2, 4}
	cert := attestv2.QuorumCertificate{Header: header, SignerBitmap: []byte{0}}
	signatures := make([]string, len(indices))
	for i, index := range indices {
		sig, err := attestv2.SignDigest(secrets[index], digest)
		must(err)
		cert.SignerBitmap[index/8] |= 1 << uint(index%8)
		cert.Signatures = append(cert.Signatures, sig)
		signatures[i] = hx(sig[:])
	}
	operators := make([]attestv2.Operator, len(publicKeys))
	for i, key := range publicKeys {
		operators[i].PublicKey = key
	}
	set := attestv2.OperatorSet{ID: header.OperatorSetID, NetworkID: network, Threshold: 3, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: operators}
	encoded, err := attestv2.EncodeCertificate(set, cert)
	must(err)
	return quorumVector{
		CertificateHex: hx(encoded), SignerBitmapHex: hx(cert.SignerBitmap),
		OperatorSetID:         header.OperatorSetID,
		OperatorSetCommitment: fmt.Sprintf("0x%064x", commitment),
		PublicKeys:            publicHex,
		SignerIndices:         indices,
		Signatures:            signatures,
		TestSecretKeys:        secretHex,
	}
}
