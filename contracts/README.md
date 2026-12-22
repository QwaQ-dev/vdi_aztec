# VDI Contracts — Noir Verifier and Aztec Consumer

This directory contains the Noir verification library and the reference Aztec consumer contract used by VDI (Verifiable Data Infrastructure).

> **Status:** experimental and unaudited. The reference consumer currently implements the single-signer flow. The 3-of-5 operator quorum is working off-chain (nodes, certificates, API, Explorer, Go client). The verifier library contains a 3-of-5 quorum verifier, but the repository does not yet contain a quorum consumer contract wired to that verifier.

## Packages

| Package | Path | Responsibility |
|---|---|---|
| `vdi_verifier` | `contracts/vdi_verifier/` | Decode/check the canonical attestation payload and verify Grumpkin Schnorr signatures; includes quorum verification |
| `vdi_consumer` | `contracts/vdi_consumer/` | Reference Aztec contract that receives a single-signer attestation through a PXE capsule and consumes it privately |

## 1. Attestation verification

The protocol is specified in [`../spec/attestation-v1.md`](../spec/attestation-v1.md). The signed object is a canonical 107-byte payload. It is not JSON.

### Payload fields

| Field | Encoding | Description |
|---|---|---|
| Domain | 16 bytes | `VDI-ATTEST-V1` followed by three zero bytes |
| `version` | `u8` | Must be `1` |
| `feed_id` | 32 bytes | BN254 field identifier |
| `value` | `u128` | Fixed-point value |
| `decimals` | `u8` | Fixed-point precision |
| `observed_at` | `u64` | Observation timestamp |
| `issued_at` | `u64` | Issuance/signing timestamp |
| `valid_until` | `u64` | Expiration timestamp |
| `round_id` | `u64` | Attestation round |
| `source_count` | `u8` | Accepted source count |
| `spread_bps` | `u32` | Spread in basis points |
| `operator_set_id` | `u32` | Trusted operator-set identifier |

All integer fields use fixed-width big-endian encoding. Total payload length is 107 bytes.

### Digest

The payload is split into four big-endian chunks of 31 bytes and packed into BN254 field elements:

```text
payload[107 bytes]
   -> Pack31 (4 field elements)
   -> Poseidon2
   -> digest (BN254 Field)
```

The payload signature covers this digest. It does not cover a JSON serialization.

### Signature

The reference scheme uses Schnorr signatures over Grumpkin, with a Poseidon2-derived challenge, following the pinned Noir libraries described in the protocol specification.

The signature is represented by two 32-byte scalars, `s` and `e`. In Noir, each scalar is represented as two 128-bit limbs:

```text
s = s_lo + (s_hi << 128)
e = e_lo + (e_hi << 128)
```

The verifier reconstructs the scalars and verifies the signature against the trusted public key.

## 2. `vdi_verifier`

Relevant source files:

| File | Purpose |
|---|---|
| `src/verify.nr` | Single-signer signature and attestation verification |
| `src/encoding.nr` | Payload byte decoding, field conversion, and digest-related encoding |
| `src/quorum.nr` | Fixed-size 3-of-5 quorum verification |
| `src/lib.nr` | Library exports |

### Single-signer API

The library exposes `verify_attestation` and related lower-level helpers. The attestation verifier receives:

- the 107-byte payload;
- a trusted Grumpkin public key;
- the signature scalars as 128-bit limbs;
- the expected feed ID;
- expected decimals;
- expected operator-set ID.

The function validates the attestation under the configured trust parameters and returns the decoded attestation data for the consumer.

Conceptually:

```noir
let attestation = verify_attestation(
    payload,
    trusted_operator_public_key,
    s,
    e,
    expected_feed_id,
    expected_decimals,
    expected_operator_set_id,
);
```

Use the exact function signature in `src/verify.nr` for the pinned library version.

### Quorum API

`src/quorum.nr` contains the quorum verifier, including:

- `operator_set_commitment(...)`;
- `verify_quorum_attestation(...)`;
- a fixed operator-set size of five;
- a threshold of three distinct signers;
- signer-index validation and duplicate rejection;
- signature verification against the corresponding operator public key;
- commitment validation for the operator set.

This is a verifier-library capability. It must not be confused with a complete quorum consumer integration. The reference consumer under `vdi_consumer` does not currently call the quorum verifier.

### Tests and vectors

The verifier tests include acceptance and rejection cases for signature/payload verification and quorum plumbing. Shared vectors are located in:

- `../spec/vectors.json` — single-signer attestation vectors;
- `../spec/quorum_vector.json` — quorum test vector.

The protocol specification is the authority for canonical bytes and cryptographic parameters. When changing an encoder, hash implementation, signature scheme, or library version, regenerate and validate vectors across Go and Noir.

## 3. `vdi_consumer`

The reference consumer is in:

```text
vdi_consumer/
  vdi_consumer_contract/
    src/
      main.nr
      capsule.nr
  vdi_consumer_test/
    src/
      lib.nr
```

### Contract configuration

The constructor initializes the public verification configuration, including:

- operator public key coordinates;
- expected feed ID;
- expected decimals;
- operator-set ID;
- maximum permitted observation age.

The current consumer is configured around one trusted operator public key.

### Public/private execution model

The primary integration method is the private capsule-based method:

`verify_and_consume_from_capsule()`

Its conceptual flow is:

1. Read the capsule from PXE using the consumer contract address, the configured slot, and the caller (`msg_sender`) scope.
2. Reject a missing capsule.
3. Reconstruct the signature scalars from their limbs.
4. Call `vdi_verifier::verify_attestation` using the public configuration stored by the consumer.
5. Return the verified value to the private caller.
6. Enqueue a self-call to the public `_consume_round` function.
7. The public self-call enforces expiry, maximum age, and round progression, and records the accepted round.

The contract also contains `verify_and_consume(...)`, a transitional path that accepts attestation fields as arguments rather than loading them from a capsule. Prefer the capsule path for the reference integration.

The public `get_last_round_id()` method exposes the last accepted round for the configured feed.

### Freshness and round semantics

The consumer checks the attestation's time fields against the current block timestamp and the configured `max_age`:

- the attestation must not be expired;
- the observation must not be older than the configured maximum age;
- the round must not move backwards.

The current implementation permits reuse of the same round ID and rejects a lower round ID. This is rollback protection, not one-shot consumption. An application that needs to prevent repeated use for a payout, liquidation, or other one-time action must implement its own consumed-action state.

## 4. Capsule format

The current single-signer capsule is exactly **111 Fields**:

| Index range | Count | Content |
|---|---:|---|
| `0..106` | 107 | Payload bytes, one byte per Field |
| `107` | 1 | `s_lo` |
| `108` | 1 | `s_hi` |
| `109` | 1 | `e_lo` |
| `110` | 1 | `e_hi` |
| **Total** | **111** | |

The capsule slot is `1`. The Noir layout is defined in `vdi_consumer_contract/src/capsule.nr`; the TypeScript serializer is in `client/typescript/src/aztec/capsule.ts`.

The capsule is a transport mechanism. Its contents are untrusted and must be verified by the contract. The capsule is scoped to the consumer contract and the sender account.

### Important quorum distinction

The Go quorum code has helpers for producing quorum capsule fields, and the Noir verifier has a 3-of-5 verification function. The current reference consumer's `AttestationCapsule`, however, is the 111-Field single-signer layout.

The project documents a proposed 132-Field quorum layout in quorum planning material. Do not treat that proposed layout as the active consumer ABI until a dedicated quorum consumer, matching TypeScript serializer, and cross-language golden tests are present and verified together.

## 5. Build and test

Use the toolchain pinned in the repository's `versions.md`. The repository targets Aztec `v6.0.0`; the exact installed CLI and Nargo versions must be compatible with that target.

Verifier library:

```bash
cd contracts/vdi_verifier
nargo test
```

Consumer contract:

```bash
cd contracts/vdi_consumer
aztec compile
aztec test
```

If your local Aztec CLI uses a different workspace invocation, follow the CLI version pinned for the repository and preserve the package paths.

After recompiling the consumer, regenerate TypeScript bindings:

```bash
cd client/typescript
npm run codegen
```

Review generated changes and run the SDK checks:

```bash
npm run typecheck
npm test
npm run build
```

## 6. Integration from an Aztec application

For a private function in your own contract:

1. Define a capsule struct with the exact 111-Field layout and slot `1`.
2. Load it under the intended sender scope.
3. Call the verifier with a trusted public key and expected feed/decimals/operator-set values.
4. Use the returned value only after verification succeeds.
5. Enforce freshness and application-specific replay/one-shot rules in the appropriate execution context.

The trusted public key and expected feed configuration must come from contract state or another trust mechanism chosen by the application. Do not accept a public key supplied only by the capsule or untrusted API response.

The TypeScript SDK's `buildAttestationCapsule` helper constructs the reference capsule. See [`../client/typescript/README.md`](../client/typescript/README.md).

## 7. Security considerations

- **Unaudited:** the contracts and cryptographic integration have not undergone an independent security audit.
- **Trusted key configuration:** a valid signature only proves that the configured key signed the payload.
- **Data quality:** cryptographic verification does not prove that a price or other external fact is true.
- **Clock assumptions:** freshness checks depend on the time source used by the contract and the policy configured by the application.
- **Round semantics:** the reference contract prevents round rollback but does not enforce one-time use of an attestation.
- **Quorum scope:** the quorum verifier library does not make the current consumer quorum-enabled.
- **Compatibility:** Go, TypeScript, and Noir must agree on exact byte encoding, digest, signature scalar layout, and capsule ordering.

## References

- [`../spec/attestation-v1.md`](../spec/attestation-v1.md) — normative payload and signature specification.
- [`../spec/vectors.json`](../spec/vectors.json) — shared single-signer test vectors.
- [`../spec/quorum_vector.json`](../spec/quorum_vector.json) — quorum test vector.
- [`../QUORUM.md`](../QUORUM.md) — current off-chain quorum protocol notes.
- [`../README.md`](../README.md) — project overview and run instructions.
