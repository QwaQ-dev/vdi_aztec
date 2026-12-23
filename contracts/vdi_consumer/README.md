# vdi_consumer

Reference consumer for VDI attestations. It loads an attestation from a PXE capsule, verifies it with `vdi_verifier`, returns the price to the caller privately and records only the round id publicly.

| Function | Kind | Purpose |
|---|---|---|
| `verify_and_consume_from_capsule()` | private | Capsule path. Returns the verified price to the caller. |
| `verify_and_consume(payload, s_lo, s_hi, e_lo, e_hi)` | private | Same checks, attestation passed as arguments (transition path). |
| `_consume_round(...)` | public, `only_self` | Freshness (`valid_until`, `max_age`) and rollback protection (`round_id >= last`). |
| `get_last_round_id()` | public | Last accepted round. |

The capsule layout and slot are defined in `vdi_consumer_contract/src/capsule.nr`. The TypeScript SDK targets the quorum layout, not this one.

## Build and test

```bash
aztec compile
aztec test
```

## Quorum status

This is the legacy single-signer consumer: it verifies **one** signature and the TypeScript SDK no longer supports it. Use [`vdi_consumer_quorum`](../vdi_consumer_quorum/README.md).
