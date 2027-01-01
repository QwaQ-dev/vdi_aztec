package explorer

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"math/big"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/typedfeeds"
)

const baseTime = 1800000000

func makeV2ExplorerFixture(t *testing.T) (*Poller, *v2AttestationDoc) {
	t.Helper()
	keys := []*big.Int{big.NewInt(101), big.NewInt(202), big.NewInt(303)}
	legacyOps := make([]quorum.Operator, len(keys))
	v2Ops := make([]attestv2.Operator, len(keys))
	for i, key := range keys {
		pk := attest.SchnorrPublicKey(key)
		legacyOps[i] = quorum.Operator{ID: uint8(i + 1), PK: pk, URL: "http://127.0.0.1:900" + string(rune('1'+i))}
		v2Ops[i] = attestv2.Operator{PublicKey: pk}
	}
	legacy, err := quorum.NewSet(100, 2, legacyOps)
	if err != nil {
		t.Fatal(err)
	}
	network := "aztec:testnet:explorer-v2-test"
	networkID, err := attestv2.NetworkID(network)
	if err != nil {
		t.Fatal(err)
	}
	v2Set := &attestv2.OperatorSet{ID: 100, NetworkID: networkID, Threshold: 2, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: v2Ops}
	st, err := OpenStore(filepath.Join(t.TempDir(), "explorer-v2.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	poller, err := NewPoller(Config{Set: legacy, V2Set: v2Set, Store: st, Now: func() time.Time { return time.Unix(baseTime, 0) }, Tick: 300 * time.Second, Log: testLogger()})
	if err != nil {
		t.Fatal(err)
	}

	v, err := typedfeeds.DecimalV2("BTC/USD", "USD", "123.456789", 6)
	if err != nil {
		t.Fatal(err)
	}
	v.ObservedAt = baseTime - 5
	v.Manifest = map[string]any{"sources": []string{"provider-a", "provider-b"}, "source_count": uint64(2), "aggregation_id": uint8(1), "aggregation": "vdi_median_deviation_v1"}
	valueCBOR, err := attestv2.EncodeCanonicalCBOR(v.Value)
	if err != nil {
		t.Fatal(err)
	}
	manifestCBOR, err := attestv2.EncodeCanonicalCBOR(v.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	schemaHash, err := attestv2.SchemaHash(v.Schema)
	if err != nil {
		t.Fatal(err)
	}
	valueHash, err := attestv2.ValueHash(schemaHash, valueCBOR)
	if err != nil {
		t.Fatal(err)
	}
	sourceCommitment, err := attestv2.SourceCommitment(manifestCBOR)
	if err != nil {
		t.Fatal(err)
	}
	h := attestv2.Header{SuiteID: attestv2.SuiteGrumpkin, NetworkID: networkID, FeedID: mustFeedID(t, "BTC/USD"), SchemaHash: schemaHash, ValueHash: valueHash,
		ObservedAt: baseTime - 5, IssuedAt: baseTime, ValidUntil: baseTime + 300, RoundID: baseTime / 300,
		OperatorSetID: 100, SourceCount: 2, AggregationID: 1, SourceCommitment: sourceCommitment}
	digest, err := attestv2.HeaderDigest(h)
	if err != nil {
		t.Fatal(err)
	}
	signatures := make([]attestv2.Signature, 2)
	for i := range signatures {
		signatures[i], err = attestv2.SignDigest(keys[i], digest)
		if err != nil {
			t.Fatal(err)
		}
	}
	certificate, err := attestv2.EncodeCertificate(*v2Set, attestv2.QuorumCertificate{Header: h, SignerBitmap: []byte{0x03}, Signatures: signatures})
	if err != nil {
		t.Fatal(err)
	}
	header, err := h.Encode()
	if err != nil {
		t.Fatal(err)
	}
	valueJSON, err := json.Marshal(v.Value)
	if err != nil {
		t.Fatal(err)
	}
	doc := &v2AttestationDoc{FeedID: "BTC/USD", Round: h.RoundID, IssuedAt: h.IssuedAt, ValidUntil: h.ValidUntil, Value: valueJSON,
		ValueCBOR: base64.StdEncoding.EncodeToString(valueCBOR), SchemaCBOR: base64.StdEncoding.EncodeToString(v.Schema), ManifestCBOR: base64.StdEncoding.EncodeToString(manifestCBOR),
		Header: base64.StdEncoding.EncodeToString(header), Certificate: base64.StdEncoding.EncodeToString(certificate), Signers: 2, SourceVerified: false}
	return poller, doc
}

func mustFeedID(t *testing.T, feed string) [32]byte {
	t.Helper()
	id, err := attestv2.FeedID(feed)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestExplorerIngestV2VerifiesAndStoresCertificate(t *testing.T) {
	p, doc := makeV2ExplorerFixture(t)
	if err := p.IngestV2(doc, "BTC/USD", 1); err != nil {
		t.Fatal(err)
	}
	view, err := p.V2Attestation("BTC/USD", "latest")
	if err != nil {
		t.Fatal(err)
	}
	if view.FeedID != "BTC/USD" || view.Signers != 2 || view.Threshold != 2 || view.SourceVerified {
		t.Fatalf("unexpected V2 view: %+v", view)
	}

	handler := NewAPI(p, "*")
	for _, path := range []string{"/api/v2/feeds", "/api/v2/operator-set", "/api/v2/attestations?limit=10", "/v2/attestations/BTC/USD/latest"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest("GET", path, nil))
		if recorder.Code != 200 {
			t.Fatalf("GET %s returned %d: %s", path, recorder.Code, recorder.Body.String())
		}
	}

	// The browser needs the operator-set ID in each V2 item to display the
	// trust domain without guessing it from deployment configuration.
	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest("GET", "/api/v2/attestations?limit=10", nil))
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 || body.Items[0]["operatorSetId"] != float64(100) {
		t.Fatalf("V2 attestation missing operatorSetId: %s", list.Body.String())
	}
}

func TestExplorerIngestV2RejectsMismatchedJSONProjection(t *testing.T) {
	p, doc := makeV2ExplorerFixture(t)
	doc.Value = json.RawMessage(`{"scale":6,"value":999}`)
	if err := p.IngestV2(doc, "BTC/USD", 1); err == nil {
		t.Fatal("mismatched JSON projection accepted")
	}
}

func TestExplorerIngestV2RejectsTamperedManifest(t *testing.T) {
	p, doc := makeV2ExplorerFixture(t)
	doc.ManifestCBOR = base64.StdEncoding.EncodeToString([]byte{0xa0}) // empty map, not the committed manifest
	if err := p.IngestV2(doc, "BTC/USD", 1); err == nil {
		t.Fatal("tampered manifest accepted")
	}
}

func TestExplorerV2FeedPathEscapesSegments(t *testing.T) {
	got := v2FeedPath("BTC/USD", "latest")
	if got != "/v2/attestations/BTC/USD/latest" {
		t.Fatalf("unexpected feed path %q", got)
	}
}

func TestConflictQuarantinesFeed(t *testing.T) {
	p, doc := makeV2ExplorerFixture(t)
	if err := p.IngestV2(doc, "BTC/USD", 1); err != nil {
		t.Fatal(err)
	}
	row, err := p.V2RawAttestation("BTC/USD", "latest")
	if err != nil {
		t.Fatal(err)
	}
	row.Digest = "different"
	row.Certificate = []byte("second")
	if _, err = p.cfg.Store.SaveV2(row); err != ErrConflict {
		t.Fatal(err)
	}
	handler := NewAPI(p, "*")
	for _, path := range []string{"/api/v2/attestations/BTC/USD/latest", "/v2/attestations/BTC/USD/latest"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 409 {
			t.Fatal(w.Code)
		}
	}
	if rows, err := p.V2Attestations(10); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	var count int
	if err = p.cfg.Store.db.QueryRow("SELECT count(*) FROM v2_conflict_evidence").Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
}
