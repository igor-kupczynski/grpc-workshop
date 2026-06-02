# gRPC Workshop: Go Catalog, Python Checkout

This repo is an LLM-guided, hands-on workshop for getting a practical feel for gRPC. It assumes you already know HTTP/JSON well and have basic Go and Python comfort.

The starting apps are intentionally independent:

- `go/` is a product catalog CLI backed by local in-memory data.
- `python/` is a checkout CLI backed by its own local in-memory catalog.
- `proto/` contains the contract that will make the Python app talk to the Go app.

By the end, the Go app should be a gRPC server and the Python app should be a gRPC client. The Python checkout logic should stay behind the same price lookup boundary.

## How To Use This Repo

Start with the koans in `docs/koans.md`. They are the participant guide and contain the full exercise flow, concept checkpoints, commands, and prompts for an AI tutor.

Use this README as the setup and course map:

1. Create a workshop branch (see below).
2. Run the baseline commands below.
3. Open `docs/koans.md`.
4. Work through Koans 0-4 in order.
5. Use Koans 5-8 as an advanced track for gRPC tooling, streams, reconnects, and in-process tests.

## Use An LLM Tutor

Run this repo in an editor together with an LLM coding agent, such as Cursor, Claude Code, or another agent harness that can read files, edit code, and run commands in the same workspace. The agent is part of the learning environment: it should guide you through the koans, ask you to inspect code, give hints, and verify changes with you.

Do not use the agent as a paste-in answer machine. Keep the editor, terminal, and LLM open side by side, and ask the agent to tutor you one step at a time.

The canonical opening prompt lives in `docs/koans.md` under "Tutor Prompt". Start there so the prompt stays aligned with the exercise flow.

## Prerequisites

- Go 1.25 or newer.
- Python 3.11 or newer.
- `uv`.
- `make`.
- Internet access when running `make proto-gen`, because it installs gRPC/protobuf generator dependencies.

You do not need a separately installed `protoc`. The workshop uses `grpc_tools.protoc` through `uv`.

## Workshop branch

After cloning, create a branch for your edits so `main` stays close to the starting lab state:

```sh
git checkout -b workshop
```

Use any branch name you like; `workshop` is just a simple default.

## Quick Start

From the repo root:

```sh
make test
make run-python
make run-go
```

Useful direct commands:

```sh
cd go && go run ./cmd/catalog list
cd go && go run ./cmd/catalog get notebook
PYTHONPATH=python/src uv run --project python python -m checkout --sku notebook --qty 2
```

The direct Python command above assumes you are at the repo root. If your terminal is already in `python/`, use this equivalent instead:

```sh
PYTHONPATH=src uv run python -m checkout --sku notebook --qty 2
```

Expected starting point:

- Tests pass.
- The Go CLI can list and fetch products.
- The Python checkout CLI can price a checkout using local data.
- No gRPC server or client has been implemented yet.

## Course Shape

The core lab takes about 60-90 minutes with an LLM tutor, depending on how much time you spend with the concept checkpoints.

The core concepts are:

- Proto files define the shared contract.
- Code generation creates client and server shapes in each language.
- Unary RPCs feel like function calls, but deadlines make the network visible.
- gRPC status codes cross service boundaries.
- Application code should translate transport errors into domain errors at the boundary.

The advanced track takes another 30-45 minutes and focuses on production-shaped gRPC skills: inspecting services with [`grpcurl`](https://github.com/fullstorydev/grpcurl), enabling [gRPC reflection](https://grpc.io/docs/guides/reflection/) for tooling, and testing real generated clients and servers in-process with [`bufconn`](https://pkg.go.dev/google.golang.org/grpc/test/bufconn).

## Repo Notes

This repo is intentionally unfinished. The initial state should build, run, and test without gRPC dependencies. Python environments and dependencies are managed with `uv` and locked in `python/uv.lock`. The gRPC dependencies enter when you start `make proto-gen` and the client/server koans.

Generated files are ignored by git:

- `go/gen/`
- `python/src/catalog/v1/`

The Go module path is `github.com/igor-kupczynski/grpc-workshop/go`.
