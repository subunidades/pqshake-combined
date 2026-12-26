# pqshake

Two gRPC services, random integers and a hello demo, over post-quantum mutual TLS.

## Design

Ports and adapters: one security core, pluggable services, one entry point.

    request -> pqsec (mTLS) -> auth (policy) -> service -> source

| Path | Job |
|---|---|
| `pqsec/` | TLS 1.3, SecP384r1+ML-KEM-1024, ML-DSA-87. Standard library only |
| `internal/auth/` | Deny-by-default access policy |
| `internal/random/` | Random service; local and RANDOM.ORG sources |
| `internal/greeter/` | Hello demo |
| `api/` | `.proto` files and generated code |
| `cmd/pq/` | Wiring and command line |

## Run

Needs Go 1.27+.

    go mod tidy                     # once; creates go.sum
    go test ./...
    go run ./cmd/pq certs           # once
    export PQ_TOKEN="$(openssl rand -hex 32)"
    go run ./cmd/pq server

In a second terminal:

    go run ./cmd/pq client random
    PQ_TOKEN=<same value> go run ./cmd/pq client greet

| Variable | Meaning |
|---|---|
| `PQ_TOKEN` | Required by the server and `client greet` |
| `ALLOWED_CLIENTS` | Certificate names allowed to get random numbers (default `alice`) |
| `RANDOM_SOURCE` | `local` (default) or `randomorg` |
| `RANDOM_ORG_API_KEY` | Required for `randomorg` |

`certs` issues client certificates for `alice` and `demo-client` only.
To reissue, delete `certs/` and run it again.

## Add a service

1. Add `api/<name>/v1/<name>.proto` and generate the code.
2. Write the service in `internal/<name>/`.
3. Register it and list every method in the policy in `cmd/pq/main.go`.

To regenerate code:

    protoc --go_out=. --go_opt=module=github.com/subunidades/pqshake \
      --go-grpc_out=. --go-grpc_opt=module=github.com/subunidades/pqshake \
      api/random/v1/random.proto api/greeter/v1/hello.proto

## Rollout

1. Push this to a new branch of `pqshake`; `go mod tidy && go test ./...` must pass. Commit `go.sum`.
2. Review and merge. The new layout replaces the library's root files.
3. Move users to `cmd/pq` and issue new certificates.
4. Point the `pqrand` and `grpc-pqmtls-demo` READMEs here, then archive them.

## Changes from the old repos

- Import path is now `github.com/subunidades/pqshake/pqsec`.
- The demo token comes from `PQ_TOKEN`, not a hardcoded value, and needs the `Bearer ` prefix.
- The greeter now listens on localhost only and requires the `demo-client` certificate.
- RANDOM.ORG values are range-checked, and waiting requests can be cancelled.

## Limits

- Not independently audited.
- Private keys are saved unencrypted. Certificates last 24 hours (CA: one year); no renewal or revocation.
- The CA key is never saved, so reissuing creates a new CA.
- Only unary RPCs are covered by the policy.
- RANDOM.ORG calls use ordinary HTTPS, limited to 500 a day and one per second (reset on restart).
- No license file yet. The owner needs to choose one.
