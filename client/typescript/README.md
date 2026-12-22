# @vdi_aztec/sdk

TypeScript SDK for integrating VDI (Verifiable Data Infrastructure) attestations with Aztec applications.

The SDK retrieves signed attestations from a VDI HTTP API, validates their wire representation and freshness on the client, and prepares the reference single-signer capsule interaction for an Aztec contract.

> **Status:** early development, experimental, and unaudited. The SDK currently supports the single-signer attestation and 111-Field capsule flow. The 3-of-5 operator quorum is working off-chain (nodes, certificates, API, Explorer, Go client), but this SDK does not yet verify quorum certificates or build a quorum capsule.

## What the SDK does

```text
VDI HTTP API
    |
    v
VDIClient.getLatest()
    |
    v
checkAttestation() / decodePayload()
    |
    v
buildAttestationCapsule()
    |
    v
Aztec interaction.with({ capsules: [capsule] })
    |
    v
Noir verifier in the consumer contract
```

The SDK is not a security boundary. Its checks are intended to catch malformed responses and stale data before the application spends time proving a transaction. The contract must still verify the signature and the payload in Noir.

## Package information

The repository's `client/typescript/package.json` currently declares:

| Property | Value |
|---|---|
| Package name | `@vdi_aztec/sdk` |
| Version | `0.1.0` |
| Module format | ESM |
| Node.js engine | `>=24.15` |
| Aztec peer dependency | `@aztec-labs/aztec.js` `^6.0.0` (optional) |
| License | MIT |

The package metadata and repository source are authoritative. Check the package registry before relying on publication state or installing a particular version.

## Requirements

- Node.js `24.15.0` or a compatible version satisfying the package engine.
- npm.
- For capsule and contract entry points: a compatible `@aztec-labs/aztec.js` v6 installation and Aztec wallet/address objects.
- A reachable VDI API endpoint.
- A deployed consumer contract compiled from a compatible version of the VDI contract source.

## Installation

From the VDI repository:

```bash
cd client/typescript
npm install
npm run build
```

For an application consuming the published package, use the package name/version that is actually published and compatible with the target contract:

```bash
npm install @vdi_aztec/sdk
```

The Aztec integration entry points use the optional Aztec peer dependency. Install the matching Aztec package when using those entry points:

```bash
npm install @aztec-labs/aztec.js
```

Do not assume an arbitrary SDK artifact is compatible with a deployed contract. The SDK's generated contract bindings and capsule layout must match the contract build.

## Entry points

| Import | Aztec dependency | Exports |
|---|---|---|
| `@vdi_aztec/sdk` | No runtime Aztec dependency for core API | `VDIClient`, `checkAttestation`, `decodePayload`, `toBigInt`, types, errors, and interaction helpers |
| `@vdi_aztec/sdk/capsule` | Yes | `buildAttestationCapsule` |
| `@vdi_aztec/sdk/contract` | Yes | Generated reference consumer contract bindings |

Use the root entry point for API access and payload preflight checks. Import `/capsule` only when constructing an Aztec capsule.

## Quick start

```ts
import {
  VDIClient,
  checkAttestation,
  createCapsuleConsumeInteraction,
} from "@vdi_aztec/sdk";

import { buildAttestationCapsule } from "@vdi_aztec/sdk/capsule";
import { VDIConsumerContract } from "@vdi_aztec/sdk/contract";

// Connect to your VDI API.
const client = new VDIClient({
  endpoint: "http://localhost:1234",
});

// Retrieve a signed attestation.
const attestation = await client.getLatest("BTC/USD");

// Optional client-side preflight checks.
// This does not replace the Noir signature verification.
checkAttestation(attestation, {
  maxAgeSeconds: 600,
});

// Attach the attestation to the contract interaction.
// `consumer` and `account` are application-provided Aztec objects.
const consumer = VDIConsumerContract.at(consumerAddress, wallet);
const sender = account.address;

const capsule = buildAttestationCapsule(
  consumer.address,
  sender,
  attestation,
);

const interaction = createCapsuleConsumeInteraction(consumer, capsule);

const { result: price } = await interaction.simulate({ from: sender });
await interaction.send({ from: sender });
```

Fetch a fresh attestation before each transaction. The consumer contract independently enforces expiry and maximum age.

## `VDIClient`

### Constructor

```ts
new VDIClient(config: VDIClientConfig)
```

```ts
interface VDIClientConfig {
  endpoint: string;
  timeoutMs?: number;       // default: 10_000
  fetch?: typeof fetch;     // default: global fetch
}
```

The endpoint must be an absolute `http:` or `https:` URL. `timeoutMs` must be a positive safe integer. A custom `fetch` implementation can be supplied for tests, proxies, or runtimes with a non-standard fetch implementation.

### Methods

| Method | Return type | Description |
|---|---|---|
| `getFeeds(signal?)` | `Promise<FeedInfo[]>` | List feeds served by the API |
| `getFeed(feedId, signal?)` | `Promise<FeedSnapshot>` | Retrieve the latest unsigned feed snapshot |
| `getLatest(feedId, signal?)` | `Promise<AttestationResponse>` | Retrieve the latest signed attestation |
| `getAttestation(feedId, roundId, signal?)` | `Promise<AttestationResponse>` | Retrieve a signed attestation for a specific round |

The optional `signal` is an `AbortSignal`. The client also applies its configured request timeout.

### Feed identifiers

The API path uses hyphens while responses may use slashes. The SDK normalizes the caller's feed identifier:

```ts
await client.getLatest("BTC/USD");
await client.getLatest("BTC-USD");
```

Both forms address the same API feed path.

## Attestation types

The main wire type is `AttestationResponse`:

```ts
interface AttestationResponse {
  feed: string;
  value: string;
  decimals: number;
  round_id: number | string;
  observed_at: number | string;
  issued_at: number | string;
  valid_until: number | string;
  operator_set_id: number | string;
  payload_hex: string;
  digest_hex: string;
  s: string;
  e: string;
}
```

The API uses decimal strings for values that may exceed JavaScript's safe integer range. Use `bigint`-aware helpers when doing exact integer arithmetic.

Related types include:

- `VDIClientConfig`
- `FeedInfo`
- `FeedSnapshot`
- `FeedGroup`
- `UintLike`
- `DecodedPayload`
- `CheckOptions`

## `decodePayload`

```ts
decodePayload(payloadHex: string): DecodedPayload
```

Decodes the canonical 107-byte payload and validates its structural protocol markers, including domain and version.

The returned `DecodedPayload` contains the decoded protocol fields, including `feedId`, `value`, `decimals`, `observedAt`, `issuedAt`, `validUntil`, `roundId`, `sourceCount`, `spreadBps`, and `operatorSetId`.

This is a structural decoder. It does not verify the cryptographic signature.

## `checkAttestation`

```ts
checkAttestation(
  attestation: AttestationResponse,
  options?: CheckOptions,
): DecodedPayload
```

Performs inexpensive client-side checks before the application builds a capsule or submits a transaction:

- decodes the canonical payload;
- checks that API JSON fields agree with the signed payload bytes;
- checks optional expected feed, decimals, and operator-set values;
- checks `valid_until`;
- optionally checks maximum observation age.

Options:

```ts
interface CheckOptions {
  now?: number | bigint; // Unix seconds; defaults to local clock
  maxAgeSeconds?: number | bigint;
  expect?: {
    feedId?: bigint;
    decimals?: number;
    operatorSetId?: number;
  };
}
```

Example:

```ts
const decoded = checkAttestation(attestation, {
  maxAgeSeconds: 600,
  expect: {
    decimals: 8,
    operatorSetId: 1,
  },
});

console.log(decoded.value.toString());
```

**Important:** `checkAttestation` does not recompute and verify the Poseidon2 digest or the Schnorr signature. Those security-critical checks must happen in the Noir contract.

## Capsule helpers

The current single-signer capsule format contains 111 Fields:

```text
107 payload bytes
+ s_lo
+ s_hi
+ e_lo
+ e_hi
= 111 Fields
```

The payload is encoded one byte per Field. Each 32-byte signature scalar is split into low and high 128-bit limbs.

### `attestationCapsuleFields`

```ts
attestationCapsuleFields(attestation: AttestationResponse): bigint[]
```

Returns the 111 Field values as `bigint[]`. This helper does not perform signature verification.

### `buildAttestationCapsule`

Import from `@vdi_aztec/sdk/capsule`:

```ts
buildAttestationCapsule(
  contractAddress: AztecAddress,
  scope: AztecAddress,
  attestation: AttestationResponse,
): Capsule
```

Arguments:

- `contractAddress`: address of the contract that will load the capsule;
- `scope`: account address used as the capsule scope (the reference consumer reads under `msg_sender`);
- `attestation`: API attestation to serialize.

The slot is `VDI_ATTESTATION_CAPSULE_SLOT`, currently `1`.

### `createCapsuleConsumeInteraction`

```ts
createCapsuleConsumeInteraction(
  consumer: VDICapsuleConsumerLike,
  capsule: Capsule,
): ContractFunctionInteraction
```

Creates the reference interaction that calls `verify_and_consume_from_capsule()` and attaches the capsule:

```ts
const interaction = createCapsuleConsumeInteraction(consumer, capsule);
const simulation = await interaction.simulate({ from: sender });
await interaction.send({ from: sender });
```

### Transitional argument-based helper

The root entry point also exports `createVerifyAndConsumeInteraction` and `toVerifyAndConsumeArgs` for the argument-based `verify_and_consume(...)` path. This is a transitional route; prefer the capsule-based flow for new integrations.

## Reference contract bindings

Import the generated binding:

```ts
import { VDIConsumerContract } from "@vdi_aztec/sdk/contract";
```

The generated artifact and binding are under `src/generated/` and are surfaced through the contract entry point. Regenerate them after recompiling the reference consumer:

```bash
npm run codegen
```

A generated artifact must correspond to the contract version deployed by the application.

## Errors

SDK failures are represented by `VDIError`, with a stable `code` property.

| Code | Meaning |
|---|---|
| `INVALID_ARGUMENT` | Invalid constructor or method argument |
| `NOT_FOUND` | API returned HTTP 404 |
| `HTTP` | API returned another non-success HTTP status |
| `NETWORK` | Network/transport failure |
| `TIMEOUT` | Request exceeded configured timeout |
| `ABORTED` | Request was aborted |
| `BAD_RESPONSE` | Response body does not match the expected wire format |
| `INVALID_PAYLOAD` | Payload encoding, size, domain, or version is invalid |
| `INVALID_ATTESTATION` | Attestation structure is invalid |
| `INVALID_SIGNATURE` | Signature scalar encoding is invalid |
| `MISMATCH` | API fields disagree with the payload or expected values |
| `EXPIRED` | Attestation has expired |
| `TOO_OLD` | Observation exceeds the configured maximum age |

Example:

```ts
import { VDIError } from "@vdi_aztec/sdk";

try {
  const attestation = await client.getLatest("BTC/USD");
  checkAttestation(attestation, { maxAgeSeconds: 600 });
} catch (error) {
  if (error instanceof VDIError) {
    console.error(error.code, error.message, error.status);
  } else {
    throw error;
  }
}
```

## API endpoints used by the client

The client calls the following read-only endpoints:

| SDK method | HTTP request |
|---|---|
| `getFeeds()` | `GET /v1/feeds` |
| `getFeed("BTC/USD")` | `GET /v1/attestations/BTC-USD` |
| `getLatest("BTC/USD")` | `GET /v1/attestations/BTC-USD/latest` |
| `getAttestation("BTC/USD", 42)` | `GET /v1/attestations/BTC-USD/42` |

The exact API response validators are implemented in `src/validation.ts`.

## Development

From the SDK directory:

```bash
npm install
npm run typecheck
npm test
npm run build
```

Available scripts:

| Script | Purpose |
|---|---|
| `npm run typecheck` | Type-check source, tests, and scripts |
| `npm test` | Run unit tests with Vitest |
| `npm run build` | Build ESM JavaScript and TypeScript declarations into `dist/` |
| `npm run codegen` | Regenerate Aztec contract bindings/artifact |
| `npm run test:e2e` | Run end-to-end tests against a local Aztec network and VDI API |
| `npm run demo` | Run the reference consumer demo |
| `npm run profile` | Run the gate-count profiling script |

The E2E tests and demo require a running local Aztec environment and a compatible VDI API. Unit tests do not require a live network.

### Source layout

```text
src/
  index.ts                 Root exports
  client.ts                HTTP API client
  validation.ts            API response validation
  types.ts                 Public TypeScript types
  payload.ts               Canonical payload decoding and preflight checks
  hex.ts                   Hex and byte/integer helpers
  errors.ts                VDIError and error codes
  aztec/
    capsule.ts             111-Field serializer and interaction helper
    capsule-builder.ts     Aztec Capsule construction
    consumer.ts            Reference consumer argument interaction
  generated/               Generated reference contract binding/artifact

tests/                     Unit tests
tests/e2e/                 Local Aztec/API integration tests
scripts/                   Demo and profiling scripts
```

## Quorum support: current limitation

The repository contains 3-of-5 quorum support in Go and a 3-of-5 verifier in the Noir library. The TypeScript SDK documented here is still single-signer:

- `AttestationResponse` represents one `s`/`e` signature pair;
- `attestationCapsuleFields` serializes the 111-Field single-signer capsule;
- `buildAttestationCapsule` builds that single-signer capsule;
- no completed quorum-aware consumer integration is exposed by this SDK.

A future quorum SDK needs explicit operator-set and certificate types, signer identity/index validation, quorum certificate validation, a versioned capsule layout, matching generated contract bindings, and Go/TypeScript/Noir golden tests. Do not manually adapt the 111-Field capsule into a quorum capsule.

## Security notes

- The SDK does not make an API response trustworthy.
- Client-side checks do not replace Noir signature verification.
- The contract must use a trusted public key and expected feed configuration.
- The capsule is a data-delivery mechanism, not encryption and not proof of authenticity.
- Fetch a fresh attestation before each transaction.
- The reference consumer permits same-round reuse; applications requiring one-time actions must implement their own state.
- The project is unaudited and should be treated as experimental.

## License

MIT. See [`LICENSE`](LICENSE).
