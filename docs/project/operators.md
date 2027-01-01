# Operators and operator sets

A network is more than a list of HTTP addresses. An operator's URL tells you where to ask for data. Its public key tells the verifier whose signature to check.

## Identities and positions

A trusted operator set defines an ID, ordered public keys, threshold and allowed signature suites. The consumer pins a commitment to the expected set. A certificate refers to positions in the key list sorted by operator ID. The first position is zero, even if the first operator ID is one.

Changing a host URL does not itself change the signing key. Replacing a key changes the trusted configuration. Check the [registry commitment](../QUORUM.md) and coordinate a new consumer deployment before switching applications.

## Who proposes?

For each feed and slot the network chooses one proposer deterministically. Other members validate the proposal against local observations. The proposer collects signatures and publishes the certificate. A node can participate without serving the completed result.

Having three reachable nodes is necessary but not sufficient: the elected proposer must be available and enough members must agree. There is no automatic replacement proposer within that slot.

## What independence means

Five local processes help test message flow. They do not protect against loss of the host, shared credentials or common upstream outages. Evaluate who controls the keys, provider accounts, machines and backups. See [trust assumptions](trust.md) and [monitoring](monitoring.md).
