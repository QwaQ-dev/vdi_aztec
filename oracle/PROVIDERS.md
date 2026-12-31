# Data providers

Configure keys in a private environment based on [.env.example](.env.example).
The [feed list](feeds.yaml) maps each ID to provider-specific symbols.
A provider returns observations; it does not choose the quorum or sign data.

## Credentials and quotas

| Adapter | Configuration |
| --- | --- |
| coingecko, coinmarketcap | COINGECKO_API_KEY, COINMARKETCAP_API_KEY respectively |
| bybit | Public market data; use the exchange symbol, e.g. BTCUSDT |
| finnhub | FINNHUB_API_KEY; FX rates require the appropriate account entitlement |
| twelve-data | TWELVE_DATA_API_KEY and quota settings below |
| http-json | VDI_HTTPJSON_URL and VDI_HTTPJSON_PATH; see [adapter](internal/providers/httpjson.go) |

[Key selection](internal/providers/api_keys.go) is strict for Finnhub and
Twelve Data. When VDI_PROVIDER_KEY_SLOT is 2, Finnhub reads
`2_FINNHUB_API_KEY`. Twelve Data uses `TWELVE_DATA_API_KEY_1` through `TWELVE_DATA_API_KEY_5`.
TWELVE_DATA_KEY_SLOT takes precedence over that
shared slot for Twelve Data. Only an unset slot uses an unnumbered key.
A missing numbered credential does not silently select another one.

In the local stack, nodes 1 and 4 share Finnhub slot 1. Nodes 2 and 5
share slot 2. Node 3 uses slot 3. Each node uses its own number for
Twelve Data. Nodes that share a key also share its quota.
For separate hosts, give each operator only its own credentials.

| Twelve Data setting | Local Compose default |
| --- | --- |
| TWELVE_DATA_CREDITS_PER_MINUTE | 8 |
| TWELVE_DATA_CREDITS_PER_DAY | 800 |
| TWELVE_DATA_REFRESH | 15m |
| TWELVE_DATA_USAGE_FILE | /data/twelvedata-usage.json per operator |

A batch saves HTTP requests, not symbol credits. Eight symbols every
15 minutes cost approximately 768 credits per day per key before retries.
Use limits appropriate to the account. The adapter retains scheduling state
but does not return an old cached price as a fresh observation. A quota
gap may mean no certificate. Do not relax source-age checks to hide gaps.

## Implement an adapter

1. Implement [Provider](internal/providers/provider.go) in the providers
   package. Register a unique name in init and declare required environment
   names. Keep endpoint and symbol translation inside the adapter.
2. Honor cancellation, bound response sizes and handle rate limits. Return
   quotes keyed by the exact requested symbols. Preserve valid partial
   results when another symbol fails.
3. Preserve decimal text and source timestamps. If the upstream has no
   timestamp, document the use of retrieval time. Do not treat a previous
   close as a current quote.
4. Test malformed data, partial success, missing credentials, cancellation
   and quotas with fixtures. Run `go test ./internal/providers ./internal/aggregator`
   from this directory, then [register a feed](FEEDS.md).

For diagnosis use VDI_LOG_LEVEL=debug temporarily. Compare returned symbols,
timestamps, quota errors and aggregation rejections. Redact logs before
sharing. Market sessions and drand use [typed handlers](internal/typedfeeds/)
rather than numeric adapters.
