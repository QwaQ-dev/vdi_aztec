# Explorer backend

The [backend](main.go) polls the public operator APIs, verifies V2
certificates against the configured set, and stores history in SQLite.
It is not a signer. Do not give it operator private keys.

## Run locally

The [local stack](../../../README.md#run-a-local-quorum) serves Explorer on
port 8080 and uses container hostnames for operator URLs. To run the Go
backend outside Docker instead, use a public registry with host-reachable
URLs. The host normally cannot resolve the Docker names node1 to node5. From the repository root:

```bash
cd oracle
go run ./cmd/backend -operator-set "$VDI_OPERATOR_SET_FILE" \
  -v2-network-descriptor "$VDI_V2_NETWORK_DESCRIPTOR" \
  -listen 127.0.0.1:8090 -db explorer.db
```

Set both variables in your shell first. Use the same descriptor bytes as
the operators. The default poll period is 10 seconds, request timeout
2 seconds and retention 30 days. Set `-static` to a built frontend directory
to serve it alongside the API. Set `-cors-origin` to the intended origin.
Enable `-trust-proxy` only behind a proxy that controls forwarded headers.

## Verify operation

- `GET /health` checks the backend. `GET /api/v2/overview?refresh=1`
  requests an updated snapshot.
- `/api/v2/operators`, `/api/v2/operator-set` and `/api/v2/feeds` expose
  measured operators, public configuration and feed definitions.
- `GET /api/v2/attestations?limit=10` lists recent results. Append
  `/BTC/USD/latest` or `/BTC/USD/{round}` to the attestations path instead
  of using the query to retrieve one certificate.
- [Feed proposals](../../../docs/feed-proposals.md) are separate writes.
  Telegram notifications are optional and are not part of consensus.

Explorer attestation responses use camelCase fields; the [operator API](../../../docs/api/v2.md)
uses snake_case. The SDK accepts both. The Explorer operator-set response retains snake_case fields such as `network_id` and `public_key_x`. Check expiry independently of
historical verification. From the Go module run `go test ./internal/explorer`.
