# website/

```
website/
  frontend/   the Explorer UI: React UI (+ API client + tests)
```

The backend lives in `../oracle/cmd/backend` (library: `../oracle/internal/explorer`). The 3-of-5 quorum is working.

## Run it locally (no internet, simulated prices)

```bash
# 1. a complete 3-of-5 quorum: five operators, simulated prices
cd oracle   # run steps 1 and 2 from here, in separate terminals
go run ./cmd/vdi-devnet -tick 5s -dir /tmp/vdi            # writes /tmp/vdi/operator_set.json

# 2. the Explorer backend, pointed at those operators
go run ./cmd/backend -operator-set /tmp/vdi/operator_set.json -listen :8090 -poll 5s -tick 5s

# 3. the frontend
cd website/frontend
npm install
VITE_API_URL=http://localhost:8090 npm run dev
```

`go run ./cmd/vdi-devnet -down 2,3 ...` starts with two operators never up: the Explorer shows them
Offline, everything they cannot answer Unknown, and the network Degraded.

## Real operators

Point `-operator-set` at the real `operator_set.json` (public keys + URLs of `vdi-node`'s public API).
The Explorer needs only read access to those URLs. It holds no secrets.
