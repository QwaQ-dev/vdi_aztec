# V2 verifier library

This is a Noir library, not a deployed contract. It accepts byte arrays
and operator witnesses and returns predicates. The calling circuit must
assert success. For stateful consumption use [VdiConsumer](../vdi_consumer/README.md).

## Entry points

- [Public exports](src/lib.nr) include the fixed header length, suite,
  five-key set size, three-signature threshold and commitment helpers.
- [verify_v2_quorum_header](src/attestation_v2.nr) checks header policy,
  both SHA-256 commitments, the pinned operator-set commitment, distinct
  keys, ordered signer indices and all three suite 0x01 signatures.
  The single-signature helper is not a quorum check.
- [operator_set_commitment](src/quorum.nr) hashes the set ID and the five
  ordered affine key pairs. Pin the result independently of the witness.
- [Commitment helpers](src/commitments_v2.nr) hash the declared prefix,
  not fixed-array padding. Value capacity is a compile-time parameter.
  The original fixtures use 256 bytes and the typed consumer uses 384.
  Manifest capacity is 256; zero length represents no evidence.

The verifier's last accepted round argument is a strict update floor. The
shared consumer uses zero for the private check and checks its current
round and digest in the public self-call.

The verifier does not parse application CBOR, authenticate a data source,
read chain time or persist the replay cursor. Callers must bind these checks
to trusted policy and use the exact committed bytes.

## Verify changes

Run `nargo test` here with Nargo 1.0.0. From the repository root run
`bash scripts/test-v2-crosscheck.sh` for Go and both Noir suites.
Compare changes against the [wire contract](../../../spec/attestation-v2.md)
and [frozen vectors](../../../spec/v2-vectors.json).
