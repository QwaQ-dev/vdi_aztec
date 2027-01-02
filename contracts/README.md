# VDI contracts

## EVM pilot

The [EVM verifier](evm/README.md) uses separate test keys and local chains with Fuji and Arbitrum Sepolia IDs. It is not connected to live operators.

```bash
(cd contracts/evm && npm ci && npm test)
```

## Noir and Aztec

The two packages use different compilers. Run these commands from the
repository root, not from a shared Nargo workspace.

| Package | Responsibility | Toolchain |
| --- | --- | --- |
| [vdi_verifier](aztec/vdi_verifier/README.md) | Stateless header, commitment and quorum checks | Standalone Nargo 1.0.0 |
| [vdi_consumer](aztec/vdi_consumer/README.md) | Private decoding, shared reads, time and rollback checks | Aztec 6.2.0 |

```bash
(cd contracts/aztec/vdi_verifier && nargo test)
(cd contracts/aztec/vdi_consumer && aztec compile && aztec test)
aztec codegen contracts/aztec/vdi_consumer/target/vdi_consumer_contract-VdiConsumer.json -o contracts/aztec/vdi_consumer/target/bindings
```

Use the generated binding with the [TypeScript SDK](../client/aztec-sdk/README.md).
The consumer is an Aztec workspace scaffolded with `aztec new vdi_consumer`.
Do not run that creation command again to build an existing checkout.
The [contract crate](aztec/vdi_consumer/vdi_consumer_contract/src/main.nr) depends
on the verifier by local path. The [test crate](aztec/vdi_consumer/vdi_consumer_test/src/lib.nr)
deploys one instance in Aztec’s test environment and exercises two feeds.
Check the [registry](../docs/project/registry.md) before deploying. Recompile and regenerate
bindings after changing the ABI. Do not commit build artifacts or the
codegen cache. See [integration testing](../docs/testing.md) and
[release limitations](../docs/SECURITY.md).
