package typedfeeds

import (
	"bytes"
	"context"
	"encoding/hex"
	"math/big"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/aggregator"
	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/providers"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
)

func TestMarketStatusV2IsEnumNotNumeric(t *testing.T) {
	o := MarketObservation{FeedID: "NYSE/MARKET_STATUS", Status: Open, ObservedAt: 100, Source: "test", RawStatus: "open"}
	v, err := MarketStatusV2(o)
	if err != nil {
		t.Fatal(err)
	}
	b, err := attestv2.EncodeCanonicalCBOR(v.Value)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) == string([]byte{1}) {
		t.Fatal("enum must not be numeric")
	}
	if v.FeedID != o.FeedID || v.SourceCount != 1 {
		t.Fatal("lost feed metadata")
	}
}
func TestDrandV2RequiresVerificationWhenRequested(t *testing.T) {
	o := DrandObservation{FeedID: "DRAND/MAINNET", Network: "mainnet", ChainHash: "chain", Round: 5, Randomness: "aabb", Signature: "ccdd", ObservedAt: 100, Source: "api.drand.sh"}
	if _, err := DrandV2(o, true); err == nil {
		t.Fatal("unverified beacon accepted")
	}
	v, err := DrandV2(o, false)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := attestv2.EncodeCanonicalCBOR(v.Value)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) == 0 {
		t.Fatal("empty canonical value")
	}
	o.Verified = true
	verified, err := DrandV2(o, true)
	if err != nil {
		t.Fatal(err)
	}
	if !verified.SourceVerified {
		t.Fatal("verified drand source status was not propagated")
	}
}
func TestDecimalV2FixedPoint(t *testing.T) {
	v, err := DecimalV2("BTC/USD", "USD", "12.345", 8)
	if err != nil {
		t.Fatal(err)
	}
	value, ok := v.Value.(map[string]any)
	if !ok || value["value"].(uint64) != 1234500000 || value["scale"].(uint8) != 8 {
		t.Fatalf("unexpected fixed-point value: %#v", v.Value)
	}
	if _, err := DecimalV2("BTC/USD", "USD", "1.123456789", 8); err == nil {
		t.Fatal("precision silently truncated")
	}
	if _, err := DecimalV2("BTC/USD", "USD", "184467440737.09551616", 8); err == nil {
		t.Fatal("uint64 overflow silently accepted")
	}
}
func TestBuildAndSignTypedHeader(t *testing.T) {
	v, err := MarketStatusV2(MarketObservation{FeedID: "NYSE/MARKET_STATUS", Status: Closed, ObservedAt: 100, Source: "test", RawStatus: "closed"})
	if err != nil {
		t.Fatal(err)
	}
	v.IssuedAt = 101
	v.ValidUntil = 160
	v.RoundID = 1
	v.OperatorSetID = 7
	h, err := BuildHeader(v, "aztec:31337:vdi", attestv2.SuiteGrumpkin)
	if err != nil {
		t.Fatal(err)
	}
	sk := big.NewInt(123456)
	sig, err := SignHeader(sk, h)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := attestv2.HeaderDigest(h)
	if err != nil {
		t.Fatal(err)
	}
	if !attestv2.VerifyDigest(attest.SchnorrPublicKey(sk), digest, sig) {
		t.Fatal("V2 signature failed verification")
	}
}

func TestMakeTypedV2QuorumCertificate(t *testing.T) {
	networkID, err := attestv2.NetworkID("aztec:31337:vdi")
	if err != nil {
		t.Fatal(err)
	}
	set := attestv2.OperatorSet{ID: 9, NetworkID: networkID, Threshold: 3, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}}
	secrets := []*big.Int{big.NewInt(111), big.NewInt(222), big.NewInt(333), big.NewInt(444), big.NewInt(555)}
	for _, sk := range secrets {
		set.Operators = append(set.Operators, attestv2.Operator{PublicKey: attest.SchnorrPublicKey(sk)})
	}
	v, err := MarketStatusV2(MarketObservation{FeedID: "NASDAQ/MARKET_STATUS", Status: Open, ObservedAt: 100, Source: "test", RawStatus: "open"})
	if err != nil {
		t.Fatal(err)
	}
	v.IssuedAt = 101
	v.ValidUntil = 160
	v.RoundID = 22
	v.OperatorSetID = set.ID
	h, err := BuildHeader(v, "aztec:31337:vdi", attestv2.SuiteGrumpkin)
	if err != nil {
		t.Fatal(err)
	}
	sigs := map[int]attestv2.Signature{}
	for i := 0; i < 3; i++ {
		sig, err := SignHeader(secrets[i], h)
		if err != nil {
			t.Fatal(err)
		}
		sigs[i] = sig
	}
	wire, err := MakeCertificate(set, h, sigs)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := attestv2.DecodeCertificate(set, wire)
	if err != nil {
		t.Fatal(err)
	}
	if len(cert.Signatures) != 3 {
		t.Fatalf("got %d signatures", len(cert.Signatures))
	}
}

func TestDefaultRegistryIncludesNumericFeeds(t *testing.T) {
	feeds := []config.Feed{{ID: "BTC/USD", Decimals: 8}}
	registry, err := NewDefaultRegistry(feeds, func() time.Time { return time.Unix(1_800_000_000, 0) })
	if err != nil {
		t.Fatal(err)
	}
	def, handler, ok := registry.Resolve("BTC/USD")
	if !ok || handler == nil || def.Category != CategoryNumeric {
		t.Fatalf("numeric feed was not registered: %+v", def)
	}
	id, err := attestv2.FeedID("BTC/USD")
	if err != nil {
		t.Fatal(err)
	}
	if got, _, ok := registry.ResolveID(id); !ok || got.ID != "BTC/USD" {
		t.Fatalf("feed ID lookup failed: %+v", got)
	}
}

func TestRegistryRejectsDuplicateAndDisabledFeeds(t *testing.T) {
	registry := NewFeedRegistry()
	handler := func(context.Context) (V2Value, error) { return V2Value{}, nil }
	def := FeedDefinition{ID: "TEST/FEED", Category: CategoryNumeric, ValueType: ValueDecimal, Schema: "uint", SchemaVersion: 1, Enabled: true}
	if err := registry.Register(def, handler); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(def, handler); err == nil {
		t.Fatal("duplicate feed accepted")
	}
	def.ID = "TEST/DISABLED"
	def.Enabled = false
	if err := registry.Register(def, handler); err == nil {
		t.Fatal("disabled feed accepted")
	}
}

func TestPeerSigningValidatesRegisteredFeedAndSourceCommitment(t *testing.T) {
	sk1, sk2 := big.NewInt(123456), big.NewInt(654321)
	network := "aztec:testnet:vdi-runtime-test"
	networkID, err := attestv2.NetworkID(network)
	if err != nil {
		t.Fatal(err)
	}
	set := attestv2.OperatorSet{ID: 7, NetworkID: networkID, Threshold: 2, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: []attestv2.Operator{{PublicKey: attest.SchnorrPublicKey(sk1)}, {PublicKey: attest.SchnorrPublicKey(sk2)}}}
	clock := func() time.Time { return time.Unix(1_800_000_000, 0) }
	registry := NewFeedRegistry()
	manifest := map[string]any{"provider": "test-provider", "aggregation": "test-v1"}
	value, err := DecimalV2("TEST/DECIMAL", "UNIT", "12.34", 2)
	if err != nil {
		t.Fatal(err)
	}
	value.ObservedAt = uint64(clock().Unix()) - 5
	value.Manifest = manifest
	if err := registry.Register(FeedDefinition{ID: "TEST/DECIMAL", Category: CategoryNumeric, ValueType: ValueDecimal, Schema: "uint", SchemaVersion: 1, Unit: "UNIT", Decimals: 2, Enabled: true}, func(context.Context) (V2Value, error) { return value, nil }); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.TempDir() + "/typed.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.InitTyped(); err != nil {
		t.Fatal(err)
	}
	runtime := &Runtime{OperatorID: 1, SecretKey: sk1, Set: set, OperatorIDs: []uint8{1, 2}, Peers: []Peer{{ID: 2, URL: "http://127.0.0.1:8082"}}, NetworkDescriptor: network, TTL: time.Minute, MaxAge: 30 * time.Second, Tick: 30 * time.Second, Clock: clock, Registry: registry, Store: st}
	round := uint64(clock().Unix()) / 30
	runtime.OperatorID = runtime.Leader("TEST/DECIMAL", round)
	if runtime.OperatorID == 2 {
		runtime.SecretKey = sk2
		runtime.Peers = []Peer{{ID: 1, URL: "http://127.0.0.1:8081"}}
	}
	if err := runtime.Validate(); err != nil {
		t.Fatal(err)
	}
	key := runtime.SecretKey
	runtime.SecretKey = nil
	runtime.ExternalSign = func(_ context.Context, d *big.Int) (attestv2.Signature, error) {
		return attestv2.SignDigest(big.NewInt(123), d)
	}
	if err := runtime.Validate(); err == nil {
		t.Fatal("accepted external signer with wrong key")
	}
	runtime.ExternalSign = func(_ context.Context, d *big.Int) (attestv2.Signature, error) { return attestv2.SignDigest(key, d) }
	if err := runtime.Validate(); err != nil {
		t.Fatal(err)
	}
	handler := runtime.Handler()
	for _, path := range []string{"/v2/feeds", "/v2/feeds/TEST/DECIMAL", "/v2/operator-set", "/v2/status"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest("GET", path, nil))
		if recorder.Code != 200 {
			t.Fatalf("GET %s returned %d: %s", path, recorder.Code, recorder.Body.String())
		}
	}
	v, h, raw, err := runtime.headerFor(context.Background(), "TEST/DECIMAL")
	if err != nil {
		t.Fatal(err)
	}
	request, err := runtime.newSignRequest(context.Background(), raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.verifySignRequest(request, raw); err != nil {
		t.Fatalf("valid peer authentication rejected: %v", err)
	}
	if request.OperatorID == 1 {
		request.OperatorID = 2
	} else {
		request.OperatorID = 1
	} // signature must not be transferable to another operator identity
	if err := runtime.verifySignRequest(request, raw); err == nil {
		t.Fatal("peer authentication accepted a changed operator identity")
	}
	if _, err := runtime.SignHeaderForFeed(context.Background(), raw); err != nil {
		t.Fatalf("valid registered feed rejected: %v", err)
	}
	v.Manifest = map[string]any{"provider": "untrusted-provider", "aggregation": "test-v1"}
	badHeader, err := BuildHeader(v, network, attestv2.SuiteGrumpkin)
	if err != nil {
		t.Fatal(err)
	}
	badRaw, err := badHeader.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.SignHeaderForFeed(context.Background(), badRaw); err == nil {
		t.Fatal("header with unverified source commitment was signed")
	}
	_ = h
}

func TestV2LeaderIsDeterministicAndRotates(t *testing.T) {
	r := &Runtime{OperatorIDs: []uint8{1, 2, 3, 4, 5}}
	for _, feed := range []string{"BTC/USD", "NYSE/MARKET_STATUS"} {
		seen := map[uint8]bool{}
		for round := uint64(0); round < 5; round++ {
			leader := r.Leader(feed, round)
			if leader == 0 || seen[leader] {
				t.Fatalf("leader did not rotate for %s at round %d: %d", feed, round, leader)
			}
			seen[leader] = true
		}
	}
}

func TestV2LeaderAgreesAcrossOperatorInstances(t *testing.T) {
	ids := []uint8{1, 2, 3, 4, 5}
	instances := make([]*Runtime, len(ids))
	for i, id := range ids {
		instances[i] = &Runtime{OperatorID: id, OperatorIDs: append([]uint8(nil), ids...)}
	}
	for _, feed := range []string{"BTC/USD", "ETH/USD", "NYSE/MARKET_STATUS"} {
		for round := uint64(0); round < 20; round++ {
			want := instances[0].Leader(feed, round)
			for _, instance := range instances[1:] {
				if got := instance.Leader(feed, round); got != want {
					t.Fatalf("operator %d elected proposer %d for %s/%d, want %d", instance.OperatorID, got, feed, round, want)
				}
			}
		}
	}
}

func TestExactMedianDecimalDoesNotRoundThroughFloat(t *testing.T) {
	quotes := []aggregator.Labeled{
		{Provider: "a", Quote: providers.Quote{Price: 1.001, Decimal: "1.001"}},
		{Provider: "b", Quote: providers.Quote{Price: 1.003, Decimal: "1.003"}},
	}
	got, err := exactMedianDecimal(quotes, []string{"a", "b"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.002" {
		t.Fatalf("exact median = %s, want 1.002", got)
	}
	if unit := feedQuoteUnit("BTC/USD"); unit != "USD" {
		t.Fatalf("quote unit = %s, want USD", unit)
	}
}

func TestV2ReadinessRequiresDurableStore(t *testing.T) {
	sk1, sk2 := big.NewInt(1111), big.NewInt(2222)
	network := "aztec:testnet:vdi-readiness-test"
	networkID, err := attestv2.NetworkID(network)
	if err != nil {
		t.Fatal(err)
	}
	set := attestv2.OperatorSet{ID: 13, NetworkID: networkID, Threshold: 2, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: []attestv2.Operator{{PublicKey: attest.SchnorrPublicKey(sk1)}, {PublicKey: attest.SchnorrPublicKey(sk2)}}}
	registry, err := NewDefaultRegistry(nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	runtime := &Runtime{OperatorID: 1, SecretKey: sk1, Set: set, OperatorIDs: []uint8{1, 2}, Peers: []Peer{{ID: 2, URL: "http://127.0.0.1:8082"}}, NetworkDescriptor: network, Registry: registry}
	handler := runtime.Handler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/ready", nil))
	if recorder.Code != 503 {
		t.Fatalf("readiness without durable store returned %d, want 503", recorder.Code)
	}
	// Liveness must remain independent from the durable-store readiness check.
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/healthz", nil))
	if recorder.Code != 200 {
		t.Fatalf("liveness returned %d, want 200", recorder.Code)
	}
}

func TestV2ReadAPIExposesRegistryAndOperatorSet(t *testing.T) {
	sk1, sk2 := big.NewInt(111), big.NewInt(222)
	network := "aztec:testnet:vdi-api-test"
	networkID, err := attestv2.NetworkID(network)
	if err != nil {
		t.Fatal(err)
	}
	set := attestv2.OperatorSet{ID: 12, NetworkID: networkID, Threshold: 2, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: []attestv2.Operator{{PublicKey: attest.SchnorrPublicKey(sk1)}, {PublicKey: attest.SchnorrPublicKey(sk2)}}}
	registry, err := NewDefaultRegistry(nil, func() time.Time { return time.Unix(1_800_000_000, 0) })
	if err != nil {
		t.Fatal(err)
	}
	runtime := &Runtime{OperatorID: 1, SecretKey: sk1, Set: set, OperatorIDs: []uint8{1, 2}, Peers: []Peer{{ID: 2, URL: "http://127.0.0.1:8082"}}, NetworkDescriptor: network, Registry: registry, Clock: func() time.Time { return time.Unix(1_800_000_000, 0) }}
	handler := runtime.Handler()
	for _, path := range []string{"/v2/feeds", "/v2/operator-set", "/v2/status", "/healthz", "/v2/feeds/DRAND/MAINNET"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest("GET", path, nil))
		if recorder.Code != 200 {
			t.Fatalf("GET %s returned %d: %s", path, recorder.Code, recorder.Body.String())
		}
	}
}

func TestPeerSignRequestRequiresAuthenticatedElectedLeader(t *testing.T) {
	sk1, sk2 := big.NewInt(333), big.NewInt(444)
	network := "aztec:testnet:vdi-auth-test"
	networkID, err := attestv2.NetworkID(network)
	if err != nil {
		t.Fatal(err)
	}
	set := attestv2.OperatorSet{ID: 15, NetworkID: networkID, Threshold: 2, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: []attestv2.Operator{{PublicKey: attest.SchnorrPublicKey(sk1)}, {PublicKey: attest.SchnorrPublicKey(sk2)}}}
	clock := func() time.Time { return time.Unix(1_800_000_000, 0) }
	value, err := DecimalV2("AUTH/TEST", "TEST", "9.99", 2)
	if err != nil {
		t.Fatal(err)
	}
	value.ObservedAt = uint64(clock().Unix()) - 2
	value.Manifest = map[string]any{"source": "test"}
	registry := NewFeedRegistry()
	if err := registry.Register(FeedDefinition{ID: "AUTH/TEST", Category: CategoryNumeric, ValueType: ValueDecimal, Schema: "uint", SchemaVersion: 1, Enabled: true}, func(context.Context) (V2Value, error) { return value, nil }); err != nil {
		t.Fatal(err)
	}
	runtime := &Runtime{OperatorID: 1, SecretKey: sk1, Set: set, OperatorIDs: []uint8{1, 2}, Peers: []Peer{{ID: 2, URL: "http://127.0.0.1:8082"}}, NetworkDescriptor: network, TTL: time.Minute, MaxAge: 30 * time.Second, Tick: 30 * time.Second, Clock: clock, Registry: registry}
	runtime.OperatorID = runtime.Leader("AUTH/TEST", uint64(clock().Unix())/30)
	if runtime.OperatorID == 2 {
		runtime.SecretKey = sk2
		runtime.Peers = []Peer{{ID: 1, URL: "http://127.0.0.1:8081"}}
	}
	if err := runtime.Validate(); err != nil {
		t.Fatal(err)
	}
	_, _, header, err := runtime.headerFor(context.Background(), "AUTH/TEST")
	if err != nil {
		t.Fatal(err)
	}
	request, err := runtime.newSignRequest(context.Background(), header)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.verifySignRequest(request, header); err != nil {
		t.Fatalf("valid elected leader request rejected: %v", err)
	}
	request.OperatorID = 3
	if err := runtime.verifySignRequest(request, header); err == nil {
		t.Fatal("unknown operator request accepted")
	}
}

func TestDecimalV2MatchesNumericReferenceVector(t *testing.T) {
	v, err := DecimalV2("TEST/USD", "USD", "123.456789", 6)
	if err != nil {
		t.Fatal(err)
	}
	wantSchema, _ := hex.DecodeString("a364747970656475696e7464756e697463555344657363616c6506")
	wantValue, _ := hex.DecodeString("a2657363616c65066576616c75651a075bcd15")
	gotValue, err := attestv2.EncodeCanonicalCBOR(v.Value)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(v.Schema, wantSchema) {
		t.Fatalf("schema CBOR mismatch: %x", v.Schema)
	}
	if !bytes.Equal(gotValue, wantValue) {
		t.Fatalf("value CBOR mismatch: %x", gotValue)
	}
}

func TestNewV2ValueSupportsNonNumericFeedTypes(t *testing.T) {
	v, err := NewV2Value("TEXT/STATUS", "string", "text_status", 1,
		map[string]any{"type": "string", "max_length": uint64(128)}, "operational", 1_800_000_000, 1, 0,
		map[string]any{"source": "status-api"})
	if err != nil {
		t.Fatal(err)
	}
	if v.ValueType != "string" || v.SchemaName != "text_status" || v.Value != "operational" {
		t.Fatalf("unexpected typed value: %+v", v)
	}
	if _, err := NewV2Value("TEXT/STATUS", "string", "text_status", 1, map[string]any{"type": "string"}, float64(1.5), 1, 1, 0, nil); err == nil {
		t.Fatal("non-canonical float value accepted")
	}
}

func TestRuntimeRejectsHandlerSchemaDriftAgainstRegistry(t *testing.T) {
	sk1, sk2 := big.NewInt(515), big.NewInt(616)
	network := "aztec:testnet:vdi-schema-drift"
	networkID, err := attestv2.NetworkID(network)
	if err != nil {
		t.Fatal(err)
	}
	set := attestv2.OperatorSet{ID: 18, NetworkID: networkID, Threshold: 2, AllowedSuites: []uint8{attestv2.SuiteGrumpkin}, Operators: []attestv2.Operator{{PublicKey: attest.SchnorrPublicKey(sk1)}, {PublicKey: attest.SchnorrPublicKey(sk2)}}}
	registry := NewFeedRegistry()
	if err := registry.Register(FeedDefinition{ID: "TEXT/STATUS", Category: "status", ValueType: "string", Schema: "text_status", SchemaVersion: 1, Enabled: true}, func(context.Context) (V2Value, error) {
		return NewV2Value("TEXT/STATUS", "string", "wrong_schema", 1, map[string]any{"type": "string"}, "ok", 1_800_000_000, 1, 0, nil)
	}); err != nil {
		t.Fatal(err)
	}
	runtime := &Runtime{OperatorID: 1, SecretKey: sk1, Set: set, OperatorIDs: []uint8{1, 2}, Peers: []Peer{{ID: 2, URL: "http://127.0.0.1:8082"}}, NetworkDescriptor: network, Registry: registry, Clock: func() time.Time { return time.Unix(1_800_000_000, 0) }}
	if _, err := runtime.fetchV2(context.Background(), "TEXT/STATUS"); err == nil {
		t.Fatal("handler schema drift was accepted")
	}
}
