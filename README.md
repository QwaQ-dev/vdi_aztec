# VDI - Verifiable Data Infrastructure for Aztec

VDI (Verifiable Data Infrastructure) is an experimental infrastructure layer for delivering authenticated off-chain data into Aztec smart-contract execution. It lets an application consume a structured attestation—such as a market-price observation—without treating an API response or client-side resolver as trusted.

The project combines a Go oracle/operator implementation, a versioned cryptographic attestation format, Noir verification, an Aztec consumer contract, and a TypeScript SDK.

> **Project status:** experimental and unaudited. The single-operator path is implemented. **The 3-of-5 operator quorum is working** off-chain (nodes, API, Explorer, Go client) and has a Noir verifier; it is not yet wired into an Aztec consumer. The reference Aztec consumer and TypeScript SDK documented here are currently single-signer.

## Why VDI?

An Aztec contract cannot directly make an HTTP request to an external data provider. An application may nevertheless need information from outside the chain: prices, exchange rates, financial indicators, or the result of a Web2 API request.

VDI inserts a verifiable attestation layer between external sources and the contract:

- An operator collects and validates off-chain observations.
- The operator constructs a canonical, versioned payload.
- The payload is hashed and signed.
- A client retrieves the attestation and delivers it to the contract.
- Noir verifies the payload and signature inside the contract's execution flow.
- The contract applies its own feed, freshness, and round constraints before using the value.

A signature establishes which key signed a payload. It does **not** prove that an upstream source is honest, that a price is economically correct, or that multiple sources are independent.

## Architecture

### Single-signer consumer flow

```text
External data providers
        |
        v
Go Oracle
  - collect observations
  - normalize and aggregate
  - validate source data
  - build canonical payload
  - sign attestation
        |
        v
VDI HTTP API
        |
        v
TypeScript SDK / application
  - fetch attestation
  - decode and preflight-check
  - build PXE capsule
        |
        v
Aztec PXE capsule
        |
        v
Aztec private consumer contract
        |
        v
Noir verifier
  - payload/domain checks
  - Poseidon2 digest
  - Grumpkin Schnorr signature
  - feed / decimals / operator-set checks
        |
        v
Private application logic
        |
        +---- public self-call records freshness / round progression
```

The API, TypeScript client, and capsule are untrusted inputs. The security-critical signature and payload checks are performed by Noir in the contract.

### Main repository components

| Path | Responsibility |
|---|---|
| `oracle/` | Go oracle, provider adapters, aggregation, attestation signing, REST API, operator/quorum node, Go client |
| `spec/` | Attestation protocol specification and shared test vectors |
| `contracts/vdi_verifier/` | Reusable Noir payload and signature verifier, including the 3-of-5 quorum verifier |
| `contracts/vdi_consumer/` | Reference Aztec consumer contract for the single-signer capsule flow |
| `website/` and `oracle/cmd/backend/` | VDI Explorer: web UI and the backend that verifies quorum certificates |
| `client/typescript/` | TypeScript SDK for the single-signer API and capsule integration |
| `QUORUM.md` | Current 3-of-5 quorum protocol notes and local run instructions |
| `docker-compose.yml` | Single-operator API/reporter deployment |
| `docker-compose.quorum.yml` | Five local operator containers for quorum development/testing |
| `quorum-init.sh` | Local quorum configuration/bootstrap helper |

`VDI-Agent` is a separate content/research/brand workspace supplied alongside the source repository. It is not a runtime dependency of the Go, Noir, or TypeScript components and is not required to build or run VDI.

## Attestation protocol v1

The normative protocol description is [`spec/attestation-v1.md`](spec/attestation-v1.md). The shared test vectors in [`spec/vectors.json`](spec/vectors.json) are used to keep Go and Noir implementations aligned.

### Payload

An attestation is not just a number. It is a fixed-width, canonical **107-byte** binary payload containing:

| Field | Type | Meaning |
|---|---|---|
| `version` | `u8` | Protocol version (`1`) |
| `feed_id` | BN254 `Field` | Identifier derived from the exact feed name |
| `value` | `u128` | Fixed-point value (`price × 10^decimals`) |
| `decimals` | `u8` | Fixed-point precision |
| `observed_at` | `u64` | Time of the underlying observation (Unix seconds) |
| `issued_at` | `u64` | Time the attestation was issued |
| `valid_until` | `u64` | Expiration time |
| `round_id` | `u64` | Round identifier |
| `source_count` | `u8` | Number of accepted sources |
| `spread_bps` | `u32` | Aggregation spread in basis points |
| `operator_set_id` | `u32` | Identifier of the trusted operator set |

The payload begins with a 16-byte domain marker (`VDI-ATTEST-V1` plus zero padding). Integers are fixed-width, big-endian, and have no padding or length prefixes.

### Digest and signature

```text
107-byte canonical payload
        |
        v
split into four 31-byte chunks (Pack31)
        |
        v
Poseidon2 hash over BN254
        |
        v
Schnorr signature over Grumpkin
```

The signature is over the digest of the canonical binary payload—not over a JSON string. The reference scheme follows `noir-lang/poseidon` v0.4.0 and `noir-lang/schnorr` v0.4.0. See the protocol specification for the exact domain separator, field ordering, encoding, and signature equations.

### Feed IDs and fixed-point values

Feed names are exact and case-sensitive. The configured names include values such as `BTC/USD` and `ETH/USD`; the API accepts hyphenated URL forms such as `BTC-USD`. Values are encoded as unsigned fixed-point integers using the feed's configured decimals.

Do not independently recreate payload bytes or hashes in an application. Use the protocol implementation and shared test vectors.

## Go Oracle

The Go implementation is under `oracle/`.

### Responsibilities

- Data-provider adapters (currently including CoinGecko, CoinMarketCap, and Bybit).
- Collection and aggregation of observations.
- Feed configuration and validation.
- Canonical payload construction.
- Grumpkin Schnorr signing and attestation handling.
- SQLite-backed persistence.
- HTTP API for feeds and attestations.
- Multi-operator node, quorum protocol, and a Go client that can verify quorum certificates.

The current feed configuration is defined in `oracle/internal/config/feeds.go`. The exact providers and feed set can change with configuration and implementation.

### Toolchain

Pinned versions in `versions.md`:

| Tool | Version |
|---|---|
| Aztec | `v6.0.0` |
| Go | `v1.27.5` |
| Node.js | `v24.15.0` |

The Go module is `github.com/QwaQ-dev/vdi_aztec`.

### Run the Go tests

```bash
cd oracle
go test ./...
```

### Run the local simulated quorum devnet

The devnet runs five operator instances in one process with separate keys and local databases, and uses simulated observations (no external provider API keys required):

```bash
cd oracle
go run ./cmd/vdi-devnet -tick 5s
```

Test availability behaviour:

```bash
# Two operators are unavailable; a 3-of-5 certificate can still be formed.
go run ./cmd/vdi-devnet -tick 5s -down 2,3

# Three operators are unavailable; quorum cannot be reached.
go run ./cmd/vdi-devnet -tick 5s -down 2,3,4
```

The command prints local endpoints. For the default base port, an example query is:

```bash
curl http://localhost:18081/v1/attestations/BTC/USD/latest
curl http://localhost:18081/v1/status
```

### Run a single operator node

`vdi-node` runs one operator instance. Every operator must have its own signing key, database, identity, and endpoint.

```bash
cd oracle

go run ./cmd/genkey
# Store the private key securely as VDI_OPERATOR_SK.
# Register the corresponding public key in the operator-set file.

VDI_OPERATOR_SK=0x... go run ./cmd/vdi-node \
  -id 1 \
  -set operator_set.json \
  -listen :8081 \
  -public :8080 \
  -db node1.db \
  -tick 5m \
  -ttl 20m
```

The exact flags and defaults are defined in `oracle/cmd/vdi-node/main.go`. Never share an operator database or private key between nodes. Do not commit `.env` files, private keys, or production operator configuration to source control.

### Docker

Single-operator reporter/API deployment:

```bash
# Configure oracle/.env with the required provider settings first.
docker compose up --build
```

The API is exposed on port `1234` by the supplied compose file:

```bash
curl http://localhost:1234/health
curl http://localhost:1234/v1/feeds
```

Local five-container quorum setup (development/testing only):

```bash
./quorum-init.sh
docker compose -f docker-compose.quorum.yml up --build -d
```

The compose file maps public node APIs to localhost ports `18081` through `18085`. Running all five containers on one host is useful for integration testing but does not provide independent infrastructure or operator administration.

## HTTP API

### Single-operator API

The Go API exposes:

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/health` | Health check |
| `GET` | `/v1/feeds` | List configured feeds |
| `GET` | `/v1/feeds/{feed}` | Feed metadata / current snapshot |
| `GET` | `/v1/attestations/{feed}/latest` | Latest signed attestation |
| `GET` | `/v1/attestations/{feed}/{round}` | Attestation for a specific round |

### Quorum node public API

The quorum node exposes the feed and attestation routes plus:

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/operator-set` | Operator-set metadata |
| `GET` | `/v1/status` | Node and quorum status |

The quorum API response may include a `signatures` array and legacy single-signature fields for compatibility. A consumer must verify the actual signatures against an operator set obtained from a source it trusts. Informational fields such as `threshold` or `collected` are not proof of quorum.

Refer to `oracle/internal/api/server.go` and `oracle/internal/node/publicapi.go` for the implemented routes and response structures.

## Noir verifier and Aztec consumer

The contract code is under `contracts/`.

- `vdi_verifier` is a reusable Noir library. It validates the canonical payload and Grumpkin Schnorr signature for the single-signer path. It also contains a quorum verifier for three distinct signers from a fixed five-key set.
- `vdi_consumer` is the reference Aztec consumer. It currently uses the single-signer verifier and a 111-Field capsule.

The single-signer capsule is scoped to the consumer contract and caller. It contains the 107 payload bytes (one byte per Field) followed by four 128-bit limbs representing the Schnorr signature scalars. The contract loads the capsule and verifies its contents; capsule data is not trusted merely because it was supplied by the client.

See [`contracts/README.md`](contracts/README.md) for the contract-level documentation.

### Build and test

Run the commands from the relevant package directories using the pinned Aztec/Noir toolchain:

```bash
cd contracts/vdi_verifier
nargo test

cd ../vdi_consumer
aztec compile
aztec test
```

Depending on the installed Aztec CLI version and workspace layout, use the repository's Aztec tooling to compile/test the consumer package. The verifier library's Noir tests cover protocol vectors and negative verification cases.

## TypeScript SDK

The SDK lives in `client/typescript/`. Its package metadata currently names the package `@vdi_aztec/sdk` at version `0.1.0`.

It provides:

- `VDIClient` for the HTTP API.
- Payload decoding and client-side preflight checks.
- Attestation types and stable `VDIError` codes.
- Helpers to serialize the single-signer attestation into the 111-Field capsule.
- Helpers to construct the reference consumer interaction.

The SDK's checks are convenience checks, not a replacement for Noir verification. In particular, `checkAttestation` does not verify the Poseidon2 digest or Schnorr signature.

See [`client/typescript/README.md`](client/typescript/README.md).

### Build and test

```bash
cd client/typescript
npm install
npm run typecheck
npm test
npm run build
```

Other scripts:

```bash
npm run codegen   # refresh generated bindings after recompiling the consumer
npm run test:e2e  # requires a local Aztec network and VDI API
npm run demo      # requires the local Aztec environment and API
npm run profile   # inspect gate counts for the reference flow
```

## Quorum: current implementation and boundaries

**Status: working.** The 3-of-5 operator quorum is working off-chain (nodes, certificates, API, Explorer, Go client).

The current off-chain quorum implementation uses five operators and a threshold of three. Operators independently collect observations, exchange signed reports, and sign the same canonical attestation payload. A certificate is assembled when at least three distinct operator signatures are available.

The Noir verifier library contains a corresponding 3-of-5 verification function. The current Aztec consumer and TypeScript SDK, however, still implement the single-signer capsule path. The quorum verifier has not yet been wired into a quorum consumer contract and SDK flow.

Important limitations:

- 3-of-5 can tolerate up to two unavailable operators while still reaching a quorum, assuming the remaining operators participate.
- It is **not** a Byzantine-fault-tolerant guarantee: the current 3-of-5 safety model can be broken by one Byzantine operator that signs conflicting payloads for the same round.
- A quorum does not prove source truth or source independence.
- Five processes on one machine are not five independently operated infrastructure providers.
- Operator-set lifecycle, key rotation/revocation, and deployment procedures require further work.
- The supplied architecture draft discusses 4-of-5 as a possible stronger-safety direction. The current implementation and `QUORUM.md` use 3-of-5; changing the threshold on-chain requires a compatible verifier/circuit and consumer deployment.

For current implementation details, see [`QUORUM.md`](QUORUM.md). For the proposed distributed design and unresolved questions, see the separate architecture document supplied with the project.

## Security model and limitations

| Concern | Current mechanism | Limitation |
|---|---|---|
| Payload tampering | Canonical payload digest and Schnorr verification | Depends on correct implementation and trusted key configuration |
| Wrong feed / precision / operator set | Values are included in the signed payload and checked by the verifier/consumer | Application must configure expected values correctly |
| Expired / stale data | `valid_until` and configured `max_age` checks | Depends on clock/block-time assumptions and feed policy |
| Older round | Consumer tracks last accepted round per feed | The current rule permits reuse of the same round; it rejects a lower round |
| Capsule tampering | Contract verifies capsule contents | Capsule is transport, not a trust boundary |
| Operator compromise | Operator-set trust and quorum signatures | Current single-signer consumer trusts one operator key; 3-of-5 has the stated Byzantine limitation |
| Source manipulation | Provider validation, aggregation, operator observation checks | Signatures do not prove upstream data is true |
| Key management | Local operator keys and contract configuration | Automated rotation/revocation is not implemented |

Additional limitations:

- The reference Go signer is not documented as constant-time and is intended for the experimental implementation.
- The project has not undergone an independent security audit.
- The reference integration is not production-ready.
- Capsules are a private-execution delivery mechanism, not a general public-data transport.
- L1-to-L2 delivery and zkTLS integrations are future directions, not part of the current end-to-end reference flow.

## Development roadmap

The implementation work naturally separates into:

1. Keep the single-signer protocol and cross-language test vectors stable.
2. Harden and test the five-node quorum protocol and operator configuration.
3. Complete the quorum capsule specification and its Go/TypeScript/Noir golden vectors.
4. Integrate the quorum verifier into a dedicated Aztec consumer contract.
5. Add quorum-aware TypeScript SDK APIs and end-to-end tests.
6. Deploy independent operators and validate testnet behaviour, costs, and operational recovery.
7. Design operator-set lifecycle and key rotation.
8. Evaluate additional data sources and optional zkTLS/L1-to-L2 paths.

The supplied 3-of-5 testnet roadmap is a plan, not evidence that those milestones are complete. The separate distributed architecture draft proposes 4-of-5 as a candidate; the code currently implements 3-of-5.

## Repository hygiene

Before publishing or deploying:

- Keep `.env`, API credentials, operator private keys, local databases, and generated deployment secrets out of Git.
- Use distinct keys and databases for independent operators.
- Pin compatible Aztec, Noir, Barretenberg, Go, and Node versions.
- Regenerate contract bindings after contract changes and keep generated artifacts in sync.
- Run the Go, Noir, TypeScript, and end-to-end test suites in the intended toolchain.
- Treat all protocol changes as cross-language changes: update the specification, Go implementation, TypeScript representation, Noir implementation, and shared test vectors together.

## License

See [`LICENSE`](LICENSE).
