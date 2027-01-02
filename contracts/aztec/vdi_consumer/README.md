# VdiConsumer (Aztec 6.2.0)

Build with `aztec compile` and run `aztec test` here. Run
`bash scripts/test-v2-crosscheck.sh` from the repository root for Go, standalone
Noir verifier and consumer tests. The Aztec compiler reports Brillig constraint
diagnostics inside aztec-nr 6.2.0; review before production use.

[Read different feed types at one address](../../../docs/project/multi-feed.md) · [Registry and upgrade guide](../../../docs/project/registry.md)

## Deployment policy

Deploy **one VdiConsumer for all 25 feeds**. The constructor takes only
`(network, set_id, commitment, ttl, age)`. Network is a 32-byte ID. Both
time bounds are in seconds and apply to every feed. A stricter application
can impose additional bounds. The private result is `(u64, [u8; 32])`.

The [registry](vdi_consumer_contract/src/feeds.nr) binds each full feed ID
to the canonical schema hash, decoder kind, scale and aggregation ID.
BTC/USD and ETH/USD share a schema but have different IDs and independent
round histories. The private call checks both ID and schema. The caller
must select its expected ID from trusted application policy, not copy it
from untrusted witnesses. A lending contract must hardcode or otherwise
constrain the allowed ID for its collateral.

The [generator](../../../oracle/cmd/gen-consumer-feeds/main.go) reads the
operator registry and uses its canonical schema encoders. After a registry
change run `(cd oracle && go run ./cmd/gen-consumer-feeds)` from the root.
Review both generated files, rebuild the SDK and deploy the new contract
class/instance. New feeds are not automatically enabled by an HTTP server.
A new schema also needs a compatible decoder. There is no admin setter.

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

Generate the [contract binding](../../README.md) and use the
[SDK](../../../client/aztec-sdk/README.md) to derive the deployment arguments
and prepare the call. The only private read is `consume_from_capsule(expected_feed: [u8; 32])`.
The feed ID is the big-endian capsule slot. Scope is the immediate caller:
the account for direct calls, or the application contract for nested calls.
The [capsule](vdi_consumer_contract/src/capsule.nr) carries 884 fields, in order:

| Input | Encoding |
| --- | --- |
| header | 217 signed bytes |
| keys | Five ordered affine x/y pairs |
| indices | Three strictly increasing zero-based signer positions |
| limbs | Three rows of s-low, s-high, e-low, e-high (128-bit limbs) |
| value, value_len | Zero-padded CBOR and original byte count |
| manifest, manifest_len | Zero-padded manifest and original byte count |


The [private entrypoint](vdi_consumer_contract/src/main.nr) checks the quorum, then
decodes [numeric](vdi_consumer_contract/src/numeric.nr) or [typed](vdi_consumer_contract/src/typed.nr) bytes. It
enqueues a self-only public call. That call checks block time against
issuance, exclusive expiry and observation age on every call.

## Shared rounds

Within each feed, the first use of a newer round stores its number and signed header digest.
Any caller can submit that same header again, including the original caller.
An equal round with a different digest fails, as does an older round.
Repeated reads still verify the certificate and time bounds but do not
rewrite the stored round. The feed slot, round, digest and three timestamps are public.
The digest can link a read to public Explorer data. The contract does not
write the decoded value to public storage.

Applications that permit only one payout or vote per user must enforce
that rule in their own state. The oracle does not track who has read a round.
Single-feed instances require [migration](../../../docs/migration.md). Regenerate bindings; the previous eight-argument consume call is incompatible.

Use the private return in the same transaction. Simulation alone never
updates the cursor. A revert rolls back consumption. Read `last_round(feed_id)`
to inspect the committed cursor. The network ID is stored as [two 128-bit limbs](vdi_consumer_contract/src/packing.nr). The compiled policy table also uses two limbs for each feed ID and schema hash. The constructor receives the network as 32 bytes.
Policy changes require a new instance. Plan replay state across migrations.
