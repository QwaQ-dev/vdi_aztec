# VDI Explorer frontend

* `src/App.jsx`: the UI.
* `src/api/vdiApi.js`: backend client. Reads `VITE_API_URL` (`.env` defaults to `http://localhost:8080`).

```bash
npm install
npm run dev
npm run build
```

Without `VITE_API_URL`, or when the backend cannot be reached, the app shows the **built-in demo data
and says so** (the banner switches between `LIVE · ...` and `DEMO DATA · ...`; it never shows demo data as live).

## How data is loaded

* `FALLBACK_*` constants are used only offline.
* `App` loads a snapshot (`overview, operators, feeds, first page of attestations`) on start and every 15 s; the header refresh button calls `overview?refresh=1`, which makes the backend poll the operators first.
* Pages take a `data` prop instead of the constants. Cells that can be empty before the first attestation show `—`.
* **Attestations are identified by `id` (`BTC-USD:6000123`)**, not by `roundId` (the same round exists for every feed). The route id, list key and detail lookup use it. The detail page also fetches by id, so deep links and old rounds work.
* Attestations search is server-side (debounced) with "Load more" via `nextCursor`.
* Attestation detail shows all quorum signatures; Operator detail shows real heartbeats (`telemetry`).
* Demo wording that would be wrong when live (`DEMO DATA · PLANNED TARGETS`, "1 PoC + 4 Planned", "Demo Value") switches when live.
* `decodeAttestationV1Payload` stays local, as before.

## Quorum status

The 3-of-5 quorum is working and the Docs, Overview, Operators and About pages say so. The Aztec consumer and TypeScript SDK still verify one signature.

## Tests

`tests/` runs the real App in jsdom against a real backend (vitest + jsdom + @testing-library/react):

```bash
npm i -D vitest jsdom @testing-library/react@16 @testing-library/dom
# vite.config: test: { environment: 'jsdom', globals: true, setupFiles: ['./tests/setup.js'] }
VITE_API_URL=http://localhost:8090 npx vitest run tests/app.live.test.jsx       # backend + operators must be up
VITE_API_URL=http://127.0.0.1:1    npx vitest run tests/app.fallback.test.jsx   # nothing listening
```

Note: the test files still import `../src/App.js`; change the import to `../src/App.jsx` before running them.
