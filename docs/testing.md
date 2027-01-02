# Testing VDI

Run from the repository root. Install only the tools needed for the layer
you are changing. [CI](../.github/workflows/ci.yml) runs Go build/vet/race,
SDK type checking and tests, and standalone Noir verifier tests.

| Component | Toolchain | Command |
| --- | --- | --- |
| Go services | Go 1.27.5, CGO and a C compiler for race tests | `(cd oracle && go build ./... && go vet ./... && go test -race ./...)` |
| SDK | Node >=24.15, npm | `(cd client/aztec-sdk && npm ci && npm run typecheck && npm test && npm run build)` |
| Explorer UI and docs | Node ≥24.15, npm, Firefox | `(cd website/frontend && npm ci && npm test && npm run build && node e2e/docs.mjs)` |
| Verifier | Nargo 1.0.0 | `(cd contracts/aztec/vdi_verifier && nargo test)` |
| Consumer | Aztec 6.2.0 | `(cd contracts/aztec/vdi_consumer && aztec compile && aztec test)` |
| Cross-check | Go and both Noir toolchains | `bash scripts/test-v2-crosscheck.sh` |

The cross-check runs two Go packages and both Noir suites; run the SDK tests
separately. The [shared vectors](../spec/v2-vectors.json) are the reference
for wire bytes. The SDK checks commitments and transport, not Schnorr
verification.

## Multi-feed regression tests

From the consumer workspace run `aztec test` (the Aztec test environment is required).
Signed local fixtures exercise BTC/USD round 42 and ETH/USD round 41 on the same
address. A separate negative test requests ETH with a valid BTC certificate.
The fixtures use public test keys and intentionally broad test timestamps, not a deployment policy.
Run `(cd oracle && go test ./cmd/gen-consumer-feeds)` to check the generated
Noir and SDK registries against the operator schemas.

## Local end-to-end test

Use the [local five-operator setup](../oracle/typed-v2-runtime.md) with its
existing public registry in `quorum/operator_set.json`. Wait for certificates
to reach Explorer. The runner uses the existing Docker services on loopback
(18081-18085 and 8080); it does not generate keys, restart operators or clear
their databases. Requirements: Linux, Go, Node >=24.15, npm, Firefox, curl,
setsid and the Aztec 6.2.0 CLI installed via aztec-up. Leave ports 14173,
18090, 8880 and 8545 free.

```bash
npm ci --prefix client/aztec-sdk
npm ci --prefix website/frontend
./scripts/test-e2e.sh
```

The [runner](../scripts/test-e2e.sh) builds the SDK and UI, runs their tests,
opens the production frontend against the live Explorer in [headless
Firefox](../website/frontend/e2e/explorer.mjs), compiles VdiConsumer and starts
a fresh local Aztec network. It stops only its own network on exit.

The [chain test](../client/aztec-sdk/tests/e2e/live.mjs) checks all five feed
registries and compares Explorer's latest attestation per enabled feed with
the same round on the operators. The elected leader may be the only node
serving the full certificate. The test derives the set commitment from the
local registry, not the HTTP response. It deploys one contract for all profiles, checks independent cursors and same-schema substitution,
checks private results against SDK previews, submits local transactions and
checks the stored round. Two accounts submit the same certificate for each
profile. The BTC/USD test also repeats the first account's transaction and
checks that an older certificate fails. Modified values and signatures must
fail before any state change.
The local network uses test accounts. Wallet proving is off by default.
Set `VDI_PROVE=1` to generate ClientIVC proofs and check each transaction
with BBCircuitVerifier before submission. The local node alone is not proof
of verification. No external chain or production wallet is used.
For Altare on port 8080 run `VDI_ALTARE=1 VDI_PROVE=1 bash scripts/test-e2e.sh`
after two consecutive BTC/USD rounds. Override `VDI_ALTARE_DIR` only with a
trusted local directory containing the pinned registry and network descriptor.

For Go and Noir unit tests independent of live providers, run
`bash scripts/test-v2-crosscheck.sh`.

### Historical single-feed verification record (2026-12-31, Aztec 6.2.0)

Altare round 1998580: SDK cross-checked 25 feeds. The proving run generated
and independently verified 13 ClientIVC proofs before local submission.
BTC/USD, DRAND/MAINNET, DRAND/QUICKNET and LSE/MARKET_STATUS passed private
decoding, public cursor and reuse checks. The BTC rollback and modified
value/signature cases were rejected. This does not establish public testnet
acceptance. A clean build still produced 24 Brillig diagnostics across four
distinct aztec-nr locations (storage, get_contract_instance, nullifier utils
and private_context). Successful proof checks do not resolve those diagnostics.

### Capsule-only VDI 0.3.0

The live suite requires an Aztec local network on port 18090. Set
`VDI_EXPLORER_API` to override the default http://127.0.0.1:8080/api.
`VDI_FIRST_ROUND=1` skips the historical BTC lookup only when the previous
round does not exist. The default suite checks direct reads and reuse.
`VDI_PAIR_ONLY=1` focuses on simulating each feed and submitting the
two-capsule dApp call instead of submitting individual reads. Use
`VDI_PROVE=1` for independent ClientIVC verification. Start with a fresh
local L1: a previously accelerated clock can make valid certificates expire.
