# pqshake-combined

Three repos in one: `pqshake`, `pqrand` and `grpc-pqmtls-demo`.

## The pattern: one core, pluggable services, one entry point

    request -> pqsec (mTLS) -> auth (policy) -> service

| Layer | Path | Rule |
|---|---|---|
| Core (from `pqshake`) | `pqsec/` | Secures the connection. Standard library only |
| Policy | `internal/auth/` | Decides who gets in. Unlisted methods are refused |
| Services (from `pqrand` and the demo) | `internal/random/`, `internal/greeter/` | Do their own job; know nothing about TLS |
| Contracts | `api/` | `.proto` files and generated code |
| Entry point | `cmd/pq/` | The only place that wires everything together |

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

    protoc --go_out=. --go_opt=module=github.com/subunidades/pqshake-combined \
      --go-grpc_out=. --go-grpc_opt=module=github.com/subunidades/pqshake-combined \
      api/random/v1/random.proto api/greeter/v1/hello.proto

## Changes from the old repos

- Import path is now `github.com/subunidades/pqshake-combined/pqsec`.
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
