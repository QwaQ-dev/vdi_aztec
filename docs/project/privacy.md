# Private execution on Aztec

“Private” describes where the application performs its computation. It does not mean that the oracle price, every input or the fact of using a round is secret.

## Before execution

The wallet retrieves a certificate and the original artifacts. The SDK builds a caller-scoped PXE capsule for the private read. Attach the capsule to the interaction with .with({ capsules: [capsule] }); only the expected feed ID is a private argument. An HTTP service can observe requests, including the feed requested.

## Inside the private call

The consumer verifies membership, signatures, commitments and policy, then decodes the answer from the verified bytes. A calling application can use that private return value in the same transaction. For example, it can compare a private balance with a price without writing the balance to public storage.

## At the public boundary

The consumer enqueues a self-only public check. It enforces block time and the selected feed’s shared round cursor. A failed check reverts the transaction even if private simulation succeeded.

| Visible or linkable | Not written publicly by the consumer |
| --- | --- |
| Feed slot, round, signed digest and observation, issue and expiry times | Decoded value as a separate public storage entry |
| Matching Explorer record when the digest is known | The calling application's private balance or business inputs |

An application can still reveal information through its own events, public writes or branching behavior. Review those separately. See the [consumer ABI](../../contracts/aztec/vdi_consumer/README.md) and [integration walkthrough](../integration.md).
