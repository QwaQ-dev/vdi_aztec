# VDI Explorer backend

Part of the working 3-of-5 quorum. Run the commands below from `oracle/`.

Polls the operators' public APIs, **cryptographically verifies every certificate against the configured operator set**, stores the
verified history in SQLite, and serves `/api/v1/*` for the Explorer UI.

```bash
go run ./cmd/backend -operator-set operator_set.json -listen :8090 -db explorer.db
go test ./internal/explorer
```

| Flag | Default | |
|---|---|---|
| `-operator-set` | `operator_set.json` | public keys and URLs of the operators |
| `-listen` | `:8090` | |
| `-db` | `explorer.db` | verified history + heartbeats (SQLite) |
| `-poll` | `10s` | polling interval |
| `-node-timeout` | `2s` | per-request timeout; one stuck operator cannot hang a cycle |
| `-tick` | `5m` | slot length, until an operator reports its own |
| `-cors-origin` | `*` | set to the site's origin in production |
| `-retention` | `720h` | how long certificates are kept |
| `-static` | empty | directory with the built frontend (empty = API only) |

## Feed proposals

`POST /api/feed-proposals` (see `docs/feed-proposals.md`) stores the request in the `feed_proposals`
table of the `-db` file and then notifies a Telegram chat. Set `VDI_TELEGRAM_BOT_TOKEN` and
`VDI_TELEGRAM_CHAT_ID`; without them proposals are still saved and are sent once both are set.
Failed deliveries are retried with backoff. Limits: one accepted proposal per 10 minutes and 10 requests per hour per IP, 20 proposals per day
in total, and the same data cannot be requested twice within a day; behind a reverse
proxy start with `-trust-proxy`, otherwise all visitors share one limit.

## API

| Route | Returns |
|---|---|
| `GET /api/v1/overview[?refresh=1]` | `networkStatus, activeOperators, configuredOperators, quorumModel, feedsCount, feeds, latestAttestationRound/Feed, lastUpdatedUtc, conflicts, isDemo`. `refresh=1` polls now (rate-limited). |
| `GET /api/v1/operators`, `/operators/{id}` | the 5 slots (`op-1`..): `overallStatus, connectivity, apiHealth, dataFreshness, signingHealth, verification, quorumParticipation, lastHeartbeat, latestRound, operatorSetId, pubKeyX/Y, configuredFeeds, note`; detail adds `telemetry` (last 50 polls) |
| `GET /api/v1/feeds`, `/feeds/{id}` | `id` (`BTC-USD`), `name`, `feedIdHex`, `latestValue` ("3,200.00000000"), `rawValue`, `decimals`, `observedAt/issuedAt/validUntil`, `sourceCount`, `spreadBps`, `roundId`, `freshness`, `payloadHex`, `signers`, `threshold`, `attestationId` |
| `GET /api/v1/attestations?q=&limit=&cursor=` | `{items, nextCursor}`, newest first; `q` matches round, feed, digest; limit max 200 |
| `GET /api/v1/attestations/{id}` | one attestation: decoded fields, `payloadHex`, `digest`, `signatures[]` (`sigS/sigE` = first, for the single-signature UI) |
| `GET /api/v1/decode?hex=` | server-side decoder with the same rules as the browser's |
| `GET /api/v1/operator-set` | the public operator set |
| `GET /v1/feeds`, `/v1/attestations/{feed}/latest`, `/{round}` | operator-style routes served from the verified store, with `ETag` and short `Cache-Control`; `pkg/vdiclient` can use the Explorer as an endpoint |

**Attestation ids are `feed:round` (`BTC-USD:6000123`).** Round ids are `time / slot`, shared by all
feeds, so a round number alone is ambiguous (a bare number returns 409 with the candidates).

## What the statuses mean (everything is measured, otherwise `Unknown`)

* `connectivity` Reachable/Unreachable: did the last poll answer. `Unknown` before the first poll.
* `apiHealth`: the operator answers and identifies itself correctly (right id and operator set). `Degraded` otherwise.
* `dataFreshness`: age of the newest certificate the operator serves (`Stale` after 1.5 slots, `Expired` past `valid_until`).
* `verification`: `Verified` if what it served in the last poll verified against the operator set, `Invalid` if any certificate failed. Failed certificates are never stored.
* `signingHealth` / `quorumParticipation`: from signatures inside recent certificates. **A leader stops at the threshold, so a healthy operator can be absent from several certificates.** Absence only becomes `Degraded` after 12 recent certificates without a signature; before that it is `Unknown`.
* `networkStatus`: `Healthy` only if at least the threshold of operators is reachable, every feed is `Fresh`, and there is no conflict. `Offline` if nobody answers. `Unknown` before the first poll.
* `conflicts`: two different, individually valid certificates for one round (the case 3-of-5 cannot exclude). The first is kept, the event is counted and makes the network `Degraded`.

## Security

* No private keys: it reads only the public operator set. Operator URLs are not exposed in responses.
* Ingestion validates payload length (107 bytes), domain, field consistency, operator set, all signatures, timestamp order and a future-`issued_at` bound before anything is written.
* `latest` can never move backwards; stored history is append-only.
* Bounded inputs: `q` ≤ 100 chars, `limit` ≤ 200, body size limited, parameterised SQL.
