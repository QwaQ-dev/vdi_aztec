# Threat model and trust assumptions

The consumer checks that three configured keys endorsed a particular statement. It does not prove an objective market price, honest operation of each machine or uninterrupted service.

| Scenario | What VDI checks | What remains |
| --- | --- | --- |
| A server edits the price | The value must match its signed commitment | A server can refuse to serve data |
| A borrower submits ETH for a BTC loan | The certificate must match the requested feed ID and its registered schema | The lending contract must choose BTC/USD, not let the borrower choose the ID |
| A caller uses another network's quote | The header must match the pinned network and feed | The deployer must choose the right policy |
| A client presents an old certificate | Time limits and the accepted cursor apply | A newer unseen certificate may exist |
| Several operators use one faulty source | Operators apply source and peer checks | Shared errors may pass agreement |
| A caller repeats a payout | The consumer permits a current round to be reused | The application must prevent duplicate payment |

## What three of five means

Three cooperating signing keys can endorse a false statement. Also, two groups of three out of five can overlap in only one signer. If that signer equivocates, a threshold alone does not guarantee a unique certificate. Durable voting locks, proposer checks and conflict handling matter. Do not interpret the threshold as a guarantee against every two-node failure.

## Choose the trust policy before fetching

Obtain the network descriptor, ordered public keys, commitment, schema, aggregation and time limits independently. A server that can supply both a statement and the definition of who is trusted could substitute its own policy. Keep application limits separate from data transport.

Read [operator sets](operators.md), [freshness and replay](freshness.md) and [security guidance](../SECURITY.md).
