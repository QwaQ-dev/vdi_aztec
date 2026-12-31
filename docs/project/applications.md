# Application examples

These are design examples, not deployed VDI products. In each case the application makes a decision after verification.

## Collateral check

A user deposits 0.25 BTC. At an illustrative 60,000 USD per BTC, the collateral is worth 15,000 USD. A 150% collateral requirement allows at most 10,000 USD in debt.

With BTC amounts in satoshis and both price and debt in USD scaled by 10⁸, compare **2 × satoshis × price ≥ 3 × debt × 10⁸**. Use checked arithmetic wide enough for intermediate products. Rounding a displayed price before the check can change the result at the boundary.

The application must establish ownership of the collateral and define how to handle outages. VDI only supplies the price. [Prepare BTC/USD](../integration.md).

## Trading session gate

A trading application can require NYSE/MARKET_STATUS to equal `open`. A verified `halted` result means reject the order. A timeout means the application cannot establish the session state. Keep those outcomes distinct so users know whether to wait or investigate.

If the trade also requires a price, verify both feeds separately and bound the difference between their observation times. Equal VDI round numbers alone do not prove simultaneous measurements.

## Public draw

Close entries before a predetermined future drand beacon. Record the chain, target beacon round and participant list before the result is known. Verify the returned beacon round as well as the VDI certificate. Record settlement once in application state.

A caller must not be free to choose among past beacons. Define a timeout policy in advance. Operators verify the upstream BLS signature; the current Aztec consumer does not independently verify BLS. See [feed profiles](../../oracle/FEEDS.md).
