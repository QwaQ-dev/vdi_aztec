# VdiConsumer (Aztec 6.2.0)

Build with `aztec compile` and run `aztec-nargo test` here. Run
`bash scripts/test-v2-crosscheck.sh` from the repository root for Go, standalone
Noir verifier and consumer tests. The Aztec compiler reports Brillig constraint
diagnostics inside aztec-nr 6.2.0; review before production use.

## Deployment policy

Deploy one shared instance per feed. Any account or contract can call it.
Pin the network ID, feed ID, schema hash, operator set ID and commitment,
kind, scale, approved aggregation ID, maximum TTL and observation age (seconds)
from trusted configuration. The private result is a pair `(u64, [u8; 32])`.
Pin kind immediately after commitment in the constructor:

| kind | Registry feed | First result | Second result |
|---|---|---|---|
| 0 | uint (all numeric feeds) | unsigned mantissa at configured scale | zeros |
| 1 | NYSE, NASDAQ, LSE market status | enum code | zeros |
| 2 | DRAND/MAINNET | beacon round | randomness |
| 3 | DRAND/QUICKNET | beacon round | randomness |

Numeric aggregation is 1. Market codes: 1 pre_market, 2 open, 3 post_market, 4 closed, 5 halted,
6 unknown. Scale is ignored for nonnumeric feeds. Market and beacon feeds
use aggregation 0. All require nonzero source count. Drand checks chain,
signature sizes, the signed verified flag and SHA-256(signature) against
randomness. BLS verification is performed by operators, not by this circuit.
Beacon rounds are distinct from the VDI replay cursor.

This extended Noir profile accepts 384 value bytes and 256 manifest bytes
to accommodate chained mainnet beacons. Wire bytes and hashes are unchanged.

## Consume an attestation

Generate the [contract binding](../README.md) and use the
[SDK](../../client/typescript/README.md) to derive the deployment arguments
and prepare the call. The private entrypoint takes these positional inputs:

| Input | Encoding |
| --- | --- |
| header | 217 signed bytes |
| keys | Five ordered affine x/y pairs |
| indices | Three strictly increasing zero-based signer positions |
| limbs | Three rows of s-low, s-high, e-low, e-high (128-bit limbs) |
| value, value_len | Zero-padded CBOR and original byte count |
| manifest, manifest_len | Zero-padded manifest and original byte count |

The [private entrypoint](src/main.nr) checks the quorum, then
decodes [numeric](src/numeric.nr) or [typed](src/typed.nr) bytes. It
enqueues a self-only public call. That call checks block time against
issuance, exclusive expiry and observation age on every call.

## Shared rounds

The first use of a newer round stores its number and signed header digest.
Any caller can submit that same header again, including the original caller.
An equal round with a different digest fails, as does an older round.
Repeated reads still verify the certificate and time bounds but do not
rewrite the stored round. The round, digest and three timestamps are public.
The digest can link a read to public Explorer data. The contract does not
write the decoded value to public storage.

Applications that permit only one payout or vote per user must enforce
that rule in their own state. The oracle does not track who has read a round.
Existing instances with a caller restriction require redeployment. Regenerate
bindings and remove the caller argument from the constructor.

Use the private return in the same transaction. Simulation alone never
updates the cursor. A revert rolls back consumption. Read `last_round()`
to inspect the committed cursor. Network, feed and schema identifiers use
[two 128-bit limbs each](src/packing.nr) in storage to preserve all bits
within Aztec's public write limit; the constructor still takes byte arrays.
Policy changes require a new instance. Plan replay state across migrations.
