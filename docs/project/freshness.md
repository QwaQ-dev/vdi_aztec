# Freshness and replay

A certificate can be authentic and still be unusable. Check both the clock and the consumer's accepted history.

## Three clocks

Consider a measurement observed at 12:00:00 UTC, issued at 12:01:00 and expiring at 12:41:00. The consumer allows a maximum TTL of 40 minutes and a maximum observation age of 10 minutes.

| Block time | Decision |
| --- | --- |
| 12:00:59 | Too early: the statement has not been issued |
| 12:10:00 | Age is exactly 600 seconds; the time checks pass |
| 12:10:01 | Too old, despite 31 minutes remaining until expiry |
| 12:41:00 | Expired even if a different policy allowed a longer observation age |

TTL limits the entire interval from issuance to expiry, not the time remaining when fetched. A 40-minute certificate fails a 20-minute TTL policy immediately. Allow time for proving and inclusion. The SDK's local clock does not control the block timestamp.

## One cursor per feed, shared by all callers

Suppose the consumer has accepted BTC/USD round 42 with digest A. This does not affect ETH/USD. For BTC/USD, assuming all other checks pass:

- **42, A:** Alice and Bob can both read it, repeatedly.
- **42, B:** rejected because the header conflicts.
- **41:** rejected even if its expiry is in the future.
- **43:** accepted and advances the cursor. Round 42 can no longer be used.

An SDK lastRound option is an inclusive local floor, not a reservation. Another transaction can advance the cursor before yours lands. Fetch a new certificate and simulate again. See [shared consumer state](../../contracts/aztec/vdi_consumer/README.md).
