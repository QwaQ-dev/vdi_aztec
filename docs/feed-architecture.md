# V2 feed pipeline

| Stage | Implementation | Output |
| --- | --- | --- |
| Register | [Feed registry](../oracle/internal/typedfeeds/registry.go) | Feed ID, handler, schema version and policy |
| Observe | [Providers](../oracle/internal/providers/) and [aggregation](../oracle/internal/aggregator/) | Numeric quotes, exchange state or a verified drand beacon |
| Encode | [Typed values](../oracle/internal/typedfeeds/v2.go) and [V2 codec](../oracle/internal/attestv2/) | Deterministic CBOR, value and manifest commitments, 217-byte header |
| Sign | [Runtime](../oracle/internal/typedfeeds/runtime.go) and [store](../oracle/internal/store/) | A quorum certificate and its original artifacts on the proposer |
| Index | [Explorer poller](../oracle/internal/explorer/poller.go) | Verified certificate history across operators |
| Prepare | [TypeScript SDK](../client/aztec-sdk/README.md) | Typed preview and padded private witnesses |
| Consume | [Aztec consumer](../contracts/aztec/vdi_consumer/README.md) | Private result, public timing checks and replay cursor |

## Diagnosing missing data

If a feed appears in the registry but has no current value, check the
provider response and the elected proposer for that round. Other nodes
may return 404. Explorer keeps historical certificates after expiry. Check [operator readiness and feed data](api/v2.md) separately.

Numeric collection groups requests by provider within an operator round.
Market status and drand have their own handlers. Each feed has an elected
proposer; [quorum](QUORUM.md) is per header, not per HTTP response.

## Consumer configuration

Pin the deployment network, operator commitment and time bounds independently
of the server. The [compiled registry](project/registry.md) pins schema, scale,
decoder and aggregation for each expected ID. Use [one consumer](project/multi-feed.md)
for the whole registry. Preserve raw CBOR and certificate bytes; JSON
display values can lose precision. The contract updates the last accepted
round for that feed only if the transaction succeeds. See
[security limitations](SECURITY.md).
