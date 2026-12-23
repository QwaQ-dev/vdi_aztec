# Security policy

VDI is experimental and has not been audited. Do not use it in production.

## Reporting a vulnerability

Please do not open a public issue. Use GitHub's private vulnerability reporting (Security tab than Report a vulnerability) or message @q_qwaq on X.

## Scope

Attestation encoding and signing (`oracle/`), Noir verification (`contracts/vdi_verifier`), the reference consumer and the TypeScript SDK.

## Known limitations

- The quorum consumer trusts a fixed 3-of-5 operator set, which is not Byzantine fault tolerant. The legacy `vdi_consumer` trusts a single operator key. No key rotation.
- The development operator key used in local tests is a public Aztec sandbox key. Never deploy a contract configured with it to a shared network.
- The Go reference signer is not constant-time.