# Contributing to VDI

Use the [data flow table](docs/feed-architecture.md) to locate
the code for each stage. The [test guide](docs/testing.md) lists commands
and tool versions for each package.

## Before opening a pull request

1. Reproduce the behavior with a focused test. For providers, use local HTTP
   fixtures rather than credentials or live market prices in unit tests.
2. Keep the [V2 wire contract](spec/attestation-v2.md) stable. If a vector fails,
   compare the encoded bytes before changing the fixture. Document
   incompatible changes as a new protocol version or suite.
3. Format changed Go files with `gofmt`. Use standalone Nargo for the verifier
   and Aztec's Nargo for the contract. Keep lockfiles in sync with dependencies.
4. Run the affected checks and update the nearest guide. For SDK/contract ABI
   changes, check constructor order, argument lengths, private return values
   and replay behavior together in the local E2E.
5. Explain the change, test commands, limitations and any required migration
   or redeployment. Include no private keys, provider responses with tokens,
   database dumps or generated build directories.

For security issues use [private reporting](docs/SECURITY.md), not a public
issue. The [leader failover proposal](docs/leader-failover-v1.md) describes
future work, not behavior that applications can rely on today.
