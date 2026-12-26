# VDI - Verifiable Data Infrastructure for Aztec

[![npm version](https://img.shields.io/npm/v/%40vdi_aztec%2Fsdk?label=npm)](https://www.npmjs.com/package/%40vdi_aztec/sdk)

VDI (Verifiable Data Infrastructure) is an experimental infrastructure layer for delivering authenticated off-chain data into Aztec smart-contract execution. It lets an application consume a structured attestation- such as a market-price observation- without treating an API response or client-side resolver as trusted.

The project combines a Go oracle/operator implementation, a versioned cryptographic attestation format, Noir verification, an Aztec consumer contract, and a TypeScript SDK.

> **Project status:** experimental and unaudited. **The 3-of-5 operator quorum works end to end:** operator nodes, API, Explorer, Go client, Noir verifier, the `vdi_consumer_quorum` contract and the TypeScript SDK. Try it: `cd client/typescript && npm install && npm run codegen && npm run test:e2e` ([details](client/typescript/README.md)).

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

```text
Data providers -> 5 operators (each observes and signs) -> 3-of-5 certificate
  -> HTTP API -> TypeScript SDK (preflight, 132-Field capsule, slot 2)
  -> VdiQuorumConsumer: operator-set commitment, 3 Schnorr signatures, freshness, round
  -> price returned privately to the caller
```

The API, SDK and capsule are untrusted. The contract does the verification.

| Path | Responsibility |
|---|---|
| `oracle/` | Go nodes, quorum protocol, REST API, Go client, Explorer backend |
| `contracts/vdi_verifier/` | Noir payload and signature verification |
| `contracts/vdi_consumer_quorum/` | Reference 3-of-5 consumer |
| `contracts/vdi_consumer/` | Legacy single-signer consumer (no SDK support) |
| `client/typescript/` | TypeScript SDK |
| `website/` | Explorer UI |
| `spec/` | Protocol and test vectors |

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

The signature is over the digest of the canonical binary payload- not over a JSON string. The reference scheme follows `noir-lang/poseidon` v0.4.0 and `noir-lang/schnorr` v0.4.0. See the protocol specification for the exact domain separator, field ordering, encoding, and signature equations.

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
| TypeScript SDK | Source package `@vdi_aztec/sdk@0.2.1` (quorum); npm registry currently lists legacy `0.1.0` |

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

`vdi_verifier` checks the payload and three distinct signatures from a five-key operator set. `vdi_consumer_quorum` stores the set commitment, takes a 132-Field capsule (slot 2), serves BTC/USD and ETH/USD, checks freshness and `round_id >= last` (a round can be reused), and returns the price privately. The older `vdi_consumer` (single signer, 111 Fields) remains without SDK support.

```bash
cd contracts/vdi_verifier && nargo test
cd ../vdi_consumer_quorum && aztec compile && aztec test
```

See [`contracts/README.md`](contracts/README.md).

## Reusable Noir library (`vdi_verifier`)

`contracts/vdi_verifier/` is a standalone Nargo library that other Aztec projects can import directly from Git. It exports Attestation v1 helpers, single-signature verification and the fixed 3-of-5 quorum verifier. Pin a release tag and package directory:

```toml
[dependencies]
aztec = { git = "https://github.com/aztec-labs-eng/aztec-nr", tag = "v6.0.0", directory = "aztec" }
vdi_verifier = { git = "https://github.com/QwaQ-dev/vdi_aztec", tag = "v0.2.1", directory = "contracts/vdi_verifier" }
```

The verifier is compiled into the caller's Noir circuit. It does not require an Oracle API or SDK at runtime. The caller still owns freshness, replay protection, business logic and trusted-set governance. See [`contracts/vdi_verifier/README.md`](contracts/vdi_verifier/README.md) for the library API.

## TypeScript SDK

The TypeScript package source is `@vdi_aztec/sdk@0.2.1` and targets the 3-of-5 quorum consumer. The npm registry currently lists `0.1.0` as latest, which is the legacy single-signer release. Do not install the registry `latest` for quorum integration; publish and verify `0.2.1` first, or build from this repository:

```bash
npm install @vdi_aztec/sdk@0.2.1
npm install @aztec-labs/aztec.js@^6.0.0 # required for Capsule / contract entry points
```

The currently indexed `0.1.0` npm release uses the legacy single-signer 111-Field capsule and is not compatible with the 3-of-5 quorum consumer. Use the source `0.2.1` release (132 Fields, slot 2) only after publishing it to npm and confirming the registry version; alternatively build the SDK locally. See the [SDK guide](client/typescript/README.md) for npm installation, a read-only quick start, Aztec integration, API reference, and E2E test instructions.

## Quorum limits

- 3-of-5 tolerates two unavailable operators, **not** Byzantine ones: one dishonest operator in the overlap of two quorums can produce two conflicting certificates.
- Any 3 compromised keys can forge a value.
- A fresh round can be reused; apps needing one-time use must track it themselves.
- A quorum does not prove that the data sources are truthful or independent.
- Operators hosted on one machine are not independent.
- On chain only 3-of-5 is supported. Key rotation is not automated.

See [`QUORUM.md`](QUORUM.md).

## Security model and limitations

| Concern | Current mechanism | Limitation |
|---|---|---|
| Payload tampering | Canonical payload digest and Schnorr verification | Depends on correct implementation and trusted key configuration |
| Wrong feed / precision / operator set | Values are included in the signed payload and checked by the verifier/consumer | Application must configure expected values correctly |
| Expired / stale data | `valid_until` and configured `max_age` checks | Depends on clock/block-time assumptions and feed policy |
| Older round | Quorum consumer requires `round_id >= last` | The same fresh round can be reused |
| Capsule tampering | Contract verifies capsule contents | Capsule is transport, not a trust boundary |
| Operator compromise | Operator-set trust and quorum signatures | 3-of-5 has the stated Byzantine limitation |
| Source manipulation | Provider validation, aggregation, operator observation checks | Signatures do not prove upstream data is true |
| Key management | Local operator keys and contract configuration | Automated rotation/revocation is not implemented |

Additional limitations:

- The reference Go signer is not documented as constant-time and is intended for the experimental implementation.
- The project has not undergone an independent security audit.
- The reference integration is not production-ready.
- Capsules are a private-execution delivery mechanism, not a general public-data transport.
- L1-to-L2 delivery and zkTLS integrations are future directions, not part of the current end-to-end reference flow.

## Roadmap

1. Independent hosting for the five operators.
2. Operator-set lifecycle and key rotation.
3. Constant-time signer and audit.
4. More feeds and data sources; optional zkTLS / L1-to-L2.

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
