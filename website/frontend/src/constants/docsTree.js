// ---------------------------------------------------------------------------
// 8-Section (34-Page) Documentation Structure
// ---------------------------------------------------------------------------
import { AZTEC_VERSION, INSTALL_COMMAND, SDK_VERSION } from './sdk';
import integrationExample from '../examples/aztec-integration.mjs?raw';

export const DOCS_TREE = [
  {
    section: 'Introduction',
    pages: [
      {
        "slug": "introduction/overview",
        "title": "Overview",
        "status": "implemented",
        "content_markdown": "# VDI Overview\n\nVerifiable Data Infrastructure (VDI) is an oracle system designed to deliver externally sourced data to Aztec applications as canonical, signed attestations. Its central design goal is verifiability: an application should not need to trust an HTTP API, SDK, or transaction data container as the authority for an attested value. The consumer contract verifies the payload and signature inside Noir.\n\n## Components\n\n- **Oracle (Go):** obtains observations from configured providers, validates and aggregates them, creates protocol payloads, signs attestations, and serves an HTTP API.\n- **Attestation protocol:** defines the canonical binary representation and cryptographic digest/signature rules.\n- **Verifier (Noir):** decodes the payload and verifies the signature and configured feed constraints.\n- **Consumer (Aztec):** loads the attestation from a PXE Capsule and invokes the verifier in private execution.\n- **TypeScript SDK:** retrieves API responses, performs inexpensive preflight checks, and constructs the reference Capsule.\n\n## Trust boundary\n\nThe API and SDK are data-delivery components, not trust anchors. A valid signature establishes that the configured operator key signed a particular payload. It does not prove that an external provider reported a truthful value. Data-source quality, operator independence, freshness policy, and key governance remain important.\n\n## Project status\n\nThe repository is experimental and unaudited. The 3-of-5 quorum works end to end: operator nodes, API, Explorer, Go client, Noir verifier, the `vdi_consumer_quorum` contract and the TypeScript SDK."
      },
      {
        "slug": "introduction/why-vdi",
        "title": "Why VDI",
        "status": "implemented",
        "content_markdown": "# Why VDI\n\nConventional oracle integrations often require an application to trust an API operator to return correct data. VDI instead makes the data statement cryptographically verifiable by the consuming Aztec contract.\n\n## Design objectives\n\n1. **Verifiable statements:** the signed object has a deterministic binary encoding.\n2. **Private consumption:** an Aztec private function can consume the value after Noir verification.\n3. **Explicit trust configuration:** the consumer is configured with the expected feed, decimals, operator-set identifier, and trusted key material.\n4. **Freshness controls:** timestamps and maximum observation age constrain stale data.\n5. **Replay/rollback controls:** round progression prevents accepting older rounds.\n6. **Developer integration:** the SDK handles API retrieval and Capsule construction without replacing on-chain verification.\n\n## What VDI does not guarantee\n\nCryptography cannot make a faulty source truthful. Multiple operators can still agree on a wrong value if they share compromised providers or faulty aggregation policies. VDI is not automatically decentralized merely because several processes are running. Meaningful operator independence requires separate administration, keys, infrastructure, and data collection.\n\nVDI does not currently claim an audited production security level. Applications should apply their own risk limits and fail closed when verification or freshness checks fail."
      },
      {
        "slug": "introduction/core-concepts",
        "title": "Core Concepts",
        "status": "implemented",
        "content_markdown": "# Core Concepts\n\n- **Feed:** a named data stream such as `BTC/USD`.\n- **Observation:** a value returned by an upstream provider at a particular time.\n- **Aggregation:** the deterministic process that combines acceptable observations.\n- **Attestation:** a signed statement containing a feed value and metadata.\n- **Payload:** the canonical 107-byte Attestation v1 byte sequence.\n- **Digest:** the Poseidon2 hash of the packed payload.\n- **Operator:** an instance holding an operator identity and signing key.\n- **Operator set:** the configured set of trusted operator identities, identified by `operator_set_id`.\n- **Round:** a monotonically progressing attempt to publish an attestation for a feed.\n- **Capsule:** a PXE-delivered transaction input. It is transport, not authentication.\n- **Freshness:** the validity window and maximum age policy applied to observations.\n- **Quorum:** a threshold of distinct authorized operators signing the same payload.\n\n## Fixed-point values\n\nThe payload stores `value` as an unsigned 128-bit integer and `decimals` as an unsigned byte. Interpret the human value as:\n\n`human_value = value / 10^decimals`\n\nUse integer or bigint arithmetic for protocol values. Do not convert large raw values to JavaScript `number` where precision may be lost."
      },
      {
        "slug": "introduction/architecture",
        "title": "Architecture",
        "status": "implemented",
        "content_markdown": "# Architecture\n\n```text\nData providers\n  -> 5 operators observe and sign the same 107-byte payload\n  -> 3-of-5 certificate, served over HTTP\n  -> TypeScript SDK: preflight, build capsule (132 Fields, slot 2)\n  -> VdiQuorumConsumer: operator set, 3 signatures, freshness, round\n  -> price returned privately to the caller\n```\n\nThe API, SDK and capsule are untrusted. The contract performs the verification.\n\nThe 3-of-5 quorum works end to end: operator nodes, API, Explorer, Go client, Noir verifier, the `vdi_consumer_quorum` contract and the TypeScript SDK."
      },
    ],
  },
  {
    section: 'Protocol',
    pages: [
      {
        "slug": "protocol/attestation-v1",
        "title": "Attestation v1",
        "status": "implemented",
        "content_markdown": "# Attestation v1\n\nAttestation v1 defines a canonical 107-byte payload. The signed object is the byte sequence, not a JSON object or a JSON serialization.\n\n## Layout\n\n| Field | Encoding | Bytes | Offset |\n|---|---:|---:|---:|\n| Domain | bytes16 | 16 | 0–15 |\n| `version` | u8 | 1 | 16 |\n| `feed_id` | BN254 Field bytes | 32 | 17–48 |\n| `value` | u128 | 16 | 49–64 |\n| `decimals` | u8 | 1 | 65 |\n| `observed_at` | u64 | 8 | 66–73 |\n| `issued_at` | u64 | 8 | 74–81 |\n| `valid_until` | u64 | 8 | 82–89 |\n| `round_id` | u64 | 8 | 90–97 |\n| `source_count` | u8 | 1 | 98 |\n| `spread_bps` | u32 | 4 | 99–102 |\n| `operator_set_id` | u32 | 4 | 103–106 |\n\nThe domain is `VDI-ATTEST-V1` followed by three zero bytes. All multi-byte integers are fixed-width big-endian. Total length is exactly 107 bytes.\n\n## Field semantics\n\n- `feed_id`: 32-byte field identifier for the feed.\n- `value`: unsigned fixed-point integer.\n- `decimals`: number of decimal places.\n- `observed_at`: Unix timestamp of the underlying observation.\n- `issued_at`: Unix timestamp at which the attestation was issued/signed.\n- `valid_until`: expiration timestamp.\n- `round_id`: feed-specific round identifier.\n- `source_count`: number of accepted sources represented by the aggregate.\n- `spread_bps`: spread/dispersion metadata in basis points.\n- `operator_set_id`: identifier of the trusted operator set.\n\n## Validation\n\nImplementations must reject incorrect payload length, domain, or version and enforce field-specific constraints. The consumer additionally checks its configured feed, decimals, operator-set ID, expiration, maximum age, and round progression. See the protocol specification and shared vectors in `spec/` as the normative repository references."
      },
      {
        "slug": "protocol/payload-encoding",
        "title": "Payload Encoding",
        "status": "implemented",
        "content_markdown": "# Payload Encoding\n\nPayload encoding must be byte-for-byte identical across Go, TypeScript, and Noir.\n\n## Rules\n\n1. Encode fields in the exact order in the Attestation v1 table.\n2. Use fixed-width integer encodings.\n3. Encode every multi-byte integer in big-endian order.\n4. Encode `feed_id` as its 32-byte field representation.\n5. Prefix the payload with the 16-byte domain marker.\n6. Reject values that do not fit their declared unsigned widths.\n7. Require exactly 107 bytes when decoding.\n\n## Pack31\n\nThe 107-byte payload is divided into four chunks of 31, 31, 31, and 14 bytes. Each chunk is interpreted as a big-endian integer and packed into a BN254 field element. The resulting four field elements are passed to Poseidon2 according to the pinned protocol implementation.\n\nDo not hash a JSON string, UTF-8 hex text, or a differently padded byte sequence. Such encodings produce a different digest.\n\n## Cross-language compatibility\n\nThe Go encoder, TypeScript decoder, and Noir decoder must agree on offsets, endianness, domain bytes, and integer bounds. Use shared golden vectors and test both valid and malformed payloads whenever the encoding changes."
      },
      {
        "slug": "protocol/poseidon2",
        "title": "Poseidon2",
        "status": "implemented",
        "content_markdown": "# Poseidon2 Digest\n\nVDI computes a Poseidon2 digest from the canonical Attestation v1 payload.\n\n```text\n107-byte payload\n  -> split into 31 / 31 / 31 / 14 byte chunks\n  -> interpret chunks as big-endian field elements (Pack31)\n  -> Poseidon2\n  -> BN254 field digest\n```\n\nThe signature covers this digest. It does not cover a JSON representation.\n\n## Compatibility requirements\n\nUse the pinned Poseidon2 implementation and parameterization used by the repository's Go and Noir code. The exact library versions and domain/challenge construction are protocol compatibility requirements. Do not replace the hash implementation or change packing behavior without updating the protocol specification and regenerating cross-language vectors.\n\nA digest match proves that two implementations hashed the same packed representation. It does not establish that the underlying external data is correct."
      },
      {
        "slug": "protocol/schnorr-signature",
        "title": "Schnorr Signature",
        "status": "experimental",
        "content_markdown": "# Schnorr Signature over Grumpkin\n\nThe reference VDI signature scheme uses Schnorr signatures over Grumpkin with a Poseidon2-derived challenge. The Noir verifier reconstructs the signature scalars and verifies them against a trusted public key.\n\n## Scalar representation\n\nThe wire/API representation contains two 32-byte scalars, `s` and `e`. In the Noir Capsule layout, each scalar is represented by two 128-bit limbs:\n\n```text\ns = s_lo + (s_hi << 128)\ne = e_lo + (e_hi << 128)\n```\n\nThe signature challenge is derived using the protocol's Poseidon2 construction and domain separation. The exact equations, point conventions, and library pins must follow the repository's normative protocol spec and test vectors.\n\n## Verification boundary\n\nClient-side parsing and format checks do not verify the signature. The authoritative signature check occurs in Noir using the trusted public key configured by the consumer.\n\n## Security status\n\nThe project is experimental and unaudited. The reference Go signer is documented as not constant-time and not hardened for production. Do not use it to protect production value without a security review and replacement/hardening of cryptographic code."
      },
      {
        "slug": "protocol/test-vectors",
        "title": "Test Vectors",
        "status": "implemented",
        "content_markdown": "# Test Vectors\n\nShared vectors are used to ensure that independent implementations agree on payload bytes, digest, signature, and quorum behavior.\n\nRepository references:\n- `spec/vectors.json` -  single-signer attestation vectors.\n- `spec/quorum_vector.json` -  quorum test vector.\n\n## Required test coverage\n\n- Valid canonical payload decodes to the expected fields.\n- Invalid length, domain, and version are rejected.\n- Big-endian integer boundaries are handled correctly.\n- Pack31 output and Poseidon2 digest match the vector.\n- Valid signatures pass verification.\n- Modified payloads and invalid signatures fail.\n- Wrong feed, decimals, or operator-set ID fail configured checks.\n- Stale and expired attestations fail freshness rules.\n- Quorum verifier rejects duplicate signer indices and invalid signers.\n\nWhen changing encoding, cryptographic libraries, or signature conventions, regenerate vectors deliberately and review changes. Do not update expected outputs merely to make a failing test pass."
      },
    ],
  },
  {
    section: 'Oracle',
    pages: [
      {
        "slug": "oracle/architecture",
        "title": "Oracle Architecture",
        "status": "implemented",
        "content_markdown": "# Oracle Architecture\n\nThe Go Oracle is responsible for collecting external observations, applying source-quality and aggregation rules, creating Attestation v1 payloads, signing them, persisting round state, and exposing data through HTTP.\n\nLogical stages:\n\n1. Feed configuration selects providers and feed-specific policy.\n2. Provider clients fetch source observations.\n3. Validation rejects malformed, stale, or out-of-policy observations.\n4. Aggregation calculates a canonical value and quality metadata.\n5. The payload encoder produces the 107-byte canonical payload.\n6. The digest/signing layer creates the attestation signature.\n7. Persistence records round and signing state.\n8. The API serves feeds, attestations, operator-set metadata, and status.\n\nThe repository includes a single-node deployment and a local five-container quorum compose setup. Running five containers on one host is useful for development and integration tests, but does not provide independent infrastructure fault domains."
      },
      {
        "slug": "oracle/configuration",
        "title": "Oracle Configuration",
        "status": "implemented",
        "content_markdown": "# Oracle Configuration\n\nThe Go node is configured through command-line flags and deployment environment/configuration. The documented `vdi-node` flags include:\n\n| Flag | Purpose |\n|---|---|\n| `-id` | Operator identity |\n| `-set` | Operator-set identifier |\n| `-listen` | Internal listen address |\n| `-public` | Public/API address advertised by the node |\n| `-db` | Persistent database path |\n| `-tick` | Update/round interval |\n| `-ttl` | Attestation validity duration |\n\nExact defaults and accepted values should be checked against the current binary's `-help` output and source before deployment.\n\nEach operator must have a distinct identity, signing key, database, and configuration. Never share one private key across all five nodes. Keep provider credentials and signing keys outside source control and frontend bundles.\n\nThe local quorum Compose configuration maps node APIs to host ports 18081–18085 for development. In a private production deployment, remove public `ports` mappings and let the backend reach nodes over a private Docker or platform network."
      },
      {
        "slug": "oracle/data-providers",
        "title": "Data Providers",
        "status": "implemented",
        "content_markdown": "# Data Providers\n\nThe Oracle integrates external providers to obtain observations for configured feeds. Repository documentation and examples refer to CoinGecko, CoinMarketCap, and Bybit. Provider availability, API quotas, authentication requirements, symbols, and quote currencies may differ.\n\n## Provider handling\n\nA provider adapter should:\n- use explicit request timeouts;\n- validate HTTP status and response schema;\n- reject non-finite or invalid numeric values;\n- record observation time and provider identity;\n- distinguish provider failure from a valid zero value;\n- avoid logging credentials;\n- expose source-level errors to monitoring.\n\n## Data-source risk\n\nProvider diversity is not automatically guaranteed by the number of requests. Operators may query the same upstream provider and inherit the same manipulation or outage. Bybit quotes may be denominated in USDT, creating USDT/USD basis risk if the stablecoin deviates from USD. Document quote currency and conversion assumptions per feed."
      },
      {
        "slug": "oracle/aggregation",
        "title": "Aggregation",
        "status": "implemented",
        "content_markdown": "# Aggregation\n\nAggregation converts multiple source observations into a feed value plus quality metadata. The protocol payload records `source_count` and `spread_bps`.\n\nA robust pipeline should validate each source observation before aggregation, reject malformed or stale values, apply a deterministic aggregation rule, and enforce minimum source count and maximum spread/deviation policy.\n\nThe median is used in architecture descriptions as an aggregation example. The exact production policy must be confirmed against the feed configuration and implementation; do not assume all feeds use identical thresholds.\n\nThe final `value` is encoded as an unsigned fixed-point integer using the feed's configured `decimals`. All operators that validate a proposed value must use compatible feed configuration and deterministic rounding rules."
      },
      {
        "slug": "oracle/persistence",
        "title": "Persistence",
        "status": "implemented",
        "content_markdown": "# Persistence and Round Safety\n\nThe Oracle persists state in SQLite in the reference implementation. Persistence is important for round progression and anti-rollback/anti-equivocation behavior.\n\nA node should retain enough durable state to avoid silently reusing round identifiers or signing conflicting payloads after restart. In the distributed architecture draft, an operator must sign at most one canonical payload for a given feed and round; repeat requests for the identical payload may return the existing signature, while a different payload for the same round must be rejected.\n\nUse one database per operator. Back up and protect database files. Treat database corruption, rollback, or restoration from stale backups as a security-relevant event. The exact schema and transaction guarantees must be taken from the current Go implementation."
      },
      {
        "slug": "oracle/rest-api",
        "title": "REST API",
        "status": "implemented",
        "content_markdown": "# Oracle REST API\n\nThe Go API exposes read-oriented endpoints used by the TypeScript SDK and operator tooling. The repository documents these SDK-facing routes:\n\n| Method | Route | Purpose |\n|---|---|---|\n| GET | `/v1/feeds` | List available feeds |\n| GET | `/v1/feeds/{feed}` | Feed snapshot (operator nodes only) |\n| GET | `/v1/attestations/{feed}/latest` | Retrieve latest signed attestation |\n| GET | `/v1/attestations/{feed}/{round}` | Retrieve a signed attestation for a round |\n\nOperator nodes also serve `/v1/operator-set`, `/v1/status` and `/health`. Quorum attestations include `signatures` (`signer_id`, `s`, `e`) and `threshold`. Verify against your own operator set; the legacy top-level `s` and `e` prove nothing on their own. Exact response shapes and error codes are defined by the running API and SDK validators; consult the current Go handlers and `client/typescript/src/validation.ts` before publishing a formal OpenAPI schema.\n\n## Security\n\nDo not expose operator APIs publicly by default. Put them on a private network and let an authenticated backend act as the public-facing API gateway. Apply request limits and avoid returning secret key material."
      },
    ],
  },
  {
    section: 'SDK',
    pages: [
      {
        "slug": "sdk/installation",
        "title": "SDK Installation",
        "status": "experimental",
        "content_markdown": `# SDK Installation

Requires Node.js \`>=24.15.0\`.

\`\`\`bash
${INSTALL_COMMAND}
\`\`\`

**Compatibility:** SDK \`${SDK_VERSION}\` ships a contract artifact built with Aztec \`${AZTEC_VERSION}\`. Aztec Testnet documentation lists 6.1.0 (December 2026). This combination has not been verified by an end-to-end run. Pin the versions below: an unpinned install of \`aztec.js\` currently resolves to 6.2.0.

The \`0.1.0\` package is the legacy single-signer SDK and does not work with \`vdi_consumer_quorum\`.
`
      },
      {
        "slug": "sdk/vdi-client",
        "title": "VDIClient",
        "status": "implemented",
        "content_markdown": "# VDIClient\n\n## API\n\n| Call | Returns |\n|---|---|\n| `new VDIClient({ endpoint, timeoutMs?, fetch? })` | HTTP client (timeout 10 s by default) |\n| `getFeeds()` | available feeds |\n| `getFeed(feed)` | latest snapshot (operator nodes only, the public API has no such route) |\n| `getLatest(feed)` | latest quorum certificate |\n| `getAttestation(feed, roundId)` | certificate of one round |\n| `checkAttestation(att, { maxAgeSeconds?, now?, expect? })` | decoded payload; throws if fields disagree, expired or too old |\n| `validateOperatorSet(set)` | set sorted by operator id; requires 3-of-5 with distinct keys |\n| `quorumCapsuleFields(att, set)` | the 132 Fields of the capsule (slot 2) |\n| `buildQuorumAttestationCapsule(contractAddress, callerAddress, att, set)` | `Capsule` scoped to the caller |\n| `createQuorumCapsuleConsumeInteraction(consumer, capsule)` | unsent Aztec interaction |\n\nErrors are `VDIError` with a `code`: `INVALID_ARGUMENT`, `BAD_RESPONSE`, `INVALID_PAYLOAD`, `INVALID_ATTESTATION`, `INVALID_SIGNATURE`, `MISMATCH`, `EXPIRED`, `TOO_OLD`, `NOT_FOUND`, `HTTP`, `NETWORK`, `TIMEOUT`, `ABORTED`."
      },
      {
        "slug": "sdk/validation",
        "title": "Attestation Validation",
        "status": "implemented",
        "content_markdown": "# Attestation Validation\n\n`decodePayload(payloadHex)` structurally decodes the canonical 107-byte payload and checks protocol markers such as domain and version.\n\n`checkAttestation(attestation, options?)` performs inexpensive client-side preflight checks:\n- decodes the payload;\n- checks that API JSON fields agree with the signed payload bytes;\n- optionally checks expected feed ID, decimals, and operator-set ID;\n- checks expiration;\n- optionally checks maximum observation age.\n\nExample:\n\n```ts\ncheckAttestation(attestation, {\n  maxAgeSeconds: 600,\n  expect: { decimals: 8, operatorSetId: 100 },\n});\n```\n\nThese functions do **not** verify the Poseidon2 digest or Schnorr signature. They are input-quality checks, not a security boundary. Noir must perform cryptographic verification inside the consumer contract."
      },
      {
        "slug": "sdk/capsule-integration",
        "title": "Capsule Integration",
        "status": "implemented",
        "content_markdown": `# Capsule Integration

The quorum capsule has 132 Fields, slot \`2\`, scoped to the consumer contract and the caller.

| Indices | Content |
|---|---|
| 0-106 | payload bytes, one per Field |
| 107-111 | operator public key X, ordered by operator ID |
| 112-116 | operator public key Y, same order |
| 117-119 | three signer indices (0-based, ascending) |
| 120-122 | \`s\` low 128-bit limbs |
| 123-125 | \`s\` high limbs |
| 126-128 | \`e\` low limbs |
| 129-131 | \`e\` high limbs |

\`\`\`js
const capsule = buildQuorumAttestationCapsule(
  consumer.address, account.address, attestation, operatorSet,
);
const interaction = createQuorumCapsuleConsumeInteraction(consumer, capsule);
\`\`\`

The capsule is transport only: the contract verifies everything. See End-to-End Example for the full script.
`
      },
    ],
  },
  {
    section: 'Aztec Integration',
    pages: [
      {
        "slug": "aztec/noir-verifier",
        "title": "Noir Verifier",
        "status": "implemented",
        "content_markdown": "# Noir Verifier\n\nThe `vdi_verifier` Noir library decodes the 107-byte payload and verifies Grumpkin Schnorr signatures under configured expectations. The quorum consumer uses the 3-of-5 verifier.\n\nRelevant source files:\n- `src/verify.nr` -  single-signer attestation verification.\n- `src/encoding.nr` -  payload decoding and encoding helpers.\n- `src/quorum.nr` -  fixed-size 3-of-5 quorum verifier.\n- `src/lib.nr` -  exports.\n\nThe single-signer verifier receives the payload, trusted public key, signature limbs, expected feed ID, expected decimals, and expected operator-set ID. The exact function signature must be read from the pinned source.\n\nThe quorum module exposes `operator_set_commitment(...)` and `verify_quorum_attestation(...)`, validates signer indices and duplicates, verifies signatures against operator keys, and checks the operator-set commitment. It accepts 3-of-5 certificates. The `vdi_consumer_quorum` contract calls it."
      },
      {
        "slug": "aztec/consumer-contract",
        "title": "Consumer Contract",
        "status": "implemented",
        "content_markdown": `# Aztec Consumer Contract

\`vdi_consumer_quorum\` serves BTC/USD and ETH/USD.

## Constructor

Arguments in order:

| Argument | Meaning |
|---|---|
| \`operator_set_commitment\` | commitment to the trusted five operator keys |
| \`btc_feed_id\` | BTC/USD feed ID |
| \`eth_feed_id\` | ETH/USD feed ID |
| \`decimals\` | fixed-point precision of both feeds |
| \`operator_set_id\` | ID of the trusted operator set |
| \`max_age\` | maximum observation age, seconds |

The generated binding exposes \`VdiQuorumConsumerContract.deploy(wallet, ...)\` with these arguments. Compute the commitment from your pinned operator set with the repository's \`vdi-commitment\` Go command.

## Behaviour

\`verify_and_consume_from_capsule(feed_id)\` loads the slot 2 capsule of the caller, checks the operator set, verifies three distinct signatures, returns the price privately and records the round publicly. It rejects unknown feeds, expired or too old data and rounds older than the last one. A fresh round can be reused.

Public getters: \`get_last_round_id(feed_id)\`, \`get_operator_set_commitment()\`.
`
      },
      {
        "slug": "aztec/private-execution",
        "title": "Private Execution",
        "status": "implemented",
        "content_markdown": "# Private Execution and Capsules\n\nThe reference integration uses an Aztec PXE Capsule to deliver attestation data into a private contract call. The Capsule is scoped to the target consumer contract and the caller account.\n\nThe Capsule is not encrypted proof of authenticity and must be treated as untrusted input. The Noir verifier checks the payload and signature using trusted contract configuration before the private application uses the returned value.\n\nThe public round-update self-call records the round. A fresh round can be used any number of times, by any caller."
      },
      {
        "slug": "aztec/e2e-example",
        "title": "End-to-End Example",
        "status": "implemented",
        "content_markdown": `# End-to-End Example

Connects to an already deployed \`VdiQuorumConsumer\`, fetches a certificate, simulates and sends. It uses Aztec Testnet, a temporary \`EmbeddedWallet\` account and SponsoredFPC.

**Compatibility:** SDK \`${SDK_VERSION}\` ships a contract artifact built with Aztec \`${AZTEC_VERSION}\`. Aztec Testnet documentation lists 6.1.0 (December 2026). This combination has not been verified by an end-to-end run. Pin the versions below: an unpinned install of \`aztec.js\` currently resolves to 6.2.0.

## You need

- Node.js \`>=24.15.0\`
- the address of a deployed consumer (see Consumer Contract)
- \`operator_set.json\` matching the consumer's commitment, from a source you trust

## Setup

\`\`\`bash
mkdir vdi-integration && cd vdi-integration
npm init -y
${INSTALL_COMMAND}
\`\`\`

Put \`operator_set.json\` next to \`your_file.js\`.

## your_file.js

\`\`\`js
${integrationExample}\`\`\`

## Run

\`\`\`bash
VDI_CONSUMER_ADDRESS=0xYOUR_CONSUMER node your_file.js
\`\`\`

Optional variables: \`AZTEC_NODE_URL\`, \`VDI_API_URL\`, \`VDI_FEED\` (\`BTC/USD\` or \`ETH/USD\`), \`VDI_MAX_AGE_SECONDS\`.

## TypeScript

Type the operator set when you move this into an application:

\`\`\`ts
import type { QuorumOperatorSet } from "@vdi_aztec/sdk";

const operatorSet = JSON.parse(await readFile("./operator_set.json", "utf8")) as QuorumOperatorSet;
\`\`\`

\`checkAttestation()\` is a local preflight only. The Noir contract verifies the 3-of-5 signatures.
`
      },
    ],
  },
  {
    section: 'Security',
    pages: [
      {
        "slug": "security/threat-model",
        "title": "Threat Model",
        "status": "implemented",
        "content_markdown": "# Threat Model\n\nVDI should assume that API responses, Capsule contents, upstream providers, and individual operators may fail or be malicious.\n\n| Threat | Relevant control |\n|---|---|\n| Payload tampering | Canonical payload digest and Noir signature verification |\n| Malicious API or Capsule | Contract-side verification against trusted configuration |\n| Wrong feed or precision | Expected feed ID and decimals checked by consumer |\n| Expired/stale observation | `valid_until` and maximum-age checks |\n| Round rollback | Monotonic `last_round_ids` state |\n| Duplicate/conflicting operator vote | Durable anti-equivocation guard in quorum nodes |\n| Provider outage/manipulation | Multiple sources, validation, spread limits, operator diversity |\n\nControls reduce specific risks; they do not eliminate upstream data risk, key compromise, implementation bugs, or consensus failures. The project has not been independently audited."
      },
      {
        "slug": "security/trust-assumptions",
        "title": "Trust Assumptions",
        "status": "implemented",
        "content_markdown": "# Trust Assumptions\n\nThe quorum consumer trusts the operator set committed to in the contract. It also trusts the contract's configured feed ID, decimals, operator-set ID, and freshness policy.\n\nA valid certificate means three keys of the set signed the canonical payload. It does not prove that the data provider was honest, that the operator's machine was uncompromised, or that the reported value reflects objective truth.\n\nThe SDK and API are not trusted verification authorities. They may transport or pre-check data, but Noir must verify the cryptographic statement.\n\nWith the quorum, a verifier trusts that fewer than three operator keys are compromised, using an operator set it obtained itself. The quorum additionally depends on independent operator keys, correctly authorized operator sets, durable anti-equivocation behavior, and a precisely specified round/leader protocol."
      },
      {
        "slug": "security/freshness",
        "title": "Freshness",
        "status": "implemented",
        "content_markdown": "# Freshness\n\nAttestation v1 carries three timestamps:\n- `observed_at`: when the data was observed;\n- `issued_at`: when the attestation was issued;\n- `valid_until`: when the attestation expires.\n\nThe consumer contract requires the current block time to be before `valid_until` and the observation age to be within `max_age`. It deliberately does not compare `issued_at` or `observed_at` with the block time, because block time lags operator clocks.\n\nThe consumer stores `max_age` as configuration. The SDK can optionally pre-check a maximum age, but the contract is authoritative. Use Unix seconds consistently and account for the execution environment's block timestamp semantics. Avoid relying solely on an operator's wall clock."
      },
      {
        "slug": "security/replay-protection",
        "title": "Replay Protection",
        "status": "implemented",
        "content_markdown": "# Rollback Protection\n\nThe consumer stores the last accepted round per feed and requires `round_id >= last`. A fresh round can be reused by anyone; an older round is rejected. An application that needs one-time use (a payout, a liquidation) must track that itself.\n\nOperators never sign two different payloads for one feed and round."
      },
      {
        "slug": "security/key-management",
        "title": "Key Management",
        "status": "planned",
        "content_markdown": "# Key Management\n\nKey management is a critical operational and protocol responsibility. The reference consumer is configured with a commitment to the operator set; the operator private key must remain off-chain and private.\n\nMinimum operational requirements:\n- Generate a unique signing key for each operator.\n- Never copy one private key to all five nodes.\n- Store secrets outside source control and frontend bundles.\n- Restrict filesystem and process access to key material.\n- Back up keys only through a documented secure process.\n- Define rotation, revocation, and operator-set update procedures before production.\n- Treat key compromise as a trust failure requiring operator-set governance.\n\nThe repository lists key rotation and a formal operator-set registry as future work. Do not imply that a complete on-chain key-rotation mechanism already exists."
      },
    ],
  },
  {
    section: 'Network',
    pages: [
      {
        "slug": "network/operators",
        "title": "Operators",
        "status": "experimental",
        "content_markdown": "# Operators\n\nAn operator is an independently administered VDI node with its own identity, signing key, configuration, data-provider access, local state, and network endpoint.\n\nA five-container Compose deployment is useful for local testing but does not create five independent trust domains if all containers share one host, administrator, network, or secrets store.\n\nThe distributed architecture draft proposes a single Go binary with configurable leader/follower roles. Each node independently collects observations and validates a proposed payload before signing. The leader coordinates; it must not be treated as the source of truth.\n\nOperator health should distinguish connectivity, API health, data freshness, signing health, verification status, and quorum participation."
      },
      {
        "slug": "network/operator-sets",
        "title": "Operator Sets",
        "status": "experimental",
        "content_markdown": "# Operator Sets\n\nAn operator set identifies the public keys and membership rules applicable to an attestation. Attestation v1 carries `operator_set_id`, allowing a verifier to bind the statement to a configured set.\n\nThe Noir quorum library validates an operator-set commitment and signer membership for a fixed five-member, three-signature threshold. The quorum nodes and Explorer use the set from `operator_set.json`. The reference consumer stores the set commitment; a new set needs a new deployment.\n\nA production operator-set lifecycle must specify authorization of set updates, key rotation, revocation, historical verification, and how contracts obtain the correct set for a given identifier. Do not verify an old attestation against an unrelated current key set."
      },
      {
        "slug": "network/quorum-architecture",
        "title": "Quorum Architecture",
        "status": "implemented",
        "content_markdown": "# Quorum Architecture\n\n**Status: the 3-of-5 quorum is working.** Five operators observe prices independently and sign the same canonical 107-byte payload. At least three distinct signatures are required.\n\n## Round flow\n\n1. `round_id = issued_at / tick`. Every node computes the leader of the slot locally.\n2. The leader collects signed observation reports; each operator stores one report per feed and round.\n3. With at least three reports the payload is derived: median value, oldest `observed_at`, report count and spread.\n4. Each follower re-derives the payload, checks report signatures, compares the value with its own observation (default limit 0.5%), records a durable guard and signs.\n5. At three signatures the leader stores and broadcasts the certificate.\n\nA failed slot is skipped; the next slot has another leader. There is no view change.\n\n## Failure behaviour\n\n| Situation | Result |\n|---|---|\n| 1-2 operators down | Certification continues; slots with an offline leader are skipped |\n| 3 operators down | Nothing is certified |\n| Value far from a follower's observation | That operator refuses to sign |\n| Restart after signing | The on-disk guard prevents a conflicting signature |\n\n## Run it locally\n\n```bash\ncd oracle\ngo run ./cmd/vdi-devnet -tick 5s\ncurl localhost:18081/v1/attestations/BTC/USD/latest\n```\n\n## Where it is verified\n\nThe 3-of-5 quorum works end to end: operator nodes, API, Explorer, Go client, Noir verifier, the `vdi_consumer_quorum` contract and the TypeScript SDK.\n\n## Known limits\n\n3-of-5 tolerates crashed operators, not Byzantine ones: one dishonest operator in the overlap of two quorums can allow two conflicting certificates. Any three compromised keys can forge a value. A 4-of-5 set works off-chain but needs a new circuit on-chain. Key rotation is not automated."
      },
      {
        "slug": "network/monitoring",
        "title": "Monitoring",
        "status": "implemented",
        "content_markdown": "# Network Monitoring\n\n**Available now:** the VDI Explorer polls every operator and shows measured reachability, signing health and quorum certificates; unobserved values are Unknown. The alerting below is a recommendation and is not built in.\n\nA production dashboard should report each operator independently and distinguish:\n- network connectivity;\n- API health;\n- provider availability;\n- last observation and data freshness;\n- last completed round;\n- signing subsystem health;\n- verifier status;\n- quorum participation;\n- database/persistence health.\n\nMissing telemetry must be `Unknown` or `Unavailable`, not `Healthy`. A reachable HTTP endpoint does not prove that an operator signed a valid attestation or that quorum was achieved.\n\nRecommended operational signals include heartbeat age, round duration, failed-round count, provider error rate, source count, spread, signature verification failures, equivocation evidence, and database errors."
      },
    ],
  },
  {
    section: 'API Reference',
    pages: [
      {
        slug: 'api-reference/typescript-sdk',
        title: 'TypeScript SDK Reference',
        status: 'implemented',
        content_markdown: "# TypeScript SDK API Reference\n\nPackage: `@vdi_aztec/sdk` (quorum 3-of-5 API). See the package README for install and end-to-end setup.\n\n## `VDIClient`\n\n```ts\nnew VDIClient({ endpoint: string, timeoutMs?: number, fetch?: typeof fetch })\n```\n\n| Method | Returns | Purpose |\n|---|---|---|\n| `getFeeds(signal?)` | `FeedListResponse` | List configured feed identifiers and decimals |\n| `getFeed(feed, signal?)` | `FeedSnapshot` | Read feed snapshot |\n| `getLatest(feed, signal?)` | `QuorumAttestationResponse` | Fetch latest quorum certificate |\n| `getAttestation(feed, roundId, signal?)` | `QuorumAttestationResponse` | Fetch a specific round |\n\nFeed aliases accept `BTC/USD` or `BTC-USD`. Round IDs support bigint, decimal strings, or safe integers. Optional AbortSignal can cancel requests.\n\n## Non-cryptographic attestation preflight\n\n```ts\nconst decoded = checkAttestation(attestation, {\n  maxAgeSeconds: 900,\n  expect: { operatorSetId: 100, feedId: expectedFeedId, decimals: 8 },\n});\n```\n\n`checkAttestation` validates the 107-byte payload layout/domain/version, decodes fields, compares response metadata with the canonical payload, checks optional expected fields, expiration and maximum age. It does **not** recompute Poseidon2, validate Schnorr signatures, or prove the operator set is trusted. A successful result means “well-formed and policy-preflight passed,” not “cryptographically verified.”\n\n## Payload helpers\n\n| Export | Purpose |\n|---|---|\n| `decodePayload(payloadHex)` | Decode Attestation v1 fields from canonical hex |\n| `checkAttestation(attestation, options?)` | Non-crypto payload/API consistency and freshness preflight |\n| `toBigInt(value)` | Convert protocol integer values safely |\n| `validateOperatorSet(set)` | Validate fixed 3-of-5 set shape, distinct IDs/keys and field coordinates |\n| `quorumCapsuleFields(attestation, set)` | Encode attestation, keys and signatures into 132 Fields |\n| `createQuorumCapsuleConsumeInteraction(consumer, capsule)` | Attach Capsule to reference Consumer interaction |\n| `VDIError` | Typed SDK errors with stable code |\n\n## Entry points\n\n- `@vdi_aztec/sdk`: client, payload checks, operator-set validation and capsule field helper exports.\n- `@vdi_aztec/sdk/capsule`: `buildQuorumAttestationCapsule` for PXE scoped Capsule.\n- `@vdi_aztec/sdk/contract`: generated `VdiQuorumConsumerContract` reference binding.\n\n## Trust boundary\n\nSDK results and API responses are untrusted. Use the SDK preflight to fail fast, then rely on Noir verification in the consuming contract for cryptographic acceptance. See `client/typescript/README.md` for complete TypeScript examples and current version compatibility notes."
      },
      {
        slug: 'api-reference/noir-verifier',
        title: 'Noir Verifier API Reference',
        status: 'implemented',
        content_markdown: "# Noir Verifier API Reference\n\nPackage: `vdi_verifier`, Nargo package type `lib`, located at `contracts/vdi_verifier`. This library can be imported into a custom Aztec/Noir contract; `vdi_consumer_quorum` is a reference consumer, not a required wrapper.\n\n## Git dependency\n\n```toml\n[dependencies]\naztec = { git = \"https://github.com/aztec-labs-eng/aztec-nr\", tag = \"v6.0.0\", directory = \"aztec\" }\nvdi_verifier = { git = \"https://github.com/QwaQ-dev/vdi_aztec\", tag = \"v0.2.1\", directory = \"contracts/vdi_verifier\" }\n```\n\nPin a release tag. For internal monorepo development only, use `path = \"../../vdi_verifier\"`. The Git dependency compiles library source into the circuit; it is not a deployed service.\n\n## Exported symbols\n\n| Symbol | Purpose |\n|---|---|\n| `Attestation` | Decoded protocol struct |\n| `encode_attestation`, `decode_attestation` | Canonical 107-byte encode/decode |\n| `pack31`, `attestation_digest` | Pack payload and compute Poseidon2 digest |\n| `validate_domain`, `validate_fields`, `verify_domain` | Protocol checks |\n| `verify_signature_only` | Verify signature over digest with trusted key |\n| `verify_attestation`, `try_verify_attestation` | Single-signer verification APIs |\n| `N_OPERATORS`, `THRESHOLD` | Circuit constants: 5 and 3 |\n| `OperatorSignature` | Signer index and Schnorr scalar pair |\n| `operators_from_coordinates` | Build five Grumpkin points from x/y fields |\n| `signatures_from_limbs` | Build three signatures from scalar limbs |\n| `operator_set_commitment` | Poseidon2 commitment to set ID and five public keys |\n| `verify_quorum_attestation` | Verify a 3-of-5 certificate and return `Attestation` |\n\n## Quorum call contract\n\n`verify_quorum_attestation(payload, operators, signatures, expected_set_commitment, expected_feed_id, expected_decimals, expected_operator_set_id)` checks payload domain/fields, expected feed and metadata, exact committed operator set, unique operator keys, three in-range sorted unique signer indices and all three Schnorr signatures over one digest.\n\n## What the library does not do\n\nIt does not retrieve API data, validate upstream truth, build or load PXE Capsules, enforce application-specific max age, store consumed rounds, or implement business logic. The caller must enforce freshness, replay/rollback policy, feed allowlists, limits, and trusted-set governance.\n\n## Test\n\n```bash\ncd contracts/vdi_verifier\nnargo test\n```\n\nSee `contracts/vdi_verifier/README.md` and `contracts/vdi_consumer_quorum/README.md` for integration examples."
      }
    ],
  },
  {
    section: 'Operations',
    pages: [    
      {
        "slug": "ops/deployment",
        "title": "Deployment",
        "status": "experimental",
        "content_markdown": "# Deployment\n\nThe repository includes Docker Compose configurations for a single operator and a local five-container quorum setup. The quorum compose file maps node APIs to loopback ports 18081–18085 and runs the Explorer on 127.0.0.1:8080. `quorum-init.sh` is provided as a bootstrap helper.\n\nFor a backend and nodes deployed together, put the backend and all nodes on a private Docker network. Remove node `ports:` mappings in production; the backend can reach services by Compose service name and internal port. If nodes are separate platform applications, use the platform's private networking and internal DNS names. Expose only the frontend/backend endpoints that must receive public traffic.\n\nEach node requires its own operator ID, key, database volume, and configuration. Nodes still need outbound connectivity to configured upstream data providers. Do not isolate them on a network that blocks required egress.\n\nRunning five nodes on one server is a deployment convenience, not infrastructure decentralization. For independent fault domains, use separate hosts or providers."
      },
      {
        "slug": "ops/configuration",
        "title": "Configuration",
        "status": "implemented",
        "content_markdown": "# Configuration\n\nKeep protocol parameters, feed policy, operator identity, and deployment settings explicit and version-controlled where safe.\n\nPer-node settings include operator ID, operator-set ID, listen/public addresses, database path, tick/round interval, TTL, provider configuration, and signing-key reference. Each operator must have its own private key and persistent database.\n\nNever commit secrets. Use environment injection or a secret manager, restrict permissions, and redact secret values from logs. Verify actual flags and defaults with the deployed binary's help output; documentation examples may lag source changes.\n\nThe five-node development compose file's host port mappings are intended for local access. For private production topology, prefer internal DNS/service discovery and avoid public node ports."
      },
      {
        "slug": "ops/monitoring",
        "title": "Operational Monitoring",
        "status": "implemented",
        "content_markdown": "# Operational Monitoring\n\n**Available now:** the VDI Explorer polls every operator and shows measured reachability, signing health and quorum certificates; unobserved values are Unknown. The alerting below is a recommendation and is not built in.\n\nMonitor both service liveness and protocol correctness.\n\n## Suggested alerts\n\n- Node unreachable or heartbeat overdue.\n- API health check failing.\n- Provider error rate above threshold.\n- No successful round within the expected interval.\n- Attestation expired or stale.\n- Source count below policy minimum.\n- Spread exceeds feed policy.\n- Signature verification failure.\n- Quorum not reached before deadline.\n- Database write or integrity error.\n- Conflicting signed payload/equivocation evidence.\n\nExpose a last-updated timestamp with every dashboard metric. Preserve the distinction between a node being online and an attestation being valid. Avoid green status for absent or stale telemetry."
      },
      {
        "slug": "ops/troubleshooting",
        "title": "Troubleshooting",
        "status": "experimental",
        "content_markdown": "# Troubleshooting\n\n## API is unreachable\nCheck the process state, configured listen address, container health, internal network membership, and port. In a container, bind to `0.0.0.0` rather than only `127.0.0.1` when other containers must connect.\n\n## Feed has no latest attestation\nCheck provider credentials, upstream availability, symbol/quote currency, minimum source count, aggregation policy, and round logs.\n\n## Payload rejected\nCheck exact 107-byte length, domain marker, version, field offsets, big-endian encoding, and integer bounds. Compare bytes against `spec/vectors.json`.\n\n## Signature verification fails\nCheck that the payload digest, Grumpkin point/scalar conventions, trusted public key, signature limbs, and pinned cryptographic libraries match across Go and Noir.\n\n## Capsule is missing\nCheck slot `2`, consumer contract address, sender scope, PXE setup, and whether the Capsule is attached to the correct interaction.\n\n## Attestation is stale or rejected\n`stale round` means a newer round of this feed was already used: fetch the latest attestation. Check `observed_at`, `issued_at`, `valid_until`, block timestamp, configured `max_age`, and round progression.\n\n## Quorum is not reached\nCheck operator-set membership, unique signer indices, signature validity, node connectivity, and whether all signatures cover the same payload.\n\n## Contract not found or simulation fails on connect\nCheck the consumer address, that `AZTEC_NODE_URL` is the network it was deployed to, and that the SDK artifact matches the deployed contract and network version.\n\n## `AztecAddress.fromString` is not a function\nIn Aztec 6.0.0 use `AztecAddress.fromStringUnsafe(address)`."
      }
    ],
  },
];
