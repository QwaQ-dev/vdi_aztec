# Architecture

VDI separates the service that makes a statement from the service that delivers it and the contract that acts on it.

```text
Price APIs      Exchange sessions      drand
    │                   │                │
    └───────────┬───────┴────────────────┘
                ▼
      Five operator processes
      Proposer collects 3 signatures
                │
         V2 certificate + CBOR
           ┌────┴─────┐
           ▼          ▼
       Explorer    Operator API
           └────┬─────┘
                ▼
         Wallet + SDK
                ▼
     Aztec private verification
                │
     Public time and round checks
```

## Publishing a round

Each operator runs its own data collection. The scheduled proposer builds one header. Peers compare the proposal with their own observations before signing that same header. The proposer stores a completed certificate. Peers need not store a copy of it.

## Delivering a round

Explorer polls across operators, checks certificates and indexes history. This is why one operator can answer 404 while Explorer has the requested round. The SDK prepares the original bytes for the contract. Neither Explorer nor the SDK has the authority to add a signer.

## Using a round

One deployed address serves the [compiled registry](registry.md). The private call looks up the expected feed ID, checks its schema hash and aggregation ID against the signed header, verifies the certificate and decodes the committed bytes. The public check uses the slot selected by that lookup, not an index supplied by the caller. It checks block time and the last round for that feed. If that check fails, the transaction reverts, including the application action that depended on it.

| State | Owner | Why it matters |
| --- | --- | --- |
| Signing decisions | Each operator | Prevent a second vote for a conflicting header |
| Indexed history | Explorer | Find certificates across rotating proposers |
| Accepted round and digest per feed | Aztec consumer | Reject rollback and conflicting reuse |
| Balances, claims and permissions | Application | Decide what a valid observation authorizes |

For source files and package boundaries see the [implementation map](../feed-architecture.md).
