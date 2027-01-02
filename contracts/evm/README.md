# EVM signature pilot (local only)

Run `npm ci && npm test` here with Node 24+ and a platform supported by Anvil.
Two local EVMs use Fuji and Arbitrum Sepolia chain IDs, not public RPCs or
chain-specific fee models. Tests generate ephemeral **separate** EVM keys.
Never import Aztec signing keys or re-label an existing signed certificate.

The pilot reuses the [V2 layout](../../spec/attestation-v2.md), not its frozen
certificate format. Suite 0x03 is local and unregistered. Existing Go, SDK
and Noir validators must continue to reject it. Use the descriptor in
[profile.mjs](./profile.mjs) and EIP-712 Attestation(bytes header) bound to
the chain and deployed verifier. Three distinct members of a fixed five
sign the same 217 bytes, sorted by ascending recovered address. The test
reuses a V2 value and schema, not a live operator round.

This is not a production consumer. Pin the verifier, feed and schema in the
calling application. Enforce maximum age, TTL, source/aggregation policy,
canonical decoding, per-feed replay floors and action-specific replay rules.
Do not treat caller-supplied identity parameters as trusted policy.

Before public deployment: specify and review the profile, integrate independent
Go signers with durable target-specific locks, provision a trusted operator set,
cross-check vectors, and exercise the consumer on real testnets. No PQC or
ZK verification is provided by this adapter.
