# @vdi-oracle/sdk

TypeScript SDK for **Verifiable Data Infrastructure (VDI)** on Aztec: fetch signed price attestations from the VDI API, sanity-check them client-side, and hand them to a Noir contract through a PXE capsule.

> **Early development. Not audited. Not for production.** 

## How it fits together

```text
VDI API ──▶ VDIClient.getLatest() ──▶ checkAttestation() ──▶ buildAttestationCapsule()
                                                                      │
                                   contract.methods.<fn>().with({ capsules }) ──▶ Noir verifies on-chain
```

The client and the capsule are untrusted. The contract verifies the signature, the feed, the decimals and the operator set in the circuit, and checks freshness and rollback in public. The SDK's checks only make failures cheaper: they run before proving.

## Install

```bash
npm install @vdi-oracle/sdk
npm install @aztec-labs/aztec.js   # only for the /capsule and /contract entry points
```

Node >= 24.15.0 The core entry point has no runtime dependencies. `@aztec-labs/aztec.js` (^6.0.0) is an optional peer dependency.

## Entry points

| Import | Needs `aztec.js` | What it gives you |
|---|---|---|
| `@vdi-oracle/sdk` | no | `VDIClient`, `checkAttestation`, `decodePayload`, `attestationCapsuleFields`, `createCapsuleConsumeInteraction`, `VDIError` |
| `@vdi-oracle/sdk/capsule` | yes | `buildAttestationCapsule`: builds the `Capsule` for a transaction |
| `@vdi-oracle/sdk/contract` | yes | `VDIConsumerContract`: bindings for the reference consumer contract |

## Quick start

```ts
import { VDIClient, checkAttestation, createCapsuleConsumeInteraction } from "@vdi-oracle/sdk";
import { buildAttestationCapsule } from "@vdi-oracle/sdk/capsule";
import { VDIConsumerContract } from "@vdi-oracle/sdk/contract";

const client = new VDIClient({ endpoint: "http://localhost:1234" });

// "BTC/USD" and "BTC-USD" are both accepted.
const attestation = await client.getLatest("BTC/USD");

// Fail fast, before proving: API JSON vs signed payload, expiry, max age.
checkAttestation(attestation, { maxAgeSeconds: 600 });

const consumer = VDIConsumerContract.at(consumerAddress, wallet);
const sender = account.address;

// The capsule travels with this transaction only; the contract reads it under the sender's scope.
const capsule = buildAttestationCapsule(consumer.address, sender, attestation);
const interaction = createCapsuleConsumeInteraction(consumer, capsule);

const { result: price } = await interaction.simulate({ from: sender }); // verified price, private
await interaction.send({ from: sender });
```

Fetch a fresh attestation before **every** transaction. The oracle publishes periodically and the contract rejects stale ones (`valid_until`, `max_age`).

`checkAttestation` does **not** verify the signature or the digest. The contract does that in Noir.

## Using it with your own contract

You do not need the reference consumer. Attach the capsule to any interaction of your own contract:

```ts
const capsule = buildAttestationCapsule(myContract.address, sender, attestation);

await myContract.methods
  .use_price()                     // your function
  .with({ capsules: [capsule] })
  .send({ from: sender });
```

Your contract has to read the capsule from slot `VDI_ATTESTATION_CAPSULE_SLOT` (`1`) under `msg_sender` scope, and the capsule must have the layout the SDK writes: 111 Fields, namely the 107 payload bytes (one byte per Field) followed by `s_lo`, `s_hi`, `e_lo`, `e_hi` (the 128-bit limbs of the two signature scalars). On the Noir side that is the `AttestationCapsule` struct in `contracts/vdi_consumer/vdi_consumer_contract/src/capsule.nr`, which you verify with the [`vdi_verifier`](../../contracts/vdi_verifier) library.

## API

### `VDIClient`

```ts
new VDIClient({ endpoint, timeoutMs?, fetch? })
```

| Method | Returns |
|---|---|
| `getFeeds(signal?)` | All feeds served by the API |
| `getFeed(feedId, signal?)` | Latest unsigned snapshot of a feed |
| `getLatest(feedId, signal?)` | Latest signed attestation |
| `getAttestation(feedId, roundId, signal?)` | Signed attestation of a specific round |

### `checkAttestation(attestation, options?)`

Returns the decoded payload or throws a `VDIError`. Options: `now` (unix seconds, defaults to the local clock), `maxAgeSeconds` (mirror of the contract's `max_age`), `expect: { feedId?, decimals?, operatorSetId? }`.

### Capsule helpers

| Function | Purpose |
|---|---|
| `attestationCapsuleFields(attestation)` | The 111 Field values of the capsule, as `bigint[]`. No Aztec dependency |
| `buildAttestationCapsule(contractAddress, scope, attestation)` | Builds the `Capsule` (`/capsule`) |
| `createCapsuleConsumeInteraction(consumer, capsule)` | `consumer.methods.verify_and_consume_from_capsule().with({ capsules: [capsule] })` |
| `createVerifyAndConsumeInteraction(consumer, attestation)` | Legacy path: the attestation passed as arguments |

## Errors

Every failure is a `VDIError` with a stable `code`:

| code | meaning |
| --- | --- |
| `INVALID_ARGUMENT` | bad argument passed to the SDK |
| `NOT_FOUND`, `HTTP` | non-2xx from the API (`status` is set) |
| `NETWORK`, `TIMEOUT`, `ABORTED` | transport problems |
| `BAD_RESPONSE` | body is not the JSON the SDK expects (including unsafe uint64 numbers) |
| `INVALID_PAYLOAD`, `INVALID_ATTESTATION`, `INVALID_SIGNATURE` | malformed payload, hex or signature scalars |
| `MISMATCH` | API JSON disagrees with the signed payload, or with the expected feed/decimals/operator set |
| `EXPIRED`, `TOO_OLD` | `valid_until` reached, or `observed_at` older than `maxAgeSeconds` |

## Local development from monorepo

```bash
npm install
npm run typecheck   # src + tests + scripts
npm test            # unit tests (no network)
npm run build
npm run codegen     # recompile the consumer contract and refresh src/generated (needs the aztec CLI)
npm run test:e2e    # full scenario against a local Aztec network + the oracle API (see tests/e2e)
npm run demo        # deploy the consumer and consume an attestation (needs a node and the API)
npm run profile     # gate counts: capsule path vs args path
```

`src/generated` holds the bindings and the compiled artifact of the reference consumer. After changing the contract, run `npm run codegen`: a unit test fails if the artifact is stale.

`tsconfig.json` (library build) uses `exactOptionalPropertyTypes`. `tsconfig.check.json` turns it off, because the Aztec wallet types do not satisfy it where the demo passes a wallet to the generated bindings.

## Known gaps

- The Poseidon2 digest is not recomputed client-side.
- The deployed contract and the SDK's bundled artifact must come from the same compile. Pin the SDK version that matches your deployment.
- Single operator key, no rotation.

## License

MIT