# Go services

VPS (Altare, 3/5, 15 minutes): [запуск и проверка](ALTARE-set200.md).

Use Go 1.27.5 as declared in [go.mod](go.mod). Run these commands from
this directory. Building and unit testing do not require a live quorum.

```bash
go build ./...
go vet ./...
go test ./...
go run ./cmd/vdi-node -help
go run ./cmd/backend -help
```

## Binaries

| Command | Purpose |
| --- | --- |
| [gen-consumer-feeds](cmd/gen-consumer-feeds/) | Generate matching Noir and SDK policies from [the registry](../docs/project/registry.md), without calling providers. |
| [vdi-node](cmd/vdi-node/) | Current operator. Runs numeric, market and drand feeds together. |
| [backend](cmd/backend/README.md) | Polls operators, verifies certificates and serves Explorer. |
| [genkey](cmd/genkey/) | Local test keys only. Prints a secret to stdout; use the [setup script](../quorum-init.sh) rather than logging its output. |
| [vdi-commitment](cmd/vdi-commitment/) | Validates a public 3-of-5 registry and prints its [commitment](../docs/QUORUM.md). |
| [genv2vectors](cmd/genv2vectors/) | Generates reference examples with public test secrets. Do not overwrite frozen fixtures to resolve a mismatch. |
| [vdi-typed-node](cmd/vdi-typed-node/) | Earlier standalone entrypoint. Not required by the current Compose stack. |

## Follow a request

Start with the [registry](internal/typedfeeds/registry.go), then follow
[collection](internal/aggregator/collect.go), [encoding](internal/typedfeeds/v2.go),
[coordination](internal/typedfeeds/runtime.go) and [persistence](internal/store/typed.go).
The [signer bridge](internal/signer/socket.go) is separate from the
[protocol codec](internal/attestv2/). Explorer uses its own database and
does not sign observations.

See [operating a node](typed-v2-runtime.md), [adding feeds](FEEDS.md),
[provider configuration](PROVIDERS.md) and the [HTTP reference](../docs/api/v2.md).
