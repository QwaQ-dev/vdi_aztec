# Explorer HTTP examples

Use the Explorer origin for the dashboard, not a single operator. All routes below are GET unless noted. [Operator API](../../docs/api/v2.md) responses have a different envelope.

| Path | Use |
| --- | --- |
| `/health` | Backend liveness, not feed availability |
| `/api/v2/overview?refresh=1` | Request a poll; omit the query for the current snapshot |
| `/api/v2/operators`, `/api/v2/operators/op-1` | Operator telemetry |
| `/api/v2/operator-set` | Inspect public configuration, not a trust anchor |
| `/api/v2/feeds`, `/api/v2/feeds/BTC/USD` | List definitions or inspect one |
| `/api/v2/attestations?limit=10` | Recent history across feeds |
| `/api/v2/attestations/BTC/USD/latest` | Latest indexed certificate; replace latest with a decimal round for history |
| `POST /api/feed-proposals` | [Submit a proposal](../../docs/feed-proposals.md), outside consensus |

## Browser example

Run in the console on the Explorer origin. This displays telemetry, not an authenticated trade signal.

```js
async function latest(feed) {
  const path = feed.split('/').map(encodeURIComponent).join('/');
  const res = await fetch('/api/v2/attestations/' + path + '/latest', {
    signal: AbortSignal.timeout(8000),
  });
  if (!res.ok) throw Error('Explorer HTTP ' + res.status);
  const a = await res.json();
  if (a.feedId !== feed || !a.certificate) throw Error('Unexpected response');
  return a;
}
const a = await latest('BTC/USD');
console.table({ feed: a.feedId, round: a.roundId, observed: a.observedAt,
  expires: a.validUntil, digest: a.digest });
```

Explorer display timestamps are ISO strings. The signed header uses Unix seconds. For application logic, pass the original object to the [SDK](../../client/typescript/README.md) and use bigint fields from its decoded header. JSON numbers can lose precision.

## Handle failures

- **400:** check the round syntax and path. **404:** distinguish a missing API route from a feed with no indexed round by querying overview and the registry.
- **409:** a verified conflict quarantined the feed. Stop consumption and investigate with operators; do not bypass quarantine with a cached copy.
- **Timeout or 5xx:** back off and retry with a limit. Keep unavailable values distinct from zero. Never use fixtures in a transaction.
- **200 but stale:** inspect observation age and expiry. Check [network coverage](../../docs/api/v2.md) and wait for a new round.
