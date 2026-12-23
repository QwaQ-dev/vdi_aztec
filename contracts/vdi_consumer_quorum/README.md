# vdi_consumer_quorum

Reference consumer for **3-of-5 quorum** VDI attestations. Same shape as `vdi_consumer` (capsule in, price out privately, only the round id public), with the single operator key replaced by a commitment to the operator set.

| Function | Kind | Purpose |
|---|---|---|
| `constructor(operator_set_commitment, btc_feed_id, eth_feed_id, decimals, operator_set_id, max_age)` | private initializer | Pins the trusted operator set, the two feeds and the policy. `decimals` is shared. |
| `verify_and_consume_from_capsule(feed_id)` | private | Loads the 132-Field `QuorumCapsule` (slot **2**), verifies it with `vdi_verifier::verify_quorum_attestation`, returns the price to the caller. |
| `_consume_round(...)` | public, `only_self` | Freshness (`valid_until`, `max_age`) and rollback protection (`round_id >= last`: a fresh round can be reused). |
| `get_last_round_id(feed_id)` | public | Last accepted round. |
| `get_operator_set_commitment()` | public | The trusted set, for operators and auditors. |

A separate package on purpose: `vdi_consumer` (single signer, slot 1) keeps working unchanged. Use a **new** `operator_set_id` for the quorum set.

## Deploy

```bash
(cd ../../oracle && go run ./cmd/vdi-commitment path/to/operator_set.json)  # prints operator_set_commitment and checks the set
aztec compile && aztec codegen target -o ../../client/typescript/src/generated
# deploy with: operator_set_commitment, btc_feed_id, eth_feed_id, decimals, operator_set_id, max_age
```

The commitment is immutable. Rotating operators means deploying a new consumer with the new commitment (or adding a governed update, which this reference does not include).

## Capsule

`src/capsule.nr` is the layout; the TS SDK writes the 132 Fields in that order (`quorumCapsuleFields`; the Go reference is `vdiclient.Attestation.CapsuleFields`).

## Cost

Not measured for the two-feed version. Run `npm run profile` in `client/typescript`.
