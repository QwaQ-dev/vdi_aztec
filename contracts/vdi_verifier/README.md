# `vdi_verifier` -  reusable Noir verification library

This package (`type = "lib"`) provides VDI Attestation v1 encoding/decoding, digest generation and Schnorr verification, plus a fixed 3-of-5 operator quorum verifier. It is intended to be imported by Aztec/Noir applications that need authenticated external data without implementing the VDI cryptographic primitives themselves.

## External Git dependency

## Import `vdi_verifier` from Git (external Noir projects)

The verifier is a reusable Noir library in this repository. A consumer outside this monorepo can pin it as a Nargo Git dependency: use the repository tag and package directory. The repository tag `v0.2.1` is present in this source snapshot.

```toml
[dependencies]
# Aztec dependency should match the contract/toolchain version used by your app.
aztec = { git = "https://github.com/aztec-labs-eng/aztec-nr", tag = "v6.0.0", directory = "aztec" }
vdi_verifier = { git = "https://github.com/QwaQ-dev/vdi_aztec", tag = "v0.2.1", directory = "contracts/vdi_verifier" }
```

Then import the library API in Noir: 

```noir
use vdi_verifier::{
    Attestation,
    verify_quorum_attestation,
    operators_from_coordinates,
    signatures_from_limbs,
    operator_set_commitment,
};
```

`verify_quorum_attestation` verifies the canonical payload, expected feed/decimals/operator-set ID, committed five-key operator set, three distinct sorted signer indices, and all three Schnorr signatures. Freshness, application-specific limits, round/replay policy, and the use of the returned value remain the calling contract's responsibility. `vdi_consumer_quorum` is the reference implementation.

For development inside this repository, the local dependency remains convenient: `vdi_verifier = { path = "../../vdi_verifier" }`. For released applications, prefer a pinned Git tag over a moving branch. The dependency is source code compiled into the Noir circuit; it is not a runtime service or npm package.

## Exported API

From `src/lib.nr`: `Attestation`, `attestation_digest`, `decode_attestation`, `encode_attestation`, `pack31`, `validate_domain`, `validate_fields`, `verify_domain`, `scalar_from_limbs`, `try_verify_attestation`, `verify_attestation`, `verify_signature_only`, `N_OPERATORS`, `THRESHOLD`, `OperatorSignature`, `operators_from_coordinates`, `signatures_from_limbs`, `operator_set_commitment`, and `verify_quorum_attestation`. Confirm exact signatures in the pinned release source when integrating.

### Quorum verification

`verify_quorum_attestation(...)` verifies: canonical 107-byte domain/payload fields; expected feed ID, decimals and operator-set ID; the five public keys against the contract's stored Poseidon2 commitment; distinct operator keys; three sorted, unique signer indices in range; and three valid signatures over the same payload digest. It returns the decoded `Attestation`.

Freshness, max-age, feed business rules, round rollback, one-time use, and application policy are intentionally enforced by the calling contract. The library does not fetch data, contact operators, or create Capsules.

## Capsule integration

The reference quorum consumer uses a 132-Field Capsule in slot `2`. Capsule data is untrusted: it is passed to `verify_quorum_attestation` and validated inside Noir. See [`../vdi_consumer_quorum/README.md`](../vdi_consumer_quorum/README.md) and [`../../client/typescript/README.md`](../../client/typescript/README.md) for the reference transport.

## Tests

```bash
nargo test
```

VDI is experimental and unaudited. A valid signature confirms key authorization over a payload, not the truthfulness of upstream data.
