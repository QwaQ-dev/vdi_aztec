# Running V2 operators

Run commands from the repository root. Use the five-node stack for local
development or the single-node template for a host with an external signer.
Do not mix their signing modes or databases.

## Five local operators

Follow [first setup](../README.md#run-a-local-quorum) to create a test
registry and node environments. Keep these files together. If a registry
or key is missing from an existing deployment, recover it rather than
generating unrelated keys over the existing state.

```bash
docker compose -f docker-compose.quorum.yml ps
docker compose -f docker-compose.quorum.yml logs --tail 100 node1 explorer
curl -fsS http://127.0.0.1:18081/v2/status
curl -fsS http://127.0.0.1:8080/api/v2/attestations/BTC/USD/latest
```

| Service | Host endpoint | Purpose |
| --- | --- | --- |
| node1 to node5 | 127.0.0.1, ports 18081-18085 | Operator API, mapped to container port 8081 |
| explorer | 127.0.0.1:8080 | UI and verified history across proposers |

The [Compose file](../docker-compose.quorum.yml) sets a one-minute slot,
40-minute TTL, six-minute default signing age and eight-second peer timeout.
Feed-specific age and provider quotas are separate. Membership, exact
network descriptor bytes and feed definitions must agree on every node.
The test stack explicitly enables the non-constant-time reference signer.

Stop with `docker compose -f docker-compose.quorum.yml down`. Keep the
volumes: they contain voting history and quota state. Do not roll back
signing state under an active key.

## One operator with an external signer

Set these Compose variables before using the
[single-node template](../docker-compose.operator.yml):

| Variable | Value |
| --- | --- |
| VDI_OPERATOR_ID | Registered operator ID, 1-255 |
| VDI_OPERATOR_SET_FILE | Public registry with reachable peer URLs |
| VDI_OPERATOR_ENV_FILE | Operator-specific environment, including VDI_V2_NETWORK_DESCRIPTOR and provider credentials |
| VDI_SIGNER_DIRECTORY | Directory containing signer.sock, accessible to container UID 10001 |
| VDI_FEEDS_FILE / VDI_OPERATOR_PORT | Optional overrides; defaults are oracle/feeds.yaml and 8081 |

```bash
docker compose -f docker-compose.operator.yml up -d --build
curl -fsS http://127.0.0.1:8081/ready
```

Do not set VDI_OPERATOR_SK in external mode. The [socket bridge](internal/signer/socket.go)
posts a 32-byte big-endian digest to `/v2/sign-digest` as
`application/octet-stream`. Return HTTP 200 with exactly 64 raw bytes
(suite 0x01, s then e). The node verifies responses against the registered
key. Startup checks key possession; failure does not enable a fallback key.
Both peer authentication and attestation signing use this interface.

## Diagnose missing rounds

- Check `/healthz` for liveness and `/ready` for durable storage readiness.
- Check `/v2/status` for the [elected proposer](../docs/QUORUM.md). A
  different operator may have no local certificate for that round.
- Compare [source availability](PROVIDERS.md), clock, network descriptor,
  registry ordering and peer reachability. Never expose the signing route
  as a public client API. See [security](../docs/SECURITY.md).
