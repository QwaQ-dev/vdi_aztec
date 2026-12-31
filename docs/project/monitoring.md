# Monitoring and troubleshooting

Start with the failing layer. A working website does not imply a fresh feed, and a fresh feed does not imply a successful Aztec transaction.

## Check a local deployment

```bash
curl -fsS http://127.0.0.1:18081/ready
curl -fsS http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/api/v2/overview
curl -fsS http://127.0.0.1:8080/api/v2/operators
curl -fsS http://127.0.0.1:8080/api/v2/attestations/BTC/USD/latest
```

## Interpret the result

| Symptom | First check | Next action |
| --- | --- | --- |
| Explorer shows demo data | Is overview returning JSON? | Check backend, proxy and browser origin |
| A single operator returns 404 | Is it the proposer for that slot? | Compare Explorer and the other operators |
| Repeated missing slots | Proposer connectivity, provider quotas, clocks | Inspect node logs and source counts |
| HTTP 409 | Conflicting verified certificates | Stop using the feed and preserve evidence |
| Unknown feed or unexpected decoder | Compare the exact feed name with the SDK and deployed registry revision | Check [registry changes](registry.md); a listing in Explorer is not sufficient |
| SDK reports a mismatch | Descriptor bytes, set, schema, scale and raw CBOR | Compare trusted records, not just display JSON |
| Simulation passes but submission fails | Block time and accepted cursor | Check the receipt and fetch a current round |
| Contract cannot be found | Aztec network, address and generated ABI | Confirm deployment and rebuild bindings |

## What to alert on

Track consecutive missed slots per feed, the age of the latest observation, time remaining for inclusion, reachable operators and certificate verification errors. Compare gaps to the configured slot duration, not the browser refresh rate. Alert on a verified conflict immediately. Keep provider tokens and signing keys out of diagnostic reports.

See [API examples](../../website/frontend/API_INTEGRATION.md) and [recovery guidance](persistence.md).
