// Package attestv2 implements the VDI Attestation V2 wire header and commitments.
//
// The package provides the deterministic-CBOR subset, V2 commitments,
// provisional Grumpkin Schnorr signing, and quorum certificate primitives.
// The signature profile remains provisional until independently cross-checked in Noir.
package attestv2

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"

	"github.com/QwaQ-dev/vdi_aztec/internal/attest"
)

const (
	Version       = uint8(2)
	HeaderLen     = 217
	SuiteGrumpkin = uint8(0x01)
	SuiteMLDSA65  = uint8(0x02) // Reserved; not implemented by this package.
)

var domain = [16]byte{'V', 'D', 'I', '-', 'A', 'T', 'T', 'E', 'S', 'T', '-', 'V', '2'}
var zero32 [32]byte

// Header is the fixed-width, signed V2 envelope. All byte arrays are in wire order.
type Header struct {
	SuiteID          uint8
	NetworkID        [32]byte
	FeedID           [32]byte
	SchemaHash       [32]byte
	ValueHash        [32]byte
	ObservedAt       uint64
	IssuedAt         uint64
	ValidUntil       uint64
	RoundID          uint64
	OperatorSetID    uint32
	SourceCount      uint16
	AggregationID    uint8
	SourceCommitment [32]byte
}

// ValidationPolicy contains consumer-trusted expectations. Zero values mean
// "not configured" only for optional checks; callers should set all security
// relevant expectations in production.
type ValidationPolicy struct {
	ExpectedNetworkID     *[32]byte
	ExpectedFeedID        *[32]byte
	ExpectedSchemaHash    *[32]byte
	ExpectedOperatorSetID *uint32
	AllowedSuites         []uint8
	Now                   uint64
	MaxTTL                uint64
	MaxAge                uint64
	LastAcceptedRound     uint64
	AllowZeroSources      bool
}

func (h Header) Validate(p ValidationPolicy) error {
	if p.ExpectedNetworkID == nil || p.ExpectedFeedID == nil || p.ExpectedSchemaHash == nil || p.ExpectedOperatorSetID == nil {
		return errors.New("attestv2: consumer policy must pin network, feed, schema, and operator set")
	}
	if len(p.AllowedSuites) == 0 || p.MaxTTL == 0 || p.MaxAge == 0 {
		return errors.New("attestv2: consumer policy must configure allowed suites, max TTL, and max age")
	}
	if err := h.validateStructure(); err != nil {
		return err
	}
	if h.SuiteID != SuiteGrumpkin && h.SuiteID != SuiteMLDSA65 {
		return fmt.Errorf("attestv2: unsupported suite id 0x%02x", h.SuiteID)
	}
	if len(p.AllowedSuites) > 0 && !contains(p.AllowedSuites, h.SuiteID) {
		return errors.New("attestv2: suite is not allowed by consumer policy")
	}
	if p.MaxTTL > 0 && h.ValidUntil-h.IssuedAt > p.MaxTTL {
		return errors.New("attestv2: validity interval exceeds max TTL")
	}
	if p.Now < h.IssuedAt || p.Now >= h.ValidUntil {
		return errors.New("attestv2: attestation is not currently valid")
	}
	if p.Now < h.ObservedAt || p.Now-h.ObservedAt > p.MaxAge {
		return errors.New("attestv2: observation is stale or in the future")
	}
	if h.SourceCount == 0 && !p.AllowZeroSources {
		return errors.New("attestv2: source_count is zero")
	}
	if p.ExpectedNetworkID != nil && h.NetworkID != *p.ExpectedNetworkID {
		return errors.New("attestv2: wrong network id")
	}
	if p.ExpectedFeedID != nil && h.FeedID != *p.ExpectedFeedID {
		return errors.New("attestv2: wrong feed id")
	}
	if p.ExpectedSchemaHash != nil && h.SchemaHash != *p.ExpectedSchemaHash {
		return errors.New("attestv2: wrong schema hash")
	}
	if p.ExpectedOperatorSetID != nil && h.OperatorSetID != *p.ExpectedOperatorSetID {
		return errors.New("attestv2: wrong operator set id")
	}
	if h.RoundID <= p.LastAcceptedRound {
		return errors.New("attestv2: replayed or non-monotonic round id")
	}
	return nil
}

func (h Header) validateStructure() error {
	if h.ObservedAt > h.IssuedAt {
		return errors.New("attestv2: observed_at > issued_at")
	}
	if h.IssuedAt >= h.ValidUntil {
		return errors.New("attestv2: issued_at >= valid_until")
	}
	return nil
}

func contains(xs []uint8, v uint8) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// Encode returns the canonical 217-byte V2 header.
func (h Header) Encode() ([]byte, error) {
	if err := h.validateStructure(); err != nil {
		return nil, err
	}
	if h.SuiteID != SuiteGrumpkin && h.SuiteID != SuiteMLDSA65 {
		return nil, fmt.Errorf("attestv2: unsupported suite id 0x%02x", h.SuiteID)
	}
	b := make([]byte, HeaderLen)
	copy(b[0:16], domain[:])
	b[16] = Version
	b[17] = h.SuiteID
	copy(b[18:50], h.NetworkID[:])
	copy(b[50:82], h.FeedID[:])
	copy(b[82:114], h.SchemaHash[:])
	copy(b[114:146], h.ValueHash[:])
	binary.BigEndian.PutUint64(b[146:154], h.ObservedAt)
	binary.BigEndian.PutUint64(b[154:162], h.IssuedAt)
	binary.BigEndian.PutUint64(b[162:170], h.ValidUntil)
	binary.BigEndian.PutUint64(b[170:178], h.RoundID)
	binary.BigEndian.PutUint32(b[178:182], h.OperatorSetID)
	binary.BigEndian.PutUint16(b[182:184], h.SourceCount)
	b[184] = h.AggregationID
	copy(b[185:217], h.SourceCommitment[:])
	return b, nil
}

// Decode rejects non-V2 domains, versions, and malformed lengths.
func Decode(b []byte) (Header, error) {
	var h Header
	if len(b) != HeaderLen {
		return h, fmt.Errorf("attestv2: header length %d, want %d", len(b), HeaderLen)
	}
	if string(b[:16]) != string(domain[:]) {
		return h, errors.New("attestv2: invalid domain")
	}
	if b[16] != Version {
		return h, fmt.Errorf("attestv2: version %d, want %d", b[16], Version)
	}
	if b[17] != SuiteGrumpkin && b[17] != SuiteMLDSA65 {
		return h, fmt.Errorf("attestv2: unsupported suite id 0x%02x", b[17])
	}
	h.SuiteID = b[17]
	copy(h.NetworkID[:], b[18:50])
	copy(h.FeedID[:], b[50:82])
	copy(h.SchemaHash[:], b[82:114])
	copy(h.ValueHash[:], b[114:146])
	h.ObservedAt = binary.BigEndian.Uint64(b[146:154])
	h.IssuedAt = binary.BigEndian.Uint64(b[154:162])
	h.ValidUntil = binary.BigEndian.Uint64(b[162:170])
	h.RoundID = binary.BigEndian.Uint64(b[170:178])
	h.OperatorSetID = binary.BigEndian.Uint32(b[178:182])
	h.SourceCount = binary.BigEndian.Uint16(b[182:184])
	h.AggregationID = b[184]
	copy(h.SourceCommitment[:], b[185:217])
	if err := h.validateStructure(); err != nil {
		return Header{}, err
	}
	return h, nil
}

// NetworkID hashes a canonical network descriptor. Canonicalization of the
// descriptor (including ecosystem, network ID and deployment environment) is
// the caller's responsibility.
func NetworkID(canonicalDescriptor string) ([32]byte, error) {
	if canonicalDescriptor == "" {
		return [32]byte{}, errors.New("attestv2: empty network descriptor")
	}
	h := sha256.New()
	h.Write([]byte("VDI-NETWORK-V1\x00"))
	h.Write([]byte(canonicalDescriptor))
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}

// FeedID derives the canonical feed identifier.
func FeedID(feedName string) ([32]byte, error) {
	if feedName == "" {
		return [32]byte{}, errors.New("attestv2: empty feed name")
	}
	sum := sha256.Sum256([]byte(feedName))
	var id [32]byte
	copy(id[1:], sum[:31])
	return id, nil
}

// SchemaHash identifies exact deterministic-CBOR schema document bytes.
func SchemaHash(canonicalSchema []byte) ([32]byte, error) {
	if len(canonicalSchema) == 0 {
		return [32]byte{}, errors.New("attestv2: empty schema document")
	}
	return sha256.Sum256(canonicalSchema), nil
}

// ValueHash commits to exact canonical value bytes and the schema identity.
func ValueHash(schemaHash [32]byte, canonicalValue []byte) ([32]byte, error) {
	if len(canonicalValue) > int(^uint32(0)) {
		return [32]byte{}, errors.New("attestv2: value exceeds u32 length")
	}
	h := sha256.New()
	h.Write([]byte("VDI-VALUE-V2\x00"))
	h.Write(schemaHash[:])
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(canonicalValue)))
	h.Write(n[:])
	h.Write(canonicalValue)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}

// SourceCommitment commits to exact deterministic-CBOR evidence manifest bytes.
// A nil/empty manifest is represented by 32 zero bytes, per the wire spec.
func SourceCommitment(canonicalManifest []byte) ([32]byte, error) {
	if len(canonicalManifest) == 0 {
		return zero32, nil
	}
	if len(canonicalManifest) > int(^uint32(0)) {
		return [32]byte{}, errors.New("attestv2: manifest exceeds u32 length")
	}
	h := sha256.New()
	h.Write([]byte("VDI-SOURCES-V2\x00"))
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(canonicalManifest)))
	h.Write(n[:])
	h.Write(canonicalManifest)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}

// HeaderDigest hashes all 217 header bytes using the existing, pinned VDI
// Poseidon2 BN254 implementation. Seven 31-byte big-endian chunks are injective.
func HeaderDigest(h Header) (*big.Int, error) {
	b, err := h.Encode()
	if err != nil {
		return nil, err
	}
	if len(b) != 7*31 {
		return nil, errors.New("attestv2: internal header packing error")
	}
	return attest.Poseidon2Hash(attest.Pack31(b)), nil
}

// IsZeroSourceCommitment reports whether no evidence manifest was committed.
func (h Header) IsZeroSourceCommitment() bool { return h.SourceCommitment == zero32 }
