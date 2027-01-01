# Explorer frontend

React and Vite, Node ≥24.15. From this directory:

```bash
npm ci
VITE_API_URL=disabled npm run dev
```

For live development replace `disabled` with the Explorer origin (local Compose: `http://127.0.0.1:8080`, no /api suffix). Allow the Vite origin in the [backend](../../oracle/cmd/backend/README.md). For a same-origin deployment build with `VITE_API_URL=/ npm run build` and serve dist through the backend. Variables are baked into the bundle; never include secrets.

The dashboard loads on mount and every 15 seconds. Unreachable snapshots switch to labeled demo data. Individual missing certificates are not filled with demo values. See [HTTP examples](API_INTEGRATION.md).

## Update the documentation

Docs opens [What is VDI?](../../docs/project/overview.md); Developers opens the [SDK guide](../../client/typescript/README.md). Edit the Markdown source, not the generated bundle. Register new pages in [docsTree.js](src/constants/docsTree.js) with a stable slug and repository-relative path. Add external inputs to [the Docker build](../../Dockerfile.explorer) and check its [ignore rules](../../Dockerfile.explorer.dockerignore). Keep the repository layout when building; Vite imports Markdown outside the frontend directory.

Run `npm test` for offline navigation and fallback checks, then `npm run build`. Run `node e2e/docs.mjs` with Firefox installed to check every guide at desktop and mobile widths. With a running local quorum use `npm run test:live`; [full E2E](../../docs/testing.md) also checks Firefox and Aztec.
