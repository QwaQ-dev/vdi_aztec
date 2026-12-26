# VDI website

The website consists of the Explorer backend (`oracle/cmd/backend`) and the React frontend (`website/frontend`). The Explorer reads operator public APIs, verifies quorum certificates against its configured operator set, persists verified history, and serves the dashboard API. The frontend labels fallback content as demo data and never presents it as live telemetry.

## Run locally with a simulated 3-of-5 quorum

Start the five-node simulated devnet (terminal 1):

```bash
cd oracle
go run ./cmd/vdi-devnet -tick 5s -dir /tmp/vdi
```

Start the Explorer backend (terminal 2):

```bash
cd oracle
go run ./cmd/backend -operator-set /tmp/vdi/operator_set.json -listen :8090 -poll 5s -tick 5s
```

Start the frontend (terminal 3):

```bash
cd website/frontend
npm install
VITE_API_URL=http://localhost:8090 npm run dev
```

If two operators are unavailable, the network can still form a 3-of-5 certificate. If three are unavailable, quorum cannot be reached. The Explorer reports measured states; missing observations remain `Unknown` rather than being fabricated.

## Deploy with real operators

Point the backend `-operator-set` flag at the public operator-set JSON. It needs read access to operator public APIs and must not receive operator private keys. Configure `-cors-origin` to the deployed site's exact origin rather than `*`. Build the frontend with the deployed Explorer API URL in `VITE_API_URL`, or serve it from the same origin as the backend.

## Developer documentation

The **Developers** page covers the reusable Noir verifier, SDK quickstart, non-cryptographic attestation preflight, API, payload decoder, and use cases. **Docs → API Reference** contains separate TypeScript SDK and Noir verifier references. The canonical SDK reference is [`../client/typescript/README.md`](../client/typescript/README.md); the Noir API is documented in [`../contracts/vdi_verifier/README.md`](../contracts/vdi_verifier/README.md). Check npm registry before claiming a release is published; the source package is version 0.2.1. The repository currently pins Aztec 6.0.0, whereas the current Testnet documentation lists 6.1.0; the testnet E2E compatibility gap is explicitly documented and must be resolved before claiming a current Testnet pass.


## Feed Catalog and proposals

The frontend now includes a roadmap-aware Feed Catalog at **Feeds**:
- `Live` means the feed is implemented in VDI. Current values and telemetry are shown only when the Explorer API returns them.
- `Planned` means the feed is on the roadmap and is not available for consumption.
- The public catalog contains four categories: Crypto & Digital Assets, Traditional Financial Markets, Randomness & Entropy, and an open Real-World Data category.
- The initial crypto catalog includes `AZTEC/USD` and `ZEC/USD`. Initial Forex pairs all include USD and retain conventional quote direction.
- A feed returned by the live Explorer API is displayed as Live even if its static catalog entry was previously Planned.

The `Propose a Feed` form submits JSON to `POST /api/feed-proposals`, served by the Explorer backend (`oracle/cmd/backend`, see its README).

Expected request fields:
`category`, `requested_data`, `description`, `use_case`, `suggested_sources`, `desired_update_interval`, `suggested_type`, `unit`, `contact`, `project_url`, and `honeypot`.

The backend must validate and persist the proposal before returning success. Submitted source URLs must never be fetched automatically. Notification delivery must happen after persistence and must not cause a saved proposal to be lost.
