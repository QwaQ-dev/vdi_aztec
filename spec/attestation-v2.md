# VDI Attestation V2

Version 2.0.0. The wire format is frozen for SDK and Noir implementations.

V2 defines the attestation envelope, value commitment, signing input,
quorum certificate and consumer checks. Signatures authenticate the operators
and bind them to the header. They do not establish whether a source reported
accurate data. Source proofs such as zkTLS are outside this specification.

The key words **MUST**, **MUST NOT**, **REQUIRED**, **SHOULD**, **SHOULD NOT**, and **MAY** are to be interpreted as normative requirements.

## 1. Design goals and non-goals

### 1.1 Goals

- Bind a typed off-chain value to its feed, schema, network, validity interval, round, operator set, and source-evidence commitment.
- Make the signed representation deterministic across Go, TypeScript, and Noir.
- Preserve inexpensive verification in Aztec for the initial classical suite.
- Support threshold/quorum certificates without trusting the coordinator or leader.
- Permit additional signature suites without changing the semantic data model.
- Keep source-authenticity proofs (including zkTLS) modular and independently verifiable.

### 1.2 Non-goals

- Encrypting attestation values. Confidentiality is provided by the consuming application's private execution and data-handling model, not by mandatory VDI payload encryption.
- Proving that an external statement is objectively true. A signature proves that operators attested to a value; it does not prove the source was honest or correct.
- Requiring zkTLS, TLS, or any particular source-proof system in the V2 core.
- Defining feed-specific business policy, price bounds, acceptable spread, or source allowlists.

## 2. Protocol model

A V2 attestation consists of:

1. **Canonical value bytes**: the typed value encoded according to a registered schema.
2. **V2 header**: fixed-width metadata and a commitment to the canonical value bytes.
3. **Quorum certificate**: signatures from the configured threshold of distinct operators over the same header digest.
4. **Evidence bundle (optional)**: source reports, signed API responses, zkTLS proofs, or other artifacts whose manifest is committed by `source_commitment`.

The signed object is the V2 header. The canonical value bytes are authenticated because the header contains `value_hash`, which MUST be recomputed by the consumer or an application-specific verifier before the value is used.

The certificate MUST contain signatures over one identical header digest. A coordinator MUST NOT be trusted to choose or substitute the value, header fields, or signer identities.

## 3. V2 header encoding

### 3.1 Fixed layout

The V2 header is exactly **217 bytes**. All integers are unsigned, fixed-width, and big-endian. There is no padding, no implicit alignment, and no optional field omission. A verifier MUST reject any header whose length is not exactly 217 bytes or whose domain/version is not recognized.

| Offset | Field | Type | Bytes | Requirement |
|---:|---|---|---:|---|
| 0 | `domain` | bytes | 16 | ASCII `VDI-ATTEST-V2` followed by 3 zero bytes |
| 16 | `version` | u8 | 1 | MUST equal `2` |
| 17 | `suite_id` | u8 | 1 | Signature/hash profile identifier; see section 7 |
| 18 | `network_id` | bytes32 | 32 | Canonical network identifier; see section 3.2 |
| 50 | `feed_id` | bytes32 | 32 | Stable feed identifier; see section 3.3 |
| 82 | `schema_hash` | bytes32 | 32 | SHA-256 of canonical schema document bytes |
| 114 | `value_hash` | bytes32 | 32 | Commitment to canonical value bytes; see section 4 |
| 146 | `observed_at` | u64 | 8 | Unix seconds for the observation represented by the value |
| 154 | `issued_at` | u64 | 8 | Unix seconds when the VDI quorum finalized the attestation |
| 162 | `valid_until` | u64 | 8 | Exclusive expiry timestamp |
| 170 | `round_id` | u64 | 8 | Strictly increasing per `(network_id, operator_set_id, feed_id)` |
| 178 | `operator_set_id` | u32 | 4 | Selects the trusted operator set in consumer configuration |
| 182 | `source_count` | u16 | 2 | Number of source observations included in aggregation; zero only when schema policy explicitly permits it |
| 184 | `aggregation_id` | u8 | 1 | Registered aggregation method identifier |
| 185 | `source_commitment` | bytes32 | 32 | Commitment to a canonical evidence manifest; zero means no evidence manifest supplied |

Total: **217 bytes**.

### 3.2 Network identifier

`network_id` is a 32-byte protocol-level identifier, not an unqualified integer chain ID. It MUST be derived from a canonical network descriptor and MUST distinguish deployments that must not share attestations. The exact descriptor-to-ID function is fixed as:

`network_id = SHA-256(UTF8("VDI-NETWORK-V1") || 0x00 || canonical_network_descriptor)`

The descriptor MUST include at least the ecosystem, chain/network identifier, and deployment environment. For Aztec it MUST distinguish mainnet, testnet, and devnet deployments. A consumer MUST compare the header value with a locally configured expected `network_id`; it MUST NOT accept a network identifier supplied only by the capsule.

### 3.3 Feed identifier

Derive the feed identifier as follows:

`feed_id = 0x00 || SHA-256(UTF8(feed_name))[0:31]`

The feed name is exact, case-sensitive UTF-8. The leading zero byte ensures the value is below 2^248 when interpreted as a big-endian integer. A registry MUST prevent two active feed definitions from intentionally sharing a feed ID.

### 3.4 Schema hash

`schema_hash` identifies the type and interpretation of the value. It is SHA-256 over the canonical schema document bytes. The initial schema serialization MUST use deterministic CBOR (RFC 8949 deterministic encoding). Schema documents MUST define field names, types, units, scale/precision, nullability, and semantic constraints. A schema change that alters interpretation MUST produce a new `schema_hash`.

A consumer MUST pin or explicitly allowlist the expected schema hash. It MUST NOT infer units or type semantics from the feed name alone.

### 3.5 Time and round invariants

A valid header MUST satisfy:

- `observed_at <= issued_at`;
- `issued_at < valid_until`;
- `valid_until - issued_at` MUST NOT exceed the consumer's configured maximum TTL;
- `now >= issued_at` and `now < valid_until` at acceptance;
- `now - observed_at <= max_age`, with underflow prevented by first checking `now >= observed_at`;
- a new update MUST have a `round_id` greater than the last accepted round for `(network_id, operator_set_id, feed_id)`.

An update and a read are separate operations. The shared oracle permits any
caller to read the current round repeatedly. Each read MUST verify the same
signed header digest and satisfy all time and certificate checks. Reading
does not advance the round. Older rounds and conflicting headers for the
current round MUST be rejected. This does not change the operator voting
rules or the wire format.

The consumer MAY apply stricter feed-specific freshness and value policies.

## 4. Canonical value encoding and commitment

### 4.1 Value bytes

The value is encoded using deterministic CBOR according to the schema identified by `schema_hash`. The encoded value MUST be a single CBOR data item. Indefinite-length items, duplicate map keys, non-canonical integer encodings, floating-point values, and undefined/simple values not explicitly allowed by the schema MUST be rejected.

For numeric feeds, the schema SHOULD use integer fixed-point values rather than binary floating-point. For example, a price schema can define an integer mantissa and a fixed decimal scale. Negative values are permitted only when the schema explicitly declares a signed numeric type. The initial Go and TypeScript reference encoders support null, booleans, signed/unsigned integers, UTF-8 strings, byte strings, arrays, and string-keyed maps; floats, tags, indefinite-length items, and unsupported host-language values MUST be rejected. The first Aztec Noir verifier profile accepts canonical value and manifest byte strings up to 256 bytes each.

### 4.2 Value hash

The value commitment is:

`value_hash = SHA-256(UTF8("VDI-VALUE-V2") || 0x00 || schema_hash || u32be(len(value_bytes)) || value_bytes)`

The length is the exact byte length and MUST fit in u32. Implementations MUST hash the exact canonical bytes; they MUST NOT decode and re-encode using implementation-dependent rules before checking the commitment.

SHA-256 is selected here for a simple, portable commitment to canonical CBOR. The protocol-level length field is u32. The original Noir profile allows 256 value bytes; the typed Aztec consumer allows 384 to accommodate chained drand beacons. Both allow 256 manifest bytes and recompute SHA-256 in-circuit using noir-lang/sha256 v0.3.0. These are compile-time witness bounds, not changes to the header or commitment preimages. The V2 header signature profile is independent of this value-commitment hash. A future hash-suite migration requires a new protocol version or an explicitly specified new header profile; implementations MUST NOT silently substitute another hash.

### 4.3 Privacy

V2 does not encrypt `value_bytes`. An application MAY keep the bytes inside an Aztec private execution context or reveal only derived outputs. The VDI protocol MUST NOT claim confidentiality merely because the header contains a hash. A hash can leak low-entropy values through guessing.

## 5. Source evidence commitment

`source_commitment` binds an attestation to a canonical evidence manifest. The manifest MUST use deterministic CBOR and MUST identify, for each observation where available:

- source identifier and endpoint/resource identity;
- observation timestamp;
- hash of the exact response bytes or source-provided signed message;
- extraction/normalization rule identifier and version;
- optional proof artifact digest and proof-system identifier.

The commitment is:

`source_commitment = SHA-256(UTF8("VDI-SOURCES-V2") || 0x00 || u32be(len(manifest_bytes)) || manifest_bytes)`

If no manifest is supplied, the field MUST be 32 zero bytes. `source_count` MUST still accurately describe the observations used by the aggregation policy. The reference and typed Aztec Noir profiles cap manifest bytes at 256 and recomputes the commitment in-circuit; a zero commitment requires an empty manifest. A non-zero source commitment proves only that the signed header is bound to a particular manifest; it does **not** prove that the source endpoint was authentic or that the source's statement was true.

The future zkTLS integration MUST verify the proof against the committed source response and extraction rule. It MUST NOT treat `source_commitment` alone as a zkTLS proof. The evidence bundle may be stored off-chain; the commitment makes substitution detectable.

## 6. Attestation digest

The initial V2 classical suite uses Poseidon2 over the fixed header bytes, packed injectively into BN254 field elements.

1. Split the 217-byte header into 31-byte chunks, most-significant byte first.
2. There are exactly 7 full chunks and no partial chunk. Each chunk is interpreted as an unsigned big-endian integer; each is strictly below 2^248 and therefore fits in the BN254 field without reduction.
3. The result is 7 field elements (`7 × 31 = 217`).
4. Compute `header_digest = Poseidon2::hash(fields, 7)` using the pinned Aztec/Barretenberg Poseidon2 implementation and its documented length/capacity behavior.

The [shared vectors](./v2-vectors.json) are normative interoperability fixtures. Implementations MUST reproduce the digest exactly, independent of library or toolchain.

The signature MUST cover the digest of all 217 bytes. No field may be excluded from the signed representation.

## 7. Cryptographic suites

`suite_id` is part of the signed header and selects the signature profile. A quorum certificate MUST use one suite ID consistently; mixed-suite certificates MUST be rejected.

| `suite_id` | Name | Status | Definition |
|---:|---|---|---|
| `0x01` | `POSEIDON2_GRUMPKIN_SCHNORR_V2` | Frozen | Poseidon2 header digest and Schnorr over Grumpkin, with a V2-specific signature domain separator |
| `0x02` | `ML_DSA_65_SHAKE256` | Reserved / research | ML-DSA-65 per FIPS 204; off-circuit verification only until a feasible, reviewed Aztec/Noir verification strategy is demonstrated |

Unknown suite IDs MUST be rejected. Implementations MUST NOT downgrade to another suite when verification fails. The operator set configuration MUST explicitly allowlist suite IDs.

### 7.1 Classical signature profile

The initial profile uses Grumpkin Schnorr with a V2-specific challenge domain separator. The reference profile fixes the following values for cross-language implementation:

- Challenge DST text: UTF-8 `vdi_attest_v2_schnorr` (21 bytes), packed little-endian into one BN254 field element, then hashed as `Poseidon2::hash([packed], 1)`. The resulting field element is `0x0278e203ce618f82aa5b9060531809282eff547e0ff7c45d6cd8725a452a2c40`.
- Challenge: `e = Poseidon2([DST, R.x, P.x, P.y, header_digest], 5)`.
- Deterministic reference nonce: `k = SHA-256(ASCII("VDI-SCHNORR-NONCE-V2") || 0x00 || sk32 || header_digest32 || ctr) mod n`, trying `ctr = 0..254` until `k != 0` and `s != 0`. This is for reproducible test vectors only; production MUST use a reviewed secure nonce source.
- Signature equation: `s = k - e*sk mod n`; verification reconstructs `R = s*G + e*P`, rejects infinity, and checks the challenge equality.
- Wire signature: `s` (32-byte big-endian) followed by `e` (32-byte big-endian). `s` MUST be in `[1,n)`, and `e` MUST be in `[1, Fr)`.
- Public key wire encoding: affine `x` (32-byte big-endian) followed by affine `y` (32-byte big-endian). The public key is trusted configuration, not certificate data.
- Noir scalar inputs use low/high 128-bit limbs, least-significant limb first.

The Go implementation is a non-constant-time reference signer and MUST NOT be used with production keys. The DST and signature encoding are frozen. Independent verifier conformance and production signer review are separate release gates.

Each operator signs the same `header_digest` using its own registered key. The public key MUST come from the consumer's trusted operator-set configuration, never from an untrusted capsule.

The Go reference signer is explicitly documented as non-constant-time and PoC-only. It MUST NOT be promoted to production V2 signing. Production signing requires a reviewed constant-time implementation or an HSM-backed signing path, secure nonce generation, key rotation procedures, and secret-key isolation.

### 7.2 Post-quantum profile

ML-DSA-65 is reserved as a future profile. Its inclusion in the suite registry does not imply that Aztec circuits can efficiently verify it. The first V2 implementation MUST NOT claim post-quantum security unless the full certificate verification path actually verifies ML-DSA-65 under the specified trust model. Hybrid signatures MAY be considered in a later profile, but must define whether both signatures are mandatory and how quorum is counted.

## 8. Quorum certificate

The certificate contains:

- `header`: exactly 217 bytes;
- `signer_bitmap`: exactly ceil(n/8) bytes for the n configured keys; index i is bit (i mod 8), least-significant bit first, in byte floor(i/8); unused high bits MUST be zero;
- `signatures`: one signature per set bit, ordered by ascending operator index;

These fields are concatenated without length prefixes. For suite 0x01 the exact size is 217 + ceil(n/8) + 64 × popcount(bitmap) bytes. Trailing bytes MUST be rejected. Evidence locators, if supplied, are outside the certificate.

The operator set configuration defines `operator_set_id`, network scope, suite allowlist, ordered public keys, threshold `t`, maximum operator count `n`, and configuration/version commitment. A valid certificate MUST satisfy `1 <= t <= n`, contain at least `t` distinct signers, and contain no signer index outside the configured set. Duplicate signatures or duplicate signer indices MUST be rejected.

For the current VDI deployment, the intended configuration is **3-of-5**. This is configuration, not a universal protocol constant. The consumer MUST load the threshold and keys from trusted state/configuration. It MUST NOT trust a threshold, key list, or signer count supplied by the certificate itself.

All signatures MUST verify against the same `header_digest`. The leader/coordinator is transport infrastructure only and has no authority to alter the signed header or manufacture quorum membership.

## 9. Operator aggregation requirements

The attestation format does not mandate one aggregation algorithm for all feeds. `aggregation_id` identifies a registered method whose exact behavior is defined by the feed schema/policy. Unknown aggregation IDs MUST be rejected unless the consumer explicitly allows an opaque commitment-only use case.

For price feeds, the existing VDI median/outlier-filtering policy may be retained as a feed policy. The proposal and each signer MUST be able to independently reproduce the resulting canonical value and relevant evidence manifest from the included reports. A leader MUST NOT be able to choose an arbitrary subset without detection. Each operator MUST enforce its persistent one-vote-per `(network_id, operator_set_id, feed_id, round_id)` guard before releasing a signature.

A signature attests that an operator approved the complete V2 header under its configured policy. It does not, by itself, prove that the operator independently fetched every source; that assurance comes from the operator protocol and, later, verifiable source evidence.

## 10. Consumer verification

A consumer MUST perform all of the following before accepting a V2 attestation:

1. Check exact header length, domain, version, and supported `suite_id`.
2. Check `network_id` against locally configured expected network.
3. Check `feed_id`, `schema_hash`, and `operator_set_id` against locally configured expectations.
4. Check all structural timestamp and round invariants in section 3.5.
5. Recompute `value_hash` from the exact canonical value bytes and pinned schema; reject mismatch. Enforce the selected circuit profile's value bound (see section 4).
6. Recompute `source_commitment` from the exact deterministic-CBOR evidence manifest bytes; reject mismatch. The Aztec Noir profile currently bounds manifest bytes to 256 bytes. A zero commitment requires an empty manifest. A matching commitment proves only that the manifest bytes were not changed; it does not prove source authenticity or truth.
7. Verify at least the configured threshold of distinct signatures against the trusted operator-set keys and the same header digest.
8. Apply feed/application-specific value constraints.
9. For a new update, persist the accepted round and header digest atomically with consumption. A repeated read of the current header does not change them.

A consumer MUST reject an attestation if any required check fails. It MUST NOT update the last accepted round before all checks and the consuming action succeed atomically.

### 10.1 Aztec private consumption

The intended Aztec flow is private verification and private consumption. The raw value and application state SHOULD remain private unless the application explicitly chooses to reveal them. The V2 Noir verifier accepts the canonical value bytes and evidence-manifest bytes as private witnesses and recomputes their SHA-256 commitments in-circuit. The consuming application MUST derive the value it uses from those exact committed bytes (or prove an equivalent decoding relation); it MUST NOT verify one byte string and consume a separately supplied, unbound value. Capsule transport is not itself a trust boundary: all cryptographic and policy checks MUST be performed by the consuming contract or a circuit whose result is cryptographically bound to the consumed value.

The V2 implementation MUST account for Aztec's capsule lifecycle and current APIs; it MUST NOT depend on deprecated capsule operations. Exact capsule field layout is an SDK/contract transport concern and MUST preserve the canonical 217-byte header, value bytes, and quorum certificate without lossy conversion.

## 12. Required test vectors and conformance

Before an implementation claims full conformance, its test suite MUST cover at least:

- one numeric fixed-point value;
- one negative signed numeric value where schema permits it;
- one boolean value;
- one UTF-8 string value;
- one structured/map value with deterministic key ordering;
- one value at the maximum supported CBOR length;
- one non-empty source manifest and one zero source commitment;
- one valid single signature and one valid 3-of-5 certificate (both are now represented in `spec/v2-vectors.json`);
- wrong network, feed, schema, operator set, suite, domain, version, and malformed-length cases;
- modified value bytes, modified header field, modified signature, duplicate signer, insufficient quorum, expired attestation, stale observation, older rounds and conflicting same-round headers;
- successful repeated reads of the same fresh header by the same and different callers.

Go, TypeScript, and Noir MUST agree byte-for-byte on the header, value bytes, value hash, header digest, signature encoding, signer bitmap, and certificate verification outcome. The [frozen fixtures](./v2-vectors.json) include six value examples and a complete 3-of-5 certificate using the first example's header. The remaining boundary and rejection cases above are conformance requirements, not additional wire encodings.

## 13. Compatibility and release policy

2.0.0 freezes the bytes and their interpretation for suite 0x01. SDK and Noir implementations MUST target these bytes; a mismatch is a conformance failure, not permission to regenerate expected bytes. An incompatible header, commitment, signature or certificate change requires a separately identified protocol version or suite. Documentation clarifications and additional test vectors may not alter existing examples.

The freeze does not certify the Go deployment, a production signer or a compiled Noir verifier. SDK transport, capsule layout, feed registries, deployment policy and evidence retrieval can evolve separately without reinterpreting signed bytes. Cross-language verification remains a release gate for each consumer.
