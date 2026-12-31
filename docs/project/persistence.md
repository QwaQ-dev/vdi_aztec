# Persistence and recovery

A node restart, an Explorer restart and a contract migration have different consequences. They do not share one database.

## Operator signing state

An operator must remember what it has already signed even if the proposer never completes a certificate. Otherwise a restarted process could sign another header for the same slot. Keep the signing database with its key identity and prevent concurrent writers using independent copies.

If voting history is missing or a backup may be stale, stop signing under that identity. Reconcile durable state or coordinate a replacement set. Do not delete the database and retry.

## Explorer history

Explorer indexes verified certificates for queries across proposers. Retention can remove historical results. A verified conflict is different from an ordinary missing row: the affected feed is quarantined for that set and conflict evidence survives history pruning. Treat HTTP 409 as an incident, not a cache miss.

## Contract state

The shared consumer keeps a separate accepted round and digest for each feed, independently of Explorer. Restoring an earlier Explorer snapshot cannot lower that cursor. Deploying a new consumer creates a separate history, so plan the transition and preserve application-level claim records.

See [operator operations](../../oracle/typed-v2-runtime.md), [Explorer storage](../../oracle/cmd/backend/README.md) and [key management](../SECURITY.md).
