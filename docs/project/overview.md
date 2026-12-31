# What is VDI?

Verifiable Data Infrastructure (VDI) is an oracle for Aztec. It lets a smart contract use a fact from outside the blockchain, such as a market price, without taking the caller's word for it.

Imagine a lending application. A borrower wants to show that their collateral is worth enough to cover a loan. The application needs two inputs: a market price that many people can use, and a balance that belongs to one person. VDI supplies the price. The application can check the balance against that price in a private call.

## One address, many feeds

[One consumer](multi-feed.md) handles 20 prices, three exchange sessions and two drand beacons. The caller selects one feed per call. The contract looks up that feed’s schema, verifies the signed bytes and decodes the answer. Reading BTC/USD does not advance the ETH/USD round. See the [list of supported feeds](registry.md).

## One quote, many readers

Operators collect observations and sign a statement about a particular feed and time. The caller brings that statement to Aztec. The contract verifies it against keys and rules selected when the contract was deployed. A second borrower can use the same statement while it is current and fresh. Neither borrower needs an operator to sign a personal request.

## What can an application ask?

| Question | Feed example | What the application receives |
| --- | --- | --- |
| How many dollars is one BTC worth? | BTC/USD | An unsigned integer with a fixed decimal scale |
| Is the regular trading session open? | NYSE/MARKET_STATUS | A session state, including an explicit unknown state |
| What did a randomness beacon publish? | DRAND/QUICKNET | The beacon round and 32 bytes of randomness |

The data itself can be public. What can remain private is how the application uses it. A public digest can still identify the quote. See [private execution](privacy.md).

## Where to begin

- **Exploring:** [Follow a quote through Explorer](../explorer.md). No wallet required.
- **Evaluating the design:** read [Why VDI?](why.md), [core concepts](concepts.md) and [architecture](architecture.md).
- **Building:** [try a frozen example](../offline.md), then [connect an Aztec application](../integration.md).
- **Operating:** learn [how the network reaches quorum](../QUORUM.md) before [running a node](../../oracle/typed-v2-runtime.md).

See [project status](status.md).
