# VDI website

[Use Explorer](../docs/explorer.md) · [Frontend development](frontend/README.md) · [HTTP examples](frontend/API_INTEGRATION.md) · [Testnet checks](../docs/migration.md)

The documentation ships in the frontend bundle. Open `/#/docs/introduction/overview` or share `/#/docs/guides/integration`. Rebuild the Explorer image from the repository root with `docker compose -f docker-compose.quorum.yml build explorer`. Deploy the matching backend and frontend together.

The website consists of the Explorer backend (`oracle/cmd/backend`) and the React frontend (`website/frontend`). The Explorer reads operator public APIs, verifies quorum certificates against its configured operator set, persists verified history, and serves the dashboard API. The frontend labels fallback content as demo data and never presents it as live telemetry.

## Local V2 network

See the [operator guide](../oracle/typed-v2-runtime.md). The local Explorer is served at http://localhost:8080.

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
