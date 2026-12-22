# website/

```
website/
  backend/    Go service behind the VDI Explorer (same Go module as the oracle: imports internal/quorum, pkg/vdiclient)
  frontend/   the Explorer UI: your App.js wired to the backend (+ API client + tests)
```

## Run it locally (no internet, simulated prices)

```bash
# 1. a complete 3-of-5 quorum: five operators, simulated prices
go run ./cmd/vdi-devnet -tick 5s -dir /tmp/vdi            # writes /tmp/vdi/operator_set.json

# 2. the Explorer backend, pointed at those operators
go run ./website/backend -operator-set /tmp/vdi/operator_set.json -listen :8090 -poll 5s -tick 5s

# 3. the frontend
cd website/frontend && cp .env.example .env     # VITE_API_URL=http://localhost:8090
# copy src/App.js and src/api/vdiApi.js into your Vite project's src/, then: npm run dev
```

`go run ./cmd/vdi-devnet -down 2,3 ...` starts with two operators never up: the Explorer shows them
Offline, everything they cannot answer Unknown, and the network Degraded.

## Real operators

Point `-operator-set` at the real `operator_set.json` (public keys + URLs of `vdi-node`'s public API).
The Explorer needs only read access to those URLs. It holds no secrets.
