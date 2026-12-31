# Why VDI?

An HTTP response can tell a browser what a server reported. It cannot, by itself, tell a contract which operators agreed, whether the bytes changed in transit, or whether the quote is still usable.

## From a claim to a checkable statement

Suppose Alice and Bob both submit “BTC is worth 65,000”. The numbers look identical. Alice has a current BTC/USD certificate. Bob has yesterday's certificate, or a quote in a different currency. Comparing only the number misses both differences.

VDI binds the feed, schema, value, network, operator set and time window to a signed header. The consumer compares those fields with its own policy. A correct signature for another network does not make that statement suitable here.

## Why bring the data with the call?

A contract does not need to make a live HTTP request during private execution. Operators can publish a certificate before they know who will use it. A wallet can retrieve the bytes from Explorer or the proposing operator. Changing the delivery service does not require changing the trusted keys.

The trade-off is that the caller must obtain a usable certificate and get the transaction included in time. An endpoint can withhold a newer answer. Passing the freshness check does not prove that no newer answer exists elsewhere.

## When VDI is not enough

A dashboard may only need a read-only HTTP response. A settlement contract needs verification and application-specific limits. A confidential data source needs protection before publication: VDI does not turn a public price feed into encrypted data. See [trust assumptions](trust.md) and [application examples](applications.md).
