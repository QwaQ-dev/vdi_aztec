# Use Explorer

## Trace a BTC/USD quote

1. Open **Overview**. Check the telemetry label first. **DEMO DATA** is a local illustration, not a market quote. Refresh requests a backend poll; it does not make operators sign a new round.
2. In **Feeds**, open **BTC/USD**. A planned entry has no data contract yet. For an implemented feed, look for a round number and copy the V2 attestation digest. A registry entry alone does not guarantee a quote.
3. In **Attestations**, open the row for the same pair and round. Round numbers are shared across feeds. Compare the digest, observation time, expiry and operator set. Copy the base64 certificate to inspect the exact response, not the formatted price.
4. In **Operators**, check which nodes Explorer can reach. A reachable node need not have signed this round. The elected proposer may be the only node with the full certificate.

## Reproduce a historical read

With curl and jq, keep the round fixed even if a new quote arrives between requests:

```bash
base=http://127.0.0.1:8080/api/v2/attestations
round=$(curl -fsS "$base/BTC/USD/latest" | jq -er '.roundId') &&
curl -fsS "$base/BTC/USD/$round" |
  jq '{feedId, roundId, digest, observedAt, issuedAt, validUntil, signers, threshold}'
```

**Observed** is when the measurement was made. **Issued** is when the attestation was issued. **First seen** is when Explorer indexed it. At expiry the certificate is already unusable. An application may reject it earlier: a 10-minute age limit rejects an 11-minute-old observation even during a 40-minute validity window.

## Read other values

| Feed | Example interpretation | Application rule |
| --- | --- | --- |
| BTC/USD | A mantissa of 6500012345678 at scale 8 means 65000.12345678 USD per BTC | Keep integers for comparisons; round only for display |
| NYSE/MARKET_STATUS | A signed session enum, not a price | Require `open` for regular trading; missing data is not `closed` |
| DRAND/QUICKNET | A beacon round and 32 randomness bytes | Choose the target beacon before accepting entries; do not let a caller pick a favorable past round |

A quorum authenticates the operators' statement, not the truth of every upstream source. For drand, operators check BLS, not the Aztec consumer. See [feed schemas](../oracle/FEEDS.md).

## When there is no value

- **Demo:** check the [Explorer API](../website/frontend/API_INTEGRATION.md) and browser origin. A cached page is not evidence of live data.
- **Missing this slot:** an older result may still be fresh. Check the observation and expiry separately. For persistent gaps see [operator diagnostics](feed-architecture.md).
- **Feed not listed:** use **Propose a Feed**. Include units, quote direction, sources and required cadence. [Submitting a proposal](feed-proposals.md) does not register a feed.
