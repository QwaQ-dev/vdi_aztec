package typedfeeds

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
	"github.com/QwaQ-dev/vdi_aztec/internal/attestv2"
	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
)

// Runtime coordinates V2 feed observations, deterministic proposer selection,
// authenticated peer signing, and durable quorum-certificate publication. Each
// signer independently re-observes the feed and validates all commitments.
type Runtime struct {
	OperatorID        uint8
	SecretKey         *big.Int // Reference signer for local testing only.
	ExternalSign      func(context.Context, *big.Int) (attestv2.Signature, error)
	Set               attestv2.OperatorSet
	NetworkDescriptor string
	Peers             []Peer
	OperatorIDs       []uint8 // stable operator ID for each V2 public-key index
	HTTP              *http.Client
	TTL               time.Duration
	MaxAge            time.Duration
	Tick              time.Duration
	AuthMaxSkew       time.Duration
	PeerTimeout       time.Duration
	Clock             func() time.Time
	Store             *store.Store
	NumericFeeds      []config.Feed
	Registry          *FeedRegistry
}

type Peer struct {
	ID  uint8  `json:"id"`
	URL string `json:"url"`
}

type NumericProposal struct {
	Scale       uint8    `json:"scale"`
	Value       uint64   `json:"value"`
	Sources     []string `json:"sources"`
	SourceCount uint16   `json:"source_count"`
	Aggregation string   `json:"aggregation"`
}

type SignRequest struct {
	OperatorID    uint8            `json:"operator_id"`
	OperatorSetID uint32           `json:"operator_set_id"`
	Timestamp     uint64           `json:"timestamp"`
	Header        string           `json:"header"`
	AuthSignature string           `json:"auth_signature"`
	Numeric       *NumericProposal `json:"numeric,omitempty"`
	DrandRound    uint64           `json:"drand_round,omitempty"`
}
type drandRoundContextKey struct{}

func withDrandRound(ctx context.Context, round uint64) context.Context {
	if round == 0 {
		return ctx
	}
	return context.WithValue(ctx, drandRoundContextKey{}, round)
}

func drandRoundFromContext(ctx context.Context) uint64 {
	round, _ := ctx.Value(drandRoundContextKey{}).(uint64)
	return round
}

type SignResponse struct {
	OperatorID uint8  `json:"operator_id"`
	Signature  string `json:"signature"`
}
type CertificateResponse struct {
	FeedID         string `json:"feed_id"`
	Value          any    `json:"value"`
	ValueCBOR      []byte `json:"value_cbor"`
	Schema         []byte `json:"schema_cbor"`
	ManifestCBOR   []byte `json:"manifest_cbor"`
	Header         []byte `json:"header"`
	Certificate    []byte `json:"certificate"`
	Round          uint64 `json:"round"`
	Signers        int    `json:"signers"`
	SourceVerified bool   `json:"source_verified"`
}

func containsSuite(suites []uint8, want uint8) bool {
	for _, suite := range suites {
		if suite == want {
			return true
		}
	}
	return false
}

func (r *Runtime) defaults() error {
	if (r.SecretKey == nil) == (r.ExternalSign == nil) || r.OperatorID == 0 || r.NetworkDescriptor == "" {
		return errors.New("typedfeeds runtime: operator key/id and network descriptor required")
	}
	if err := r.Set.Validate(); err != nil {
		return err
	}
	networkID, err := attestv2.NetworkID(r.NetworkDescriptor)
	if err != nil {
		return err
	}
	if networkID != r.Set.NetworkID {
		return errors.New("typedfeeds runtime: network descriptor does not match operator set network ID")
	}
	if !containsSuite(r.Set.AllowedSuites, attestv2.SuiteGrumpkin) {
		return errors.New("typedfeeds runtime: operator set does not allow the implemented Grumpkin suite")
	}
	if r.Set.Threshold < 2 {
		return errors.New("typedfeeds runtime: V2 quorum threshold must be at least 2")
	}
	if r.Clock == nil {
		r.Clock = time.Now
	}
	if r.HTTP == nil {
		r.HTTP = &http.Client{Timeout: 6 * time.Second}
	}
	if r.TTL == 0 {
		r.TTL = 5 * time.Minute
	}
	if r.MaxAge == 0 {
		r.MaxAge = 2 * time.Minute
	}
	if r.Tick == 0 {
		r.Tick = 30 * time.Second
	}
	if r.AuthMaxSkew == 0 {
		r.AuthMaxSkew = 60 * time.Second
	}
	if r.PeerTimeout == 0 {
		r.PeerTimeout = 5 * time.Second
	}
	if r.TTL < time.Second || r.MaxAge < time.Second || r.Tick < time.Second || r.AuthMaxSkew < time.Second || r.PeerTimeout < time.Second || r.PeerTimeout > 30*time.Second || r.Tick > 24*time.Hour || r.TTL > 30*24*time.Hour || r.MaxAge > 30*24*time.Hour || r.AuthMaxSkew > 10*time.Minute || r.Tick%time.Second != 0 || r.TTL%time.Second != 0 || r.MaxAge%time.Second != 0 || r.AuthMaxSkew%time.Second != 0 {
		return errors.New("typedfeeds runtime: TTL, max-age and tick must be whole positive seconds")
	}
	if len(r.OperatorIDs) != len(r.Set.Operators) {
		return errors.New("typedfeeds runtime: operator ID mapping must match operator set size")
	}
	seen := make(map[uint8]bool, len(r.OperatorIDs))
	localFound := false

	for i, id := range r.OperatorIDs {
		if id == 0 || seen[id] || (i > 0 && id <= r.OperatorIDs[i-1]) {
			return fmt.Errorf("typedfeeds runtime: invalid, duplicate, or unsorted operator ID %d", id)
		}
		seen[id] = true
		pk := r.Set.Operators[i].PublicKey
		if id == r.OperatorID {
			localFound = true
			if r.SecretKey != nil {
				localPK := attest.SchnorrPublicKey(r.SecretKey)
				localFound = pk.X.Cmp(localPK.X) == 0 && pk.Y.Cmp(localPK.Y) == 0
			}
		}
	}
	if !localFound {
		return errors.New("typedfeeds runtime: local operator key does not match operator set")
	}
	peerIDs := make(map[uint8]bool, len(r.Peers))
	for _, peer := range r.Peers {
		if peer.ID == 0 || peer.ID == r.OperatorID || !seen[peer.ID] || peerIDs[peer.ID] {
			return fmt.Errorf("typedfeeds runtime: invalid or duplicate peer operator ID %d", peer.ID)
		}
		peerIDs[peer.ID] = true
		u, err := url.Parse(peer.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("typedfeeds runtime: peer %d has invalid HTTP(S) URL", peer.ID)
		}
	}
	if len(peerIDs) != len(r.OperatorIDs)-1 {
		return fmt.Errorf("typedfeeds runtime: configured %d peer endpoints, want %d", len(peerIDs), len(r.OperatorIDs)-1)
	}
	if r.Registry == nil {
		registry, err := NewDefaultRegistry(r.NumericFeeds, r.Clock, r.Tick)
		if err != nil {
			return err
		}
		r.Registry = registry
	}
	if len(r.Registry.List()) == 0 {
		return errors.New("typedfeeds runtime: feed registry is empty")
	}
	return nil
}

func (r *Runtime) fetchV2(ctx context.Context, feed string) (V2Value, error) {
	definition, handler, ok := r.Registry.Resolve(feed)
	if !ok {
		return V2Value{}, fmt.Errorf("typedfeeds runtime: unsupported feed %q", feed)
	}
	started := time.Now()
	slog.Debug("typed feed fetch started", "feed", feed, "category", definition.Category, "value_type", definition.ValueType, "schema", definition.Schema)
	v, err := handler(ctx)
	if err != nil {
		slog.Warn("typed feed fetch failed", "feed", feed, "category", definition.Category, "duration", time.Since(started), "error", err)
		return V2Value{}, err
	}
	if v.FeedID != feed {
		return V2Value{}, fmt.Errorf("typedfeeds runtime: handler returned feed %q for request %q", v.FeedID, feed)
	}
	if v.ValueType != definition.ValueType || v.SchemaName != definition.Schema || v.SchemaVersion != definition.SchemaVersion {
		return V2Value{}, fmt.Errorf("typedfeeds runtime: handler schema metadata does not match registry for %s", feed)
	}
	if len(v.Schema) == 0 || v.Value == nil || v.ObservedAt == 0 || v.SourceCount == 0 {
		err := fmt.Errorf("typedfeeds runtime: handler returned incomplete observation for %s (schema_bytes=%d value_nil=%t observed_at=%d source_count=%d)", feed, len(v.Schema), v.Value == nil, v.ObservedAt, v.SourceCount)
		slog.Warn("typed feed validation failed", "feed", feed, "duration", time.Since(started), "error", err)
		return V2Value{}, err
	}
	slog.Debug("typed feed fetch succeeded", "feed", feed, "category", definition.Category, "value_type", definition.ValueType, "duration", time.Since(started), "observed_at", v.ObservedAt, "source_count", v.SourceCount, "schema_bytes", len(v.Schema))
	return v, nil
}

func (r *Runtime) maxAgeForFeed(definition FeedDefinition) time.Duration {
	if definition.MaxAgeSeconds > 0 {
		return time.Duration(definition.MaxAgeSeconds) * time.Second
	}
	return r.MaxAge
}

func (r *Runtime) headerFor(ctx context.Context, feed string) (V2Value, attestv2.Header, []byte, error) {
	v, e := r.fetchV2(ctx, feed)
	if e != nil {
		return V2Value{}, attestv2.Header{}, nil, e
	}
	clockNow := uint64(r.Clock().Unix())
	maxAge := r.MaxAge
	if definition, _, ok := r.Registry.Resolve(feed); ok {
		maxAge = r.maxAgeForFeed(definition)
	}
	if v.ObservedAt > clockNow {
		if v.ObservedAt-clockNow > 30 {
			return V2Value{}, attestv2.Header{}, nil, errors.New("typedfeeds runtime: local observation timestamp is too far in the future")
		}
	} else if clockNow-v.ObservedAt > uint64(maxAge.Seconds()) {
		return V2Value{}, attestv2.Header{}, nil, fmt.Errorf("typedfeeds runtime: local observation is stale (age=%ds max_age=%s)", clockNow-v.ObservedAt, maxAge)
	}
	now := clockNow
	if v.ObservedAt > now {
		now = v.ObservedAt
	}
	v.IssuedAt = now
	v.ValidUntil = now + uint64(r.TTL.Seconds())
	v.RoundID = uint64(now / uint64(r.Tick.Seconds()))
	v.OperatorSetID = r.Set.ID
	h, e := BuildHeader(v, r.NetworkDescriptor, attestv2.SuiteGrumpkin)
	if e != nil {
		return V2Value{}, h, nil, e
	}
	b, e := h.Encode()
	return v, h, b, e
}

// SignHeaderForFeed is the strict peer-signing path for enum/object feeds and
// for callers that require exact local value and provenance equality.
func (r *Runtime) SignHeaderForFeed(ctx context.Context, raw []byte) (attestv2.Signature, error) {
	return r.signHeaderForFeed(ctx, raw, nil)
}

func (r *Runtime) SignProposalForFeed(ctx context.Context, raw []byte, numeric *NumericProposal) (attestv2.Signature, error) {
	return r.signHeaderForFeed(ctx, raw, numeric)
}

func (r *Runtime) signHeaderForFeed(ctx context.Context, raw []byte, numeric *NumericProposal) (attestv2.Signature, error) {
	if err := r.defaults(); err != nil {
		return attestv2.Signature{}, err
	}
	if r.Store == nil {
		return attestv2.Signature{}, errors.New("typedfeeds runtime: durable store required for anti-equivocation")
	}
	h, e := attestv2.Decode(raw)
	if e != nil {
		return attestv2.Signature{}, e
	}
	if h.NetworkID != r.Set.NetworkID || h.OperatorSetID != r.Set.ID {
		return attestv2.Signature{}, errors.New("typedfeeds runtime: wrong network/operator set")
	}
	now := uint64(r.Clock().Unix())
	if h.IssuedAt > now+30 || h.ValidUntil <= now || h.ValidUntil-h.IssuedAt > uint64(r.TTL.Seconds()) {
		return attestv2.Signature{}, errors.New("typedfeeds runtime: header outside allowed validity window")
	}
	if h.RoundID != h.IssuedAt/uint64(r.Tick.Seconds()) {
		return attestv2.Signature{}, errors.New("typedfeeds runtime: round id does not match issuance slot")
	}
	definition, _, ok := r.Registry.ResolveID(h.FeedID)
	if !ok {
		return attestv2.Signature{}, errors.New("typedfeeds runtime: feed not in V2 registry")
	}
	feed := definition.ID
	maxAge := r.maxAgeForFeed(definition)
	if definition.Category == CategoryRandom && strings.HasPrefix(feed, "DRAND/") && drandRoundFromContext(ctx) == 0 {
		return attestv2.Signature{}, errors.New("typedfeeds runtime: drand proposal must pin an exact beacon round")
	}
	v, e := r.fetchV2(ctx, feed)
	if e != nil {
		return attestv2.Signature{}, e
	}
	schema, e := attestv2.SchemaHash(v.Schema)
	if e != nil {
		return attestv2.Signature{}, e
	}
	value, e := attestv2.EncodeCanonicalCBOR(v.Value)
	if e != nil {
		return attestv2.Signature{}, e
	}
	valueHash, e := attestv2.ValueHash(schema, value)
	if e != nil {
		return attestv2.Signature{}, e
	}
	if schema != h.SchemaHash {
		return attestv2.Signature{}, errors.New("typedfeeds runtime: local schema differs from proposed header")
	}
	if definition.Category == CategoryNumeric && definition.QuorumToleranceBPS > 0 {
		if numeric == nil {
			return attestv2.Signature{}, errors.New("typedfeeds runtime: numeric proposal payload is required")
		}
		for _, configured := range r.NumericFeeds {
			if configured.ID != feed {
				continue
			}
			for _, name := range numeric.Sources {
				if _, ok := configured.Sources[name]; !ok {
					return attestv2.Signature{}, errors.New("numeric source outside feed registry")
				}
			}
			break
		}
		if err := validateNumericProposal(definition, v, h, *numeric, maxAge); err != nil {
			return attestv2.Signature{}, err
		}
	} else {
		if numeric != nil {
			return attestv2.Signature{}, errors.New("typedfeeds runtime: numeric proposal supplied for non-numeric feed")
		}
		if valueHash != h.ValueHash {
			return attestv2.Signature{}, errors.New("typedfeeds runtime: local source value differs from proposed header")
		}
		if v.SourceCount != h.SourceCount || v.AggregationID != h.AggregationID {
			return attestv2.Signature{}, errors.New("typedfeeds runtime: local source metadata differs from proposed header")
		}
		if definition.Category == CategoryRandom && v.ObservedAt != h.ObservedAt {
			return attestv2.Signature{}, errors.New("drand observation must match beacon time")
		}
		if v.ObservedAt < h.ObservedAt {
			return attestv2.Signature{}, errors.New("typedfeeds runtime: proposal observation is newer than local observation")
		}
		manifestCBOR, err := attestv2.EncodeCanonicalCBOR(v.Manifest)
		if err != nil {
			return attestv2.Signature{}, err
		}
		sourceCommitment, err := attestv2.SourceCommitment(manifestCBOR)
		if err != nil {
			return attestv2.Signature{}, err
		}
		if sourceCommitment != h.SourceCommitment {
			return attestv2.Signature{}, errors.New("typedfeeds runtime: local source commitment differs from proposed header")
		}
	}
	now = uint64(r.Clock().Unix())
	if h.ObservedAt > now+30 || (h.ObservedAt <= now && now-h.ObservedAt > uint64(maxAge.Seconds())) || h.ObservedAt > h.IssuedAt {
		return attestv2.Signature{}, fmt.Errorf("typedfeeds runtime: source observation too old or future for proposal (max_age=%s)", maxAge)
	}
	return r.signAndClaim(ctx, feed, h, raw)
}

func validateNumericProposal(definition FeedDefinition, local V2Value, header attestv2.Header, proposal NumericProposal, maxObservationSkew time.Duration) error {
	if proposal.Scale != definition.Decimals || proposal.SourceCount == 0 || int(proposal.SourceCount) != len(proposal.Sources) || proposal.SourceCount != header.SourceCount || header.AggregationID != 1 || proposal.Aggregation != "vdi_median_deviation_v1" {
		return errors.New("typedfeeds runtime: malformed numeric proposal metadata")
	}
	if definition.MinSources > 0 && proposal.SourceCount < definition.MinSources {
		return errors.New("typedfeeds runtime: proposed numeric source count is below feed minimum")
	}
	for i, source := range proposal.Sources {
		if strings.TrimSpace(source) == "" || (i > 0 && proposal.Sources[i-1] >= source) {
			return errors.New("typedfeeds runtime: numeric proposal sources must be non-empty, unique and sorted")
		}
	}
	proposedValue := map[string]any{"scale": proposal.Scale, "value": proposal.Value}
	valueCBOR, err := attestv2.EncodeCanonicalCBOR(proposedValue)
	if err != nil {
		return err
	}
	valueHash, err := attestv2.ValueHash(header.SchemaHash, valueCBOR)
	if err != nil {
		return err
	}
	if valueHash != header.ValueHash {
		return errors.New("typedfeeds runtime: numeric proposal value does not match header commitment")
	}
	manifest := map[string]any{"sources": proposal.Sources, "source_count": int(proposal.SourceCount), "aggregation": proposal.Aggregation}
	manifestCBOR, err := attestv2.EncodeCanonicalCBOR(manifest)
	if err != nil {
		return err
	}
	commitment, err := attestv2.SourceCommitment(manifestCBOR)
	if err != nil {
		return err
	}
	if commitment != header.SourceCommitment {
		return errors.New("typedfeeds runtime: numeric proposal manifest does not match source commitment")
	}
	if local.SourceCount < definition.MinSources || local.AggregationID != header.AggregationID {
		return errors.New("typedfeeds runtime: local numeric observation does not meet source/aggregation policy")
	}
	localMap, ok := local.Value.(map[string]any)
	if !ok {
		return errors.New("typedfeeds runtime: local numeric value has unexpected representation")
	}
	localValue, ok := localMap["value"].(uint64)
	if !ok {
		return errors.New("typedfeeds runtime: local numeric value is not uint64")
	}
	localScale, ok := localMap["scale"].(uint8)
	if !ok || localScale != proposal.Scale || localValue == 0 || proposal.Value == 0 {
		return errors.New("typedfeeds runtime: local numeric scale/value is invalid")
	}
	diff := new(big.Int).Sub(new(big.Int).SetUint64(localValue), new(big.Int).SetUint64(proposal.Value))
	diff.Abs(diff)
	left := new(big.Int).Mul(diff, big.NewInt(10_000))
	right := new(big.Int).Mul(new(big.Int).SetUint64(proposal.Value), new(big.Int).SetUint64(uint64(definition.QuorumToleranceBPS)))
	if definition.QuorumToleranceBPS == 0 || left.Cmp(right) > 0 {
		return fmt.Errorf("typedfeeds runtime: local numeric observation exceeds quorum tolerance (%d bps)", definition.QuorumToleranceBPS)
	}
	// Operators observe independently. A fixed 30-second equality window is
	// incompatible with feeds whose providers refresh on different schedules
	// (and with staggered round execution). The proposal's value is still
	// checked against the local value above, while both observations are
	// independently constrained by MaxAge in the signing path. Therefore the
	// permitted timestamp skew is bounded by the runtime's freshness window.
	if maxObservationSkew < time.Second {
		return errors.New("typedfeeds runtime: numeric observation skew limit is not configured")
	}
	skew := local.ObservedAt
	if header.ObservedAt > skew {
		skew = header.ObservedAt
	}
	if skew-local.ObservedAt > uint64(maxObservationSkew/time.Second) || skew-header.ObservedAt > uint64(maxObservationSkew/time.Second) {
		return fmt.Errorf("typedfeeds runtime: numeric observation timestamp skew exceeds max age (%s)", maxObservationSkew)
	}
	return nil
}

func (r *Runtime) signDigest(ctx context.Context, digest *big.Int) (attestv2.Signature, error) {
	if r.ExternalSign == nil {
		return attestv2.SignDigest(r.SecretKey, digest)
	}
	sig, err := r.ExternalSign(ctx, digest)
	if err != nil {
		return attestv2.Signature{}, err
	}
	for i, id := range r.OperatorIDs {
		if id == r.OperatorID && attestv2.VerifyDigest(r.Set.Operators[i].PublicKey, digest, sig) {
			return sig, nil
		}
	}
	return attestv2.Signature{}, errors.New("external signer returned an invalid signature for this operator")
}

func (r *Runtime) signAndClaim(ctx context.Context, feed string, h attestv2.Header, raw []byte) (attestv2.Signature, error) {
	if r.Store == nil {
		return attestv2.Signature{}, errors.New("typedfeeds runtime: durable store required for anti-equivocation")
	}
	digest, err := attestv2.HeaderDigest(h)
	if err != nil {
		return attestv2.Signature{}, err
	}
	var sig attestv2.Signature
	claimed, err := r.Store.ReserveTypedHeader(feed, h.RoundID, raw)
	if err != nil {
		return sig, err
	}
	if len(claimed) == 0 {
		sig, err = r.signDigest(ctx, digest)
		if err != nil {
			return attestv2.Signature{}, err
		}
		claimed, err = r.Store.ClaimTypedSignature(feed, h.RoundID, raw, sig[:])
		if err != nil {
			return attestv2.Signature{}, err
		}
	}
	if len(claimed) != len(sig) {
		return attestv2.Signature{}, errors.New("typedfeeds: invalid persisted signature")
	}
	copy(sig[:], claimed)
	return sig, nil
}

var typedMessageDomain = [16]byte{'V', 'D', 'I', '-', 'T', 'Y', 'P', 'E', 'D', '-', 'M', 'S', 'G', '-', 'V', '1'}

func typedMessageDigest(operatorID uint8, setID uint32, timestamp uint64, header []byte) *big.Int {
	buf := make([]byte, 0, 16+1+4+8+32)
	buf = append(buf, typedMessageDomain[:]...)
	buf = append(buf, operatorID)
	buf = binary.BigEndian.AppendUint32(buf, setID)
	buf = binary.BigEndian.AppendUint64(buf, timestamp)
	headerHash := sha256.Sum256(header)
	buf = append(buf, headerHash[:]...)
	digest := sha256.Sum256(buf)
	fieldElement := new(big.Int).SetBytes(digest[:])
	return fieldElement.Mod(fieldElement, attest.FieldR)
}

func (r *Runtime) newSignRequest(ctx context.Context, header []byte) (SignRequest, error) {
	timestamp := uint64(r.Clock().Unix())
	digest := typedMessageDigest(r.OperatorID, r.Set.ID, timestamp, header)
	sig, err := r.signDigest(ctx, digest)
	if err != nil {
		return SignRequest{}, err
	}
	return SignRequest{OperatorID: r.OperatorID, OperatorSetID: r.Set.ID, Timestamp: timestamp,
		Header: base64.StdEncoding.EncodeToString(header), AuthSignature: base64.StdEncoding.EncodeToString(sig[:])}, nil
}

func (r *Runtime) newSignRequestForValue(ctx context.Context, header []byte, value V2Value) (SignRequest, error) {
	request, err := r.newSignRequest(ctx, header)
	if err != nil {
		return SignRequest{}, err
	}
	definition, _, registered := r.Registry.Resolve(value.FeedID)
	if !registered {
		return SignRequest{}, nil
	}
	if definition.Category == CategoryRandom && strings.HasPrefix(value.FeedID, "DRAND/") {
		if object, ok := value.Value.(map[string]any); ok {
			if round, ok := object["round"].(uint64); ok && round > 0 {
				request.DrandRound = round
			}
		}
		if request.DrandRound == 0 {
			return SignRequest{}, errors.New("typedfeeds runtime: drand proposal is missing beacon round")
		}
	}
	if definition.Category != CategoryNumeric || definition.QuorumToleranceBPS == 0 {
		return request, nil
	}
	valueMap, ok := value.Value.(map[string]any)
	if !ok {
		return SignRequest{}, errors.New("typedfeeds runtime: numeric value has unexpected representation")
	}
	scale, scaleOK := valueMap["scale"].(uint8)
	numericValue, valueOK := valueMap["value"].(uint64)
	manifest, manifestOK := value.Manifest.(map[string]any)
	if !scaleOK || !valueOK || !manifestOK {
		return SignRequest{}, errors.New("typedfeeds runtime: numeric value/manifest metadata is incomplete")
	}
	sources, sourcesOK := manifest["sources"].([]string)
	sourceCount, countOK := manifest["source_count"].(int)
	aggregation, aggregationOK := manifest["aggregation"].(string)
	if !sourcesOK || !countOK || !aggregationOK || sourceCount < 0 || sourceCount > 65535 {
		return SignRequest{}, errors.New("typedfeeds runtime: numeric manifest has unexpected representation")
	}
	request.Numeric = &NumericProposal{Scale: scale, Value: numericValue, Sources: append([]string(nil), sources...), SourceCount: uint16(sourceCount), Aggregation: aggregation}
	return request, nil
}

func (r *Runtime) verifySignRequest(in SignRequest, header []byte) error {
	if in.OperatorID == 0 || in.OperatorSetID != r.Set.ID || in.Timestamp == 0 || in.Timestamp > uint64(^uint64(0)>>1) {
		return errors.New("typedfeeds runtime: invalid peer request identity")
	}
	index := -1
	for i, id := range r.OperatorIDs {
		if id == in.OperatorID {
			index = i
			break
		}
	}
	if index < 0 {
		return errors.New("typedfeeds runtime: peer is not in operator set")
	}
	proposed, err := attestv2.Decode(header)
	if err != nil {
		return err
	}
	if proposed.OperatorSetID != r.Set.ID || proposed.NetworkID != r.Set.NetworkID {
		return errors.New("typedfeeds runtime: peer proposal targets a different network/operator set")
	}
	definition, _, ok := r.Registry.ResolveID(proposed.FeedID)
	if !ok || r.Leader(definition.ID, proposed.RoundID) != in.OperatorID {
		return errors.New("typedfeeds runtime: peer request is not from the elected feed proposer")
	}
	now := r.Clock().Unix()
	delta := now - int64(in.Timestamp)
	if delta < 0 {
		delta = -delta
	}
	if delta > int64(r.AuthMaxSkew/time.Second) {
		return errors.New("typedfeeds runtime: peer request timestamp outside allowed window")
	}
	rawSig, err := base64.StdEncoding.DecodeString(in.AuthSignature)
	if err != nil || len(rawSig) != 64 {
		return errors.New("typedfeeds runtime: malformed peer authentication signature")
	}
	var sig attestv2.Signature
	copy(sig[:], rawSig)
	digest := typedMessageDigest(in.OperatorID, in.OperatorSetID, in.Timestamp, header)
	if !attestv2.VerifyDigest(r.Set.Operators[index].PublicKey, digest, sig) {
		return errors.New("typedfeeds runtime: invalid peer authentication signature")
	}
	return nil
}

func (r *Runtime) Handler() http.Handler {
	if err := r.defaults(); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "V2 runtime unavailable: "+err.Error(), http.StatusServiceUnavailable)
		})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/feeds", r.listFeeds)
	mux.HandleFunc("GET /v2/operator-set", r.getOperatorSet)
	mux.HandleFunc("GET /v2/status", r.getStatus)
	mux.HandleFunc("GET /healthz", r.getStatus) // liveness: process is serving HTTP
	mux.HandleFunc("GET /ready", r.getReady)    // readiness: config and durable storage are usable
	mux.HandleFunc("GET /v2/feeds/{feed...}", r.getFeed)
	mux.HandleFunc("GET /v2/attestations/{feed...}", r.getAttestation)
	mux.HandleFunc("/v2/typed/sign", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		var in SignRequest
		if e := decodeTypedJSON(w, req, 64<<10, &in); e != nil {
			http.Error(w, e.Error(), http.StatusBadRequest)
			return
		}
		raw, e := base64.StdEncoding.DecodeString(in.Header)
		if e != nil {
			http.Error(w, "invalid header base64", 400)
			return
		}
		if e := r.verifySignRequest(in, raw); e != nil {
			http.Error(w, e.Error(), http.StatusUnauthorized)
			return
		}
		sig, e := r.SignProposalForFeed(withDrandRound(req.Context(), in.DrandRound), raw, in.Numeric)
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		json.NewEncoder(w).Encode(SignResponse{OperatorID: r.OperatorID, Signature: base64.StdEncoding.EncodeToString(sig[:])})
	})

	mux.HandleFunc("GET /v2/typed/latest", func(w http.ResponseWriter, req *http.Request) {
		if r.Store == nil {
			http.Error(w, "V2 persistence disabled", 503)
			return
		}
		feed := req.URL.Query().Get("feed_id")
		if feed == "" {
			http.Error(w, "feed_id required", 400)
			return
		}
		if _, _, ok := r.Registry.Resolve(feed); !ok {
			http.Error(w, "unknown feed", http.StatusNotFound)
			return
		}
		out, e := r.Store.LatestTyped(feed)
		if e != nil {
			if errors.Is(e, store.ErrNotFound) {
				http.Error(w, "attestation not found", http.StatusNotFound)
			} else {
				http.Error(w, "failed to load attestation", http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("GET /v2/typed/attestations/{feed}/{round}", func(w http.ResponseWriter, req *http.Request) {
		if r.Store == nil {
			http.Error(w, "V2 persistence disabled", 503)
			return
		}
		round, e := strconv.ParseUint(req.PathValue("round"), 10, 64)
		if e != nil {
			http.Error(w, "invalid round", 400)
			return
		}
		feed := req.PathValue("feed")
		if _, _, ok := r.Registry.Resolve(feed); !ok {
			http.Error(w, "unknown feed", http.StatusNotFound)
			return
		}
		out, e := r.Store.TypedByRound(feed, round)
		if e != nil {
			if errors.Is(e, store.ErrNotFound) {
				http.Error(w, "attestation not found", http.StatusNotFound)
			} else {
				http.Error(w, "failed to load attestation", http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "operator": r.OperatorID, "operator_set_id": r.Set.ID, "protocol": "attestation-v2-typed"})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if req.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, req)
	})
}

// listFeeds exposes the same registry used by proposer and signer paths.
func (r *Runtime) listFeeds(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	writeTypedJSON(w, http.StatusOK, map[string]any{"feeds": r.Registry.List()})
}

func (r *Runtime) getOperatorSet(w http.ResponseWriter, _ *http.Request) {
	type operator struct {
		Index      int    `json:"index"`
		OperatorID uint8  `json:"operator_id"`
		PublicKeyX string `json:"public_key_x"`
		PublicKeyY string `json:"public_key_y"`
	}
	operators := make([]operator, len(r.Set.Operators))
	for i, op := range r.Set.Operators {
		operators[i] = operator{Index: i, OperatorID: r.OperatorIDs[i], PublicKeyX: fmt.Sprintf("0x%064x", op.PublicKey.X), PublicKeyY: fmt.Sprintf("0x%064x", op.PublicKey.Y)}
	}
	writeTypedJSON(w, http.StatusOK, map[string]any{
		"id": r.Set.ID, "network_id": "0x" + hex.EncodeToString(r.Set.NetworkID[:]),
		"threshold": r.Set.Threshold, "allowed_suites": r.Set.AllowedSuites,
		"operators": operators, "network_descriptor": r.NetworkDescriptor,
	})
}

func (r *Runtime) getStatus(w http.ResponseWriter, _ *http.Request) {
	now := r.Clock().UTC()
	tickSeconds := int64(r.Tick / time.Second)
	currentRound := uint64(0)
	proposers := make(map[string]uint8)
	if tickSeconds > 0 {
		currentRound = uint64(now.Unix() / tickSeconds)
		for _, feed := range r.SchedulerFeeds() {
			proposers[feed] = r.Leader(feed, currentRound)
		}
	}
	writeTypedJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "protocol": "attestation-v2", "operator_id": r.OperatorID,
		"operator_set_id": r.Set.ID, "threshold": r.Set.Threshold,
		"operator_count": len(r.Set.Operators), "tick_seconds": tickSeconds,
		"current_round": currentRound, "proposers": proposers,
		"feed_count": len(r.Registry.List()), "time": now.Unix(),
	})
}

// getReady reports readiness separately from liveness. A running HTTP process
// is not ready to participate if its durable anti-equivocation store is absent.
func (r *Runtime) getReady(w http.ResponseWriter, _ *http.Request) {
	if err := r.defaults(); err != nil {
		writeTypedJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "reason": err.Error()})
		return
	}
	if r.Store == nil {
		writeTypedJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "reason": "durable signing store is not configured"})
		return
	}
	if err := r.Store.Ping(); err != nil {
		writeTypedJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "reason": "durable signing store unavailable"})
		return
	}
	writeTypedJSON(w, http.StatusOK, map[string]any{"status": "ready", "protocol": "attestation-v2", "operator_id": r.OperatorID, "operator_set_id": r.Set.ID})
}

func (r *Runtime) getFeed(w http.ResponseWriter, req *http.Request) {
	feed := strings.Trim(req.PathValue("feed"), "/")
	definition, _, ok := r.Registry.Resolve(feed)
	if !ok {
		http.Error(w, "unknown feed", http.StatusNotFound)
		return
	}
	writeTypedJSON(w, http.StatusOK, definition)
}

func (r *Runtime) getAttestation(w http.ResponseWriter, req *http.Request) {
	if r.Store == nil {
		http.Error(w, "V2 persistence disabled", http.StatusServiceUnavailable)
		return
	}
	path := strings.Trim(req.PathValue("feed"), "/")
	cut := strings.LastIndex(path, "/")
	if cut <= 0 {
		http.Error(w, "expected /v2/attestations/{feed}/latest or /{round}", http.StatusBadRequest)
		return
	}
	feed, target := path[:cut], path[cut+1:]
	if _, _, ok := r.Registry.Resolve(feed); !ok {
		http.Error(w, "unknown feed", http.StatusNotFound)
		return
	}
	var (
		out map[string]any
		err error
	)
	if target == "latest" {
		out, err = r.Store.LatestTyped(feed)
	} else {
		round, parseErr := strconv.ParseUint(target, 10, 64)
		if parseErr != nil {
			http.Error(w, "invalid round", http.StatusBadRequest)
			return
		}
		out, err = r.Store.TypedByRound(feed, round)
	}
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "attestation not found", http.StatusNotFound)
		} else {
			http.Error(w, "failed to load attestation", http.StatusInternalServerError)
		}
		return
	}
	writeTypedJSON(w, http.StatusOK, out)
}

func decodeTypedJSON(w http.ResponseWriter, req *http.Request, maxBytes int64, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, maxBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values are not allowed")
		}
		return err
	}
	return nil
}

func writeTypedJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// Attest observes locally, gathers independent peer signatures, verifies every
// signature while assembling the certificate, and emits the canonical wire bytes.
func (r *Runtime) Attest(ctx context.Context, feed string) (CertificateResponse, error) {
	if e := r.defaults(); e != nil {
		return CertificateResponse{}, e
	}
	if r.Store == nil {
		return CertificateResponse{}, errors.New("typedfeeds runtime: durable store required for anti-equivocation")
	}
	v, h, header, e := r.headerFor(ctx, feed)
	if e != nil {
		return CertificateResponse{}, e
	}
	if leader := r.Leader(feed, h.RoundID); leader != r.OperatorID {
		return CertificateResponse{}, fmt.Errorf("typedfeeds runtime: operator %d is not proposer for feed %s round %d (leader %d)", r.OperatorID, feed, h.RoundID, leader)
	}
	return r.collectCertificate(ctx, feed, v, h, header)
}

func (r *Runtime) collectCertificate(ctx context.Context, feed string, v V2Value, h attestv2.Header, header []byte) (CertificateResponse, error) {
	local, e := r.signAndClaim(ctx, feed, h, header)
	if e != nil {
		return CertificateResponse{}, e
	}
	sigs := map[int]attestv2.Signature{}
	peerFailures := make([]string, 0, len(r.Peers))
	selfIndex := -1
	for i, id := range r.OperatorIDs {
		if id == r.OperatorID {
			selfIndex = i
		}
	}
	if selfIndex < 0 {
		return CertificateResponse{}, errors.New("typedfeeds runtime: local key not in operator set")
	}
	sigs[selfIndex] = local
	type peerResult struct {
		index int
		id    uint8
		sig   attestv2.Signature
		err   error
	}
	peerCtx, cancelPeers := context.WithCancel(ctx)
	defer cancelPeers()
	// All peers authenticate the same proposer, header and timestamp.
	request, err := r.newSignRequestForValue(peerCtx, header, v)
	if err != nil {
		return CertificateResponse{}, fmt.Errorf("create peer request: %w", err)
	}
	body, err := json.Marshal(request)
	if err != nil {
		return CertificateResponse{}, fmt.Errorf("encode peer request: %w", err)
	}
	results := make(chan peerResult, len(r.Peers))
	launched := 0
	for _, peer := range r.Peers {
		if peer.ID == r.OperatorID || peer.URL == "" {
			continue
		}
		idx := -1
		for i := range r.Set.Operators {
			if r.OperatorIDs[i] == peer.ID {
				idx = i
				break
			}
		}
		if idx < 0 {
			continue
		}
		launched++
		go func(peer Peer, idx int) {
			result := peerResult{index: idx, id: peer.ID}
			defer func() { results <- result }()
			callCtx, cancel := context.WithTimeout(peerCtx, r.PeerTimeout)
			defer cancel()
			req, err := http.NewRequestWithContext(callCtx, http.MethodPost, strings.TrimRight(peer.URL, "/")+"/v2/typed/sign", bytes.NewReader(body))
			if err != nil {
				result.err = fmt.Errorf("build request: %w", err)
				return
			}
			req.Header.Set("Content-Type", "application/json")
			resp, err := r.HTTP.Do(req)
			if err != nil {
				result.err = fmt.Errorf("transport: %w", err)
				return
			}
			defer resp.Body.Close()
			responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
			if err != nil {
				result.err = fmt.Errorf("response read: %w", err)
				return
			}
			if resp.StatusCode != http.StatusOK {
				result.err = fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(responseBody)))
				return
			}
			var sr SignResponse
			if err := json.Unmarshal(responseBody, &sr); err != nil {
				result.err = fmt.Errorf("invalid response: %w", err)
				return
			}
			if sr.OperatorID != peer.ID {
				result.err = fmt.Errorf("returned operator id %d", sr.OperatorID)
				return
			}
			sigBytes, err := base64.StdEncoding.DecodeString(sr.Signature)
			if err != nil || len(sigBytes) != 64 {
				result.err = errors.New("malformed signature")
				return
			}
			copy(result.sig[:], sigBytes)
			if !attestv2.VerifyDigest(r.Set.Operators[idx].PublicKey, mustDigest(h), result.sig) {
				result.err = errors.New("signature verification failed")
				return
			}
		}(peer, idx)
	}
	for received := 0; received < launched; received++ {
		select {
		case <-ctx.Done():
			peerFailures = append(peerFailures, "peer collection cancelled: "+ctx.Err().Error())
			received = launched
		case result := <-results:
			if result.err != nil {
				peerFailures = append(peerFailures, fmt.Sprintf("peer %d: %v", result.id, result.err))
				continue
			}
			sigs[result.index] = result.sig
			if len(sigs) >= int(r.Set.Threshold) {
				cancelPeers()
				received = launched
			}
		}
	}

	cert, e := MakeCertificate(r.Set, h, sigs)
	if e != nil {
		message := fmt.Sprintf("typedfeeds runtime: quorum not reached (%d/%d): %v", len(sigs), r.Set.Threshold, e)
		if len(peerFailures) > 0 {
			message += "; peer rejections: " + strings.Join(peerFailures, "; ")
		}
		return CertificateResponse{}, errors.New(message)
	}
	jsonValue, marshalErr := json.Marshal(v.Value)
	if marshalErr != nil {
		return CertificateResponse{}, marshalErr
	}
	valueCBOR, marshalErr := attestv2.EncodeCanonicalCBOR(v.Value)
	if marshalErr != nil {
		return CertificateResponse{}, marshalErr
	}
	manifestCBOR, marshalErr := attestv2.EncodeCanonicalCBOR(v.Manifest)
	if marshalErr != nil {
		return CertificateResponse{}, marshalErr
	}
	if saveErr := r.Store.SaveTypedCertificate(store.TypedCertificate{FeedID: feed, Round: h.RoundID, IssuedAt: h.IssuedAt, ValidUntil: h.ValidUntil, Value: jsonValue, ValueCBOR: valueCBOR, Schema: v.Schema, Manifest: manifestCBOR, Header: header, Certificate: cert, Signers: len(sigs), SourceVerified: v.SourceVerified}); saveErr != nil {
		return CertificateResponse{}, saveErr
	}
	return CertificateResponse{FeedID: feed, Value: v.Value, ValueCBOR: valueCBOR, Schema: v.Schema, ManifestCBOR: manifestCBOR, Header: header, Certificate: cert, Round: h.RoundID, Signers: len(sigs), SourceVerified: v.SourceVerified}, nil
}
func mustDigest(h attestv2.Header) *big.Int { d, _ := attestv2.HeaderDigest(h); return d }

// Validate checks the runtime config before serving requests.
func (r *Runtime) Validate() error {
	if err := r.defaults(); err != nil {
		return err
	}
	if r.ExternalSign == nil {
		return nil
	}
	// Prove possession before advertising readiness with an unavailable or wrong key.
	challenge, err := rand.Int(rand.Reader, attest.FieldR)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = r.signDigest(ctx, challenge)
	return err
}

// SchedulerFeeds returns the sorted set of registered feeds.
func (r *Runtime) SchedulerFeeds() []string {
	if err := r.defaults(); err != nil {
		return nil
	}
	defs := r.Registry.List()
	out := make([]string, 0, len(defs))
	for _, d := range defs {
		out = append(out, d.ID)
	}
	sort.Strings(out)
	return out
}

func (r *Runtime) Leader(feed string, round uint64) uint8 {
	if len(r.OperatorIDs) == 0 {
		return 0
	}
	id, err := attestv2.FeedID(feed)
	if err != nil {
		return 0
	}
	offset := binary.BigEndian.Uint64(id[24:]) % uint64(len(r.OperatorIDs))
	return r.OperatorIDs[(round+offset)%uint64(len(r.OperatorIDs))]
}

// RunScheduler periodically persists V2 quorum certificates for supported typed feeds.
// Individual feed failures are isolated so one provider outage does not stop the loop.
func (r *Runtime) RunScheduler(ctx context.Context, logf func(string, error)) {
	if err := r.defaults(); err != nil {
		if logf != nil {
			logf("typed V2 scheduler config", err)
		}
		return
	}
	tickSeconds := int64(r.Tick / time.Second)

	for {
		now := r.Clock()
		nextRound := now.Unix()/tickSeconds + 1
		next := time.Unix(nextRound*tickSeconds, 0).Add(100 * time.Millisecond)
		delay := next.Sub(now)
		if delay < 0 {
			delay = 0
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return
		case <-timer.C:
		}
		r.runRound(ctx, uint64(nextRound), logf)
		if ctx.Err() != nil {
			return
		}
	}
}

func (r *Runtime) runRound(ctx context.Context, round uint64, logf func(string, error)) {
	tickSeconds := int64(r.Tick / time.Second)
	feeds := r.SchedulerFeeds()
	var wg sync.WaitGroup
	for _, feed := range feeds {
		if r.Leader(feed, round) != r.OperatorID {
			continue
		}
		wg.Add(1)
		go func(feed string) {
			defer wg.Done()
			// Never let a slow upstream carry this attempt into the next slot.
			remaining := time.Unix(int64(round+1)*tickSeconds, 0).Sub(r.Clock())
			feedCtx, cancel := context.WithTimeout(ctx, min(remaining, 2*time.Minute))
			defer cancel()
			var err error
			var header []byte
			var h attestv2.Header
			var v V2Value
			for attempt := 0; attempt < 3; attempt++ {
				if attempt > 0 {
					select {
					case <-feedCtx.Done():
						return
					case <-time.After(time.Duration(attempt) * 4 * time.Second):
					}
				}
				// Once signing begins, retry only the identical proposal.
				if header == nil {
					v, h, header, err = r.headerFor(feedCtx, feed)
					if err != nil {
						header = nil
						continue
					}
					if h.RoundID != round {
						err = errors.New("observation crossed slot boundary")
						break
					}
				}
				if _, err = r.collectCertificate(feedCtx, feed, v, h, header); err == nil {
					slog.Info("V2 certificate stored", "feed", feed, "round", round, "attempt", attempt+1)
					return
				}
			}
			if err != nil && logf != nil {
				logf("typed V2 feed "+feed, err)
			}
		}(feed)
	}
	wg.Wait()
}
