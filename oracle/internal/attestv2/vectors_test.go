package attestv2

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

type vectorFile struct {
	Version      string `json:"version"`
	Status       string `json:"status"`
	QuorumVector struct {
		CertificateHex        string   `json:"certificate_hex"`
		SignerBitmapHex       string   `json:"signer_bitmap_hex"`
		OperatorSetID         uint32   `json:"operator_set_id"`
		OperatorSetCommitment string   `json:"operator_set_commitment_hex"`
		PublicKeys            []string `json:"public_keys_hex"`
		SignerIndices         []int    `json:"signer_indices"`
		Signatures            []string `json:"signatures_hex"`
	} `json:"quorum_vector"`
	Vectors []struct {
		SchemaCBORHex   string `json:"schema_cbor_hex"`
		SchemaHashHex   string `json:"schema_hash_hex"`
		ValueCBORHex    string `json:"value_cbor_hex"`
		ValueHashHex    string `json:"value_hash_hex"`
		ManifestCBORHex string `json:"manifest_cbor_hex"`
		SourceCommitHex string `json:"source_commitment_hex"`
		HeaderHex       string `json:"header_hex"`
		HeaderDigestHex string `json:"header_digest_hex"`
		SchnorrDSTHex   string `json:"schnorr_dst_hex"`
		TestSecretKey   string `json:"test_secret_key_hex"`
		TestPublicKey   string `json:"test_public_key_hex"`
		SignatureHex    string `json:"signature_hex"`
	} `json:"vectors"`
}

func decodeHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestGeneratedV2Vectors(t *testing.T) {
	raw, err := os.ReadFile("../../../spec/v2-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vf vectorFile
	if err := json.Unmarshal(raw, &vf); err != nil {
		t.Fatal(err)
	}
	if len(vf.Vectors) == 0 {
		t.Fatal("no V2 vectors")
	}
	for i, v := range vf.Vectors {
		t.Run(big.NewInt(int64(i)).String(), func(t *testing.T) {
			schemaBytes := decodeHex(t, v.SchemaCBORHex)
			schemaHash, err := SchemaHash(schemaBytes)
			if err != nil {
				t.Fatal(err)
			}
			if "0x"+hex.EncodeToString(schemaHash[:]) != v.SchemaHashHex {
				t.Fatal("schema hash mismatch")
			}
			valueBytes := decodeHex(t, v.ValueCBORHex)
			valueHash, err := ValueHash(schemaHash, valueBytes)
			if err != nil {
				t.Fatal(err)
			}
			if "0x"+hex.EncodeToString(valueHash[:]) != v.ValueHashHex {
				t.Fatal("value hash mismatch")
			}
			manifest := decodeHex(t, v.ManifestCBORHex)
			source, err := SourceCommitment(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if "0x"+hex.EncodeToString(source[:]) != v.SourceCommitHex {
				t.Fatal("source commitment mismatch")
			}
			headerBytes := decodeHex(t, v.HeaderHex)
			h, err := Decode(headerBytes)
			if err != nil {
				t.Fatal(err)
			}
			digest, err := HeaderDigest(h)
			if err != nil {
				t.Fatal(err)
			}
			if fmt.Sprintf("0x%064x", digest) != v.HeaderDigestHex {
				t.Fatalf("header digest mismatch: got 0x%s", digest.Text(16))
			}
			if fmt.Sprintf("0x%064x", SchnorrChallengeDST()) != v.SchnorrDSTHex {
				t.Fatal("Schnorr DST mismatch")
			}
			pubBytes := decodeHex(t, v.TestPublicKey)
			if len(pubBytes) != 64 {
				t.Fatalf("public key length %d", len(pubBytes))
			}
			pub := attest.Point{X: new(big.Int).SetBytes(pubBytes[:32]), Y: new(big.Int).SetBytes(pubBytes[32:])}
			secret := new(big.Int).SetBytes(decodeHex(t, v.TestSecretKey))
			if attest.SchnorrPublicKey(secret).X.Cmp(pub.X) != 0 {
				t.Fatal("test public key x mismatch")
			}
			sigBytes := decodeHex(t, v.SignatureHex)
			if len(sigBytes) != 64 {
				t.Fatalf("signature length %d", len(sigBytes))
			}
			var sig Signature
			copy(sig[:], sigBytes)
			if !VerifyDigest(pub, digest, sig) {
				t.Fatal("test signature verification failed")
			}
		})
	}
}

func TestGeneratedV2QuorumVector(t *testing.T) {
	raw, err := os.ReadFile("../../../spec/v2-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vf vectorFile
	if err := json.Unmarshal(raw, &vf); err != nil {
		t.Fatal(err)
	}
	if len(vf.Vectors) == 0 {
		t.Fatal("missing base vector")
	}
	if vf.Version != "2.0.0" {
		t.Fatal("unexpected wire fixture version")
	}
	q := vf.QuorumVector
	if len(q.PublicKeys) != 5 || len(q.SignerIndices) != 3 || len(q.Signatures) != 3 {
		t.Fatalf("invalid quorum vector dimensions: keys=%d signers=%d signatures=%d", len(q.PublicKeys), len(q.SignerIndices), len(q.Signatures))
	}

	headerBytes := decodeHex(t, vf.Vectors[0].HeaderHex)
	header, err := Decode(headerBytes)
	if err != nil {
		t.Fatal(err)
	}
	operators := make([]Operator, 5)
	poseidonInputs := make([]*big.Int, 0, 11)
	poseidonInputs = append(poseidonInputs, new(big.Int).SetUint64(uint64(q.OperatorSetID)))
	for i, encoded := range q.PublicKeys {
		b := decodeHex(t, encoded)
		if len(b) != 64 {
			t.Fatalf("public key %d has length %d", i, len(b))
		}
		operators[i].PublicKey = attest.Point{X: new(big.Int).SetBytes(b[:32]), Y: new(big.Int).SetBytes(b[32:])}
		poseidonInputs = append(poseidonInputs, operators[i].PublicKey.X, operators[i].PublicKey.Y)
	}
	commitment := attest.Poseidon2Hash(poseidonInputs)
	if fmt.Sprintf("0x%064x", commitment) != q.OperatorSetCommitment {
		t.Fatal("operator set commitment mismatch")
	}

	bitmap := []byte{0}
	cert := QuorumCertificate{Header: header, SignerBitmap: bitmap}
	for i, index := range q.SignerIndices {
		if index < 0 || index >= len(operators) {
			t.Fatalf("invalid signer index %d", index)
		}
		bitmap[0] |= 1 << uint(index)
		b := decodeHex(t, q.Signatures[i])
		if len(b) != 64 {
			t.Fatalf("signature %d has length %d", i, len(b))
		}
		var sig Signature
		copy(sig[:], b)
		cert.Signatures = append(cert.Signatures, sig)
	}
	cert.SignerBitmap = bitmap
	set := OperatorSet{ID: q.OperatorSetID, NetworkID: header.NetworkID, Threshold: 3, AllowedSuites: []uint8{SuiteGrumpkin}, Operators: operators}
	feedID := header.FeedID
	schemaHash := header.SchemaHash
	setID := q.OperatorSetID
	policy := ValidationPolicy{
		ExpectedNetworkID:     &header.NetworkID,
		ExpectedFeedID:        &feedID,
		ExpectedSchemaHash:    &schemaHash,
		ExpectedOperatorSetID: &setID,
		AllowedSuites:         []uint8{SuiteGrumpkin},
		Now:                   header.IssuedAt + 10,
		MaxTTL:                600,
		MaxAge:                600,
	}
	if err := VerifyCertificate(set, cert, policy); err != nil {
		t.Fatalf("valid V2 3-of-5 certificate rejected: %v", err)
	}

	wire, err := EncodeCertificate(set, cert)
	if err != nil || fmt.Sprintf("0x%x", wire) != q.CertificateHex || fmt.Sprintf("0x%x", bitmap) != q.SignerBitmapHex {
		t.Fatalf("frozen certificate encoding mismatch: %v", err)
	}
	decoded, err := DecodeCertificate(set, decodeHex(t, q.CertificateHex))
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyCertificate(set, decoded, policy); err != nil {
		t.Fatal(err)
	}
	cert.Signatures[1][0] ^= 1
	if err := VerifyCertificate(set, cert, policy); err == nil {
		t.Fatal("tampered V2 quorum signature accepted")
	}
}
