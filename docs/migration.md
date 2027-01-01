# Move to VDI 0.3.0

## Replace the old integration

| Concern | V2 application |
| --- | --- |
| Discovery | Explorer: `GET /api/v2/feeds`; operator: `GET /v2/feeds`. Preserve the slash in BTC/USD. |
| SDK base URL | Pass the Explorer origin plus `/api`, or a bare operator origin. The client adds `/v2`. |
| Payload | Pass the complete response to `prepareConsumption`. Do not rebuild CBOR from JSON or rely on a displayed signer count. |
| Contract | Regenerate Aztec 6.2.0 bindings. Replace old single-feed instances with one multi-feed consumer. Rebuild the SDK and bindings together: consume_from_capsule takes only the expected feed ID and last_round takes a feed ID. Pass `consumerConstructorArgs(policy)` after awaiting it. |
| Replay | The same round and digest can be read again. Older rounds fail. Store a separate claim ID or nullifier for single-use actions. |

V2 is the wire format. Do not rename domain separators, edit frozen vectors or bump feed schema versions to match a release number. Old signed bytes cannot be converted by renaming JSON keys. Obtain a new certificate.

## Upgrade a single-feed installation

1. Rebuild the [contract and bindings](../contracts/README.md) and the SDK from the same revision. The artifact is now `vdi_consumer_contract-VdiConsumer.json`.
2. Deploy once with network ID, set ID, commitment, maximum TTL and maximum age. Pick bounds suitable for all enabled feeds. Do not pass the old feed, schema, kind, scale or aggregation arguments.
3. Replace the application’s feed-to-address map with one trusted address. Keep the feed choice in application policy. Attach the capsule and call `consume_from_capsule(expectedFeed)`. Query `last_round` using the full 32-byte feed ID.
4. Record the last accepted round and digest of each old instance before switching. A new instance does not inherit them. Preserve application claim records and enforce migration floors independently per feed.
5. [Read BTC and ETH](project/multi-feed.md) at the same address. Verify that accepting BTC alone leaves ETH untouched. Check the market and both beacon profiles before retiring the old addresses.

A move between V2 consumer ABIs does not change the certificate format. A fresh V2 certificate can still be used if its policy matches.

## Check the public deployment

Run after deploying both backend and UI. This is a compatibility probe, not a statement that the host is already upgraded. Requires curl and jq.

```bash
VDI=https://vdi-aztec.go.altare.global
curl -fsS "$VDI/api/v2/overview" | jq -e '{tickSeconds,currentRound,missingFeeds} | select(.tickSeconds > 0)'
curl -fsS "$VDI/api/v2/operator-set" | jq .
curl -fsS "$VDI/api/v2/attestations/BTC/USD/latest" |
  jq -e 'select(.feedId == "BTC/USD" and .header and .certificate and .valueCbor) | {roundId,observedAt,validUntil}'
```

1. A 404 on overview or HTML instead of JSON means the route is not usable. Check the backend release and proxy path before debugging a feed. Do not fall back to demo data.
2. Compare the descriptor bytes, set ID, ordered keys and commitment with independently delivered deployment records. The local one-minute Compose profile is **not** the 15-minute Altare profile. Five processes on one VPS have a common failure domain.
3. Check that the TTL and age budget cover the intended update cadence and proving delay without accepting stale prices. A 600-second age limit deliberately leaves gaps on a 900-second schedule.
4. Run [local tests](testing.md), then test proof generation and inclusion on the intended Aztec network with a funded test account. Record the deployment address, network, set, policy, round and receipt. Never publish wallet secrets or use local genesis accounts on testnet.

A change in slot duration can decrease round IDs. Coordinate a new operator set and fresh consumer state; preserve historical databases and signing locks. Never reset an existing key's voting history to make old rounds acceptable. See [security](SECURITY.md) and the [Altare runbook](../oracle/ALTARE-set200.md).
