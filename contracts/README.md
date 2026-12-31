# Noir and Aztec

The two packages use different compilers. Run these commands from the
repository root, not from a shared Nargo workspace.

| Package | Responsibility | Toolchain |
| --- | --- | --- |
| [vdi_verifier](vdi_verifier/README.md) | Stateless header, commitment and quorum checks | Standalone Nargo 1.0.0 |
| [vdi_consumer](vdi_consumer/README.md) | Private decoding, shared reads, time and rollback checks | Aztec 6.2.0 |

```bash
(cd contracts/vdi_verifier && nargo test)
(cd contracts/vdi_consumer && aztec-nargo test && aztec compile)
aztec codegen contracts/vdi_consumer/target/vdi_consumer-VdiConsumer.json -o contracts/vdi_consumer/target/bindings
```

Use the generated binding with the [TypeScript SDK](../client/typescript/README.md).
The consumer depends on the verifier by local path. Recompile and regenerate
bindings after changing the ABI. Do not commit build artifacts or the
codegen cache. See [integration testing](../docs/testing.md) and
[release limitations](../docs/SECURITY.md).
