# Project status

VDI 0.3.0 uses Attestation V2 for Aztec applications. The version of a software package, the version of a signed statement and the availability of a hosted service are separate facts.

## Implemented in the repository

- V2 typed prices, exchange sessions and drand beacons.
- Five-operator configuration with three signatures per consumer certificate, durable signing decisions and rotating proposers.
- Explorer history, TypeScript preparation, standalone Noir verification and a shared Aztec consumer.

The [test record](../testing.md) distinguishes local execution from proof generation. Neither demonstrates acceptance by a public network.

## Deployment boundaries

Local Compose runs five processes with a one-minute slot. The [Altare profile](../../oracle/ALTARE.ru.md) uses a 15-minute slot on one host. Five keys on the same machine do not provide five independent failure domains. Check the actual deployment before choosing freshness limits or trusting keys.

## Proposed or not established

Automatic replacement of a failed proposer within a slot is a [design proposal](../leader-failover-v1.md). A planned catalog entry is not a signed feed. A reserved signature suite is not an enabled verifier. Public testnet acceptance is not implied by the V2 specification.

For release checks see [migration and testnet](../migration.md). To contribute, [propose a feed](../feed-proposals.md) or read the [contribution guide](../../CONTRIBUTING.md).
