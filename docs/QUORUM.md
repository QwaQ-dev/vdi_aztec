# Operator quorum and replay protection

The local profile uses three distinct signatures from five ordered keys.
Operator IDs identify processes. Certificate indices are zero-based positions
in the set ordered by ascending operator ID, not the IDs themselves.

## One feed, one round

1. [Runtime.Leader](../oracle/internal/typedfeeds/runtime.go) takes the last
   eight bytes of the feed ID as a big-endian integer. The proposer position
   is the round plus that offset modulo the number of operators.
2. The proposer obtains a typed observation and requests signatures over one
   header. Peers authenticate the proposer and validate the proposal against
   their own observations and feed policy.
3. Durable signing state prevents a second conflicting vote. The proposer
   persists a certificate after reaching threshold. Other operators may
   return 404 for that round even when they signed it.
4. [Explorer](../oracle/cmd/backend/README.md) polls the set. The consumer
   separately checks trusted membership, signatures and commitments and
   advances only the selected feed’s cursor, and only for a strictly newer round. Anyone can
   reuse the same signed header while current and fresh. Reading a round
   again does not authorize an operator to sign a different header.

There is no automatic replacement proposer within a round. A missed slot
does not authorize a second leader. [View changes](leader-failover-v1.md)
are a design proposal; storage primitives alone do not enable failover.

## Check a local registry

```bash
(cd oracle && go run ./cmd/vdi-commitment ../quorum/operator_set.json)
```

Use the set ID, commitment and ordered keys from trusted configuration.
Use the [SDK](../client/typescript/README.md) to assemble the constructor arguments. Never run two signers
with the same key and independent databases. Preserve signing locks during
upgrades; do not reset a volume to clear a signing error.
