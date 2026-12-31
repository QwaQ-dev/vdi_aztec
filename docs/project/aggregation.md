# How a price is formed

VDI makes two different decisions: which quotes an operator accepts and which proposed statement the operators agree to sign.

## Inside one operator

The [feed configuration](../../oracle/feeds.yaml) specifies the provider symbols, scale, minimum source count and deviation policy. Numeric collection groups provider requests. The aggregator filters quotes and the numeric handler calculates the median from accepted decimal strings at the configured precision.

For example, suppose the accepted quotes are 99.90, 100.00 and 100.30. The median is 100.00. If only 99.90 and 100.30 remain and two sources suffice, the midpoint is 100.10. If the minimum is three, there is no answer. Missing quotes are not zeros.

## Across operators

The proposer sends a specific value. A peer checks it against its own observation and the feed's agreement tolerance. The peer signs the proposed header if it accepts it. The proposer does not take a second median of five signed prices.

The number of contributing sources and the number of operator signatures measure different things. Operators can share providers or quota limits. Even three valid signatures cannot remove a common upstream error.

## Other feed types

A market session is an enum, not an average. For drand, operators select a scheduled beacon and check its chain and signature. See [schemas](../../oracle/FEEDS.md), [provider configuration](../../oracle/PROVIDERS.md) and the [numeric implementation](../../oracle/internal/typedfeeds/registry.go).
