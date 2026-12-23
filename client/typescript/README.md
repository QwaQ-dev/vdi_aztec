# @vdi_aztec/sdk

[![npm version](https://img.shields.io/npm/v/%40vdi_aztec%2Fsdk?label=npm)](https://www.npmjs.com/package/%40vdi_aztec/sdk)

TypeScript SDK for integrating VDI 3-of-5 quorum attestations with Aztec private contracts.

> **Status:** experimental and unaudited. Do not use for production-critical applications without an independent security review.

The SDK retrieves quorum certificates from a VDI operator API, checks their structure and freshness before proving, and builds the 132-Field PXE Capsule consumed by `vdi_consumer_quorum`. The SDK is not a trust boundary: the Noir verifier and consumer contract verify the certificate on-chain.

## Install from npm

The repository package is `0.2.1` for the quorum API. The public npm registry currently lists `0.1.0` as latest (legacy single-signer); the `0.2.1` source release is not yet published there. Do not use registry latest for quorum integration. After publishing and verifying `0.2.1`, install it with:

```bash
npm install @vdi_aztec/sdk@^0.2.1
```

For the Aztec Capsule and generated reference-consumer bindings, install the matching Aztec 6 client package as well:

```bash
npm install @aztec-labs/aztec.js@^6.0.0
```

Requirements: Node.js `>=24.15.0` and Aztec `v6`. The core API (`VDIClient`, `checkAttestation`, `decodePayload`) does not require an Aztec wallet. The `/capsule` and `/contract` entry points require `@aztec-labs/aztec.js`.

> Version compatibility matters. The repository currently targets the `0.2.x` 3-of-5 release. The npm `0.1.0` release is legacy single-signer (111-Field capsule) and is not compatible with `vdi_consumer_quorum`. Do not use an unqualified `npm install @vdi_aztec/sdk` until the quorum release is published and becomes the `latest` dist-tag.

## Quick start: read and validate an attestation

```ts
import { VDIClient, checkAttestation } from "@vdi_aztec/sdk";

const client = new VDIClient({
  endpoint: "https://vdi-aztec.go.altare.global",
  timeoutMs: 10_000,
});

const attestation = await client.getLatest("BTC/USD");
const decoded = checkAttestation(attestation, {
  maxAgeSeconds: 900,
  expect: { operatorSetId: 100 },
});

// `value` is a bigint fixed-point integer. Do not convert it to Number.
console.log({
  feed: attestation.feed,
  value: decoded.value.toString(),
  decimals: decoded.decimals,
  roundId: decoded.roundId.toString(),
  validUntil: decoded.validUntil.toString(),
});
```

`checkAttestation` is a **non-cryptographic attestation preflight**: it decodes the canonical 107-byte payload, checks API fields against payload fields, validates expected metadata and checks expiry / optional maximum age. It does **not** recompute the Poseidon2 digest, validate the operator set, or verify Schnorr signatures. Use it to reject malformed/stale input early, not as proof of authenticity. Cryptographic verification happens inside Noir (or in a separate Go verifier).

## Aztec integration: 3-of-5 Capsule

The reference contract is `VdiQuorumConsumer` from `vdi_consumer_quorum`. The SDK builds a 132-Field Capsule in slot `2` and scopes it to the consumer contract and calling account.

Your application needs:

- an initialized Aztec 6 `wallet` and `account`;
- a fee payment method supported by your environment;
- the trusted operator-set JSON, obtained out-of-band and pinned with your application;
- the operator-set commitment used when deploying the consumer;
- a deployed `VdiQuorumConsumer` instance.

Never fetch the trusted operator set from the same API that supplies the attestation. Do not use a sample/test operator set as a production trust anchor.

```ts
import {
  VDIClient,
  checkAttestation,
  createQuorumCapsuleConsumeInteraction,
} from "@vdi_aztec/sdk";
import type { QuorumOperatorSet } from "@vdi_aztec/sdk";
import { buildQuorumAttestationCapsule } from "@vdi_aztec/sdk/capsule";
import { VdiQuorumConsumerContract } from "@vdi_aztec/sdk/contract";
import operatorSetJson from "./operator_set.json" with { type: "json" };

const operatorSet = operatorSetJson as QuorumOperatorSet; // pin this configuration in your app
const client = new VDIClient({ endpoint: process.env.VDI_API_URL! });

// `consumer` is a VdiQuorumConsumerContract instance, already deployed.
// `wallet`, `account`, and `fee` are initialized by your Aztec application.
const attestation = await client.getLatest("BTC/USD");
const decoded = checkAttestation(attestation, {
  maxAgeSeconds: 900,
  expect: { operatorSetId: operatorSet.id },
});

const capsule = buildQuorumAttestationCapsule(
  consumer.address,
  account.address,
  attestation,
  operatorSet,
);
const interaction = createQuorumCapsuleConsumeInteraction(consumer, capsule);

// Simulation returns the value after contract-side verification.
const { result: verifiedValue } = await interaction.simulate({
  from: account.address,
  fee,
});
await interaction.send({ from: account.address, fee });

console.log("Verified private value:", String(verifiedValue));
```

The deployment constructor for the reference consumer expects the operator-set commitment, BTC and ETH feed IDs, decimals, operator-set ID, and maximum age. The commitment must be computed from the exact operator set pinned by the application; see [`QUORUM.md`](../../QUORUM.md) and the `vdi-commitment` Go command.

A fresh round can be consumed more than once. The reference contract rejects a round older than the last accepted round; it does not implement one-time consumption. Applications requiring one-time use must add their own policy.

## Package entry points

| Import | Main exports | Aztec dependency |
|---|---|---|
| `@vdi_aztec/sdk` | `VDIClient`, `checkAttestation`, `decodePayload`, `validateOperatorSet`, `quorumCapsuleFields`, `createQuorumCapsuleConsumeInteraction`, `VDIError` | No wallet required for API / validation functions; Aztec types are peer types |
| `@vdi_aztec/sdk/capsule` | `buildQuorumAttestationCapsule` | Yes |
| `@vdi_aztec/sdk/contract` | `VdiQuorumConsumerContract` generated reference binding | Yes |

## API reference

### `VDIClient`

```ts
new VDIClient({ endpoint, timeoutMs?, fetch? })
```

| Method | Description |
|---|---|
| `getFeeds(signal?)` | Lists feeds served by the API |
| `getFeed(feed, signal?)` | Reads a feed snapshot from an operator node |
| `getLatest(feed, signal?)` | Gets the latest 3-of-5 quorum certificate |
| `getAttestation(feed, roundId, signal?)` | Gets a specific historical certificate |

Feed identifiers accept `BTC/USD` and `BTC-USD`. `roundId` accepts an unsigned 64-bit integer as `bigint`, `number` (safe integers only), or decimal string.

### Validation and Capsule helpers

| Function | Description |
|---|---|
| `decodePayload(payloadHex)` | Decodes the canonical 107-byte Attestation v1 payload |
| `checkAttestation(attestation, options?)` | Checks payload/API consistency, expected fields, expiry and optional max age |
| `validateOperatorSet(set)` | Validates a distinct-key 3-of-5 operator set and sorts operators by ID |
| `quorumCapsuleFields(attestation, set)` | Returns the exact 132 Fields expected by Noir |
| `buildQuorumAttestationCapsule(contract, scope, attestation, set)` | Creates the scoped Aztec Capsule in slot 2 |
| `createQuorumCapsuleConsumeInteraction(consumer, capsule)` | Attaches the Capsule to `verify_and_consume_from_capsule` |

`checkAttestation` does not cryptographically verify signatures. The consumer contract must verify the operator-set commitment and three distinct signatures in Noir.

### Errors

Errors are instances of `VDIError` and expose a stable `code`, including `INVALID_ARGUMENT`, `BAD_RESPONSE`, `INVALID_PAYLOAD`, `INVALID_ATTESTATION`, `INVALID_SIGNATURE`, `MISMATCH`, `EXPIRED`, `TOO_OLD`, `NOT_FOUND`, `HTTP`, `NETWORK`, `TIMEOUT`, and `ABORTED`.

## Run the end-to-end test

The repository E2E test uses the public VDI API, Aztec testnet, sponsored fees, and the configured operator set. It deploys a quorum consumer, consumes BTC twice using the same fresh round, then consumes ETH.

```bash
git clone https://github.com/QwaQ-dev/vdi_aztec.git
cd vdi_aztec/client/typescript
npm install
npm run codegen     # requires the pinned Aztec 6.0.0 CLI
npm run test:e2e
```

Defaults and overrides are documented in [`tests/e2e/README.md`](tests/e2e/README.md). The repository pins Aztec 6.0.0, while the current Aztec Testnet documentation lists 6.1.0. This version mismatch has not been validated in this environment. Do not treat the testnet E2E as verified until the contract toolchain, JS lockfile and target network version are aligned and the test passes. If upgrading, change the Noir pin, JS lockfile and generated artifact together. This is an integration test, not a production deployment guide.

## Develop the SDK from source

```bash
cd client/typescript
npm install
npm run codegen     # required: tests and contract entry point use generated bindings
npm run typecheck
npm test
npm run build
```

Install the pinned Aztec CLI if it is not already available:

```bash
VERSION=6.0.0 bash -i <(curl -sL https://install.aztec.network/6.0.0)
```

After changing the Noir consumer, regenerate its TypeScript binding and artifact with the Aztec 6.0.0 CLI before building / publishing:

```bash
npm run codegen
npm run typecheck
npm test
npm run build
```

The `prepublishOnly` lifecycle runs code generation, type checking, unit tests, and the package build. Publish only after confirming the generated contract artifact matches the exact contract release being documented.

## Publish the quorum release

The repository manifest is `@vdi_aztec/sdk@0.2.1`. The npm registry currently exposes `0.1.0` as latest (legacy single-signer); publish `0.2.1` before telling application developers to install the quorum SDK:

```bash
npm login
npm publish --access public
npm view @vdi_aztec/sdk version
```

`npm publish` runs `prepublishOnly`, including `codegen`, type checking, unit tests and the package build. It requires the Aztec 6 CLI and valid npm publisher credentials. Do not change the version to an already-published version; increment `package.json` and `package-lock.json` together for subsequent releases. After publication, update the README and website status to indicate that `0.2.1` is available, and verify `npm view @vdi_aztec/sdk version` returns the intended release.

## Security notes

- The API response, SDK, Capsule and operator-set JSON delivered by an API are untrusted inputs.
- Pin the operator set and its commitment from a source you independently trust.
- The Noir contract is the cryptographic security boundary.
- A 3-of-5 quorum tolerates two unavailable operators, but it does not provide Byzantine safety against equivocation by the overlapping signer; see [`QUORUM.md`](../../QUORUM.md).
- Operator signatures do not prove that upstream providers are truthful or independent.
- VDI is experimental and unaudited.

MIT. See [`LICENSE`](LICENSE).


## Use cases for the SDK and verifier

- **App-side preflight without a proof:** inspect a returned attestation, decode its value/metadata, detect malformed or inconsistent payload fields, and reject expired/too-old data before asking PXE to prove a contract call. This is a convenience/risk-reduction step, not cryptographic verification.
- **Custom private DeFi consumer:** use SDK transport and Capsule helpers while importing `vdi_verifier` directly into a custom Noir contract for collateral checks, private lending limits, liquidation triggers, vault rules or private limit orders.
- **Independent verifier integration:** consume API certificates in a Go service or Explorer and verify signatures against a pinned operator set before storing or displaying verified status.
- **Custom data-driven Aztec app:** extend feed adapters and policy in the Oracle, then keep application-specific acceptance conditions in the Consumer contract.

For the reusable Noir package's Git dependency and exported functions, see [`../../contracts/vdi_verifier/README.md`](../../contracts/vdi_verifier/README.md).
