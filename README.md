# gRPC Workshop: Python Catalog, Go Checkout

This repo is a 1-hour hands-on workshop for getting a practical feel for gRPC. It assumes you already know HTTP/JSON well and have basic Go and Python comfort.

The starting apps are independent:

- `python/` is a product catalog CLI backed by local in-memory data.
- `go/` is a checkout CLI backed by its own local in-memory catalog.
- `proto/` contains the contract that will eventually make the Go app talk to the Python app.

By the end, the Python app should be a gRPC server and the Go app should be a gRPC client.

## Quick Start

```sh
make test
make run-python
make run-go
```

Useful direct commands:

```sh
PYTHONPATH=python/src python3 -m catalog list
PYTHONPATH=python/src python3 -m catalog get notebook
cd go && go run ./cmd/checkout --sku notebook --qty 2
```

## 1-Hour Session Plan

### 0-5 min: Baseline

Run the tests and both CLIs. The point is to know what behavior is local before changing any transport.

Outcome: you can describe what each app owns today.

### 5-15 min: Contract First

Open `proto/catalog/v1/catalog.proto`, then run:

```sh
make proto-gen
```

Inspect the generated Python and Go code briefly.

Outcome: you can point to the service, request, response, generated client, and generated server base.

### 15-30 min: Python Server

Implement `python/src/catalog/grpc_server.py` using the generated Python code and the existing `catalog.store` module.

Outcome: `PYTHONPATH=python/src python3 -m catalog.grpc_server` starts a server on `127.0.0.1:50051`.

### 30-45 min: Go Client

Implement `go/internal/cataloggrpc/client.go` so it satisfies `checkout.PriceLookup`, then add a `--catalog-addr` flag to `go/cmd/checkout/main.go`.

Outcome: the checkout command can use either local data or the Python gRPC server.

### 45-55 min: Failure Modes

Try unknown SKUs, a stopped server, and an aggressively tiny deadline.

Outcome: you can feel the difference between app errors, gRPC statuses, and transport failures.

### 55-60 min: Debrief

Compare the final shape with HTTP/JSON:

- The proto file is the shared contract and codegen source.
- RPC methods are strongly typed function-shaped operations.
- Deadlines and status codes are part of the normal programming model.
- Generated clients and servers remove a lot of hand-written transport glue.

## Koans

The detailed exercises live in `docs/koans.md`.

Suggested order:

1. Baseline
2. Contract First
3. Python Becomes The Server
4. Go Becomes The Client
5. Failure Has A Shape
6. Optional Stretch

## Repo Notes

This is public-repo friendly but intentionally unfinished. The initial state should build, run, and test without gRPC dependencies. The gRPC dependencies enter when you start `make proto-gen` and the client/server koans.

Suggested public repo name: `grpc-workshop`.

The Go module path is set to `github.com/igor-kupczynski/grpc-workshop/go`.
