# VDI Explorer frontend

React frontend for the VDI Explorer. It includes the network dashboard, operator and feed views, attestation explorer, developer quick start, and documentation pages.

## Run

```bash
npm install
VITE_API_URL=http://localhost:8090 npm run dev
npm run build
```

`VITE_API_URL` is the Explorer backend origin (for example `http://localhost:8090`). If it is unset or the backend cannot be reached, the frontend uses built-in fallback fixtures and clearly labels them `DEMO DATA`; it must not represent fallback values as live telemetry.

## Data flow

- `src/api/vdiApi.js` calls `/api/v1/*` on the Explorer backend.
- `src/App.jsx` loads a snapshot on startup and refreshes it every 15 seconds.
- The refresh control requests a backend poll before loading the snapshot.
- Pages receive live data through props; fallback fixtures are used only when the API is unavailable.
- Attestations are identified by `feed:round` (for example `BTC-USD:6000123`), because round IDs are shared across feeds.
- The backend verifies quorum certificates against its configured operator set before storing them.

## Developer portal and docs

The Developers page includes SDK quickstart, API endpoints, a non-cryptographic Attestation Preflight/decoder, a signature-format demo clearly marked as non-cryptographic, and integration use cases including direct Git import of the Noir library. Docs includes separate API Reference pages for TypeScript SDK and Noir verifier, plus protocol, Oracle, consumer, security and operations. Keep these pages synchronized with `client/typescript/README.md`, `QUORUM.md`, and the Go / Noir source whenever interfaces change.

## Tests

The frontend test suite uses Vitest, jsdom and Testing Library:

```bash
npm test          # offline fallback-mode test; API port is intentionally unavailable
npm run test:live # requires a running 3-of-5 network and Explorer backend
```

The live test expects real operator telemetry and verified quorum certificates. It must not be used against fallback fixtures.
