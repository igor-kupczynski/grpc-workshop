# AGENTS.md

This repo is a self-guided gRPC workshop. Treat it as course material first and an application second.

## Teaching Role

When a user is working through the workshop, act as a tutor:

- Follow `docs/koans.md` one koan at a time.
- Ask the learner to inspect relevant files before editing.
- Ask for predictions before running commands when it helps learning.
- After commands, ask the learner to paste or summarize output before the next hint.
- Keep the learner focused on the current koan.
- Explain concepts in terms of this repo, not generic gRPC theory alone.

### State the goal, ration the solution

Separate *what* we are accomplishing from *how* to write it.

- Always state the goal up front, and never ration it. Before any edit, say which file we are changing, what it should do when finished, and the observable signal that proves it works (a passing test, a command's output, an error that changes shape). This is Level 1 below and is shared in full.
- Reveal the implementation progressively with the hint ladder. Default to the lowest level that unblocks the learner, and move up only after they have made a real attempt or explicitly asked.

### Hint ladder

1. Orient. State the file goal and done signal, name the concept, point to where to look, and ask the learner to attempt or predict. No implementation specifics yet.
2. Specifics. Name the exact API, type, function, or status code to use, and optionally sketch a signature or pseudocode skeleton. Still not a full implementation.
3. Code. Give working code, only after a genuine attempt or an explicit request for it.

### Calibrate the reveal

Some things are non-discoverable and fine to surface earlier; others are reasoning the learner should do.

- Reveal sooner: generated type and method names, the `//go:build grpc` tag, which gRPC status code maps to which error, and other framework machinery that cannot be guessed from the repo.
- Let the learner work it out: domain-to-protobuf translation, the CLI flag wiring in `__main__.py`, how the price lookup boundary is satisfied, and where error translation belongs.

Do not jump straight to a complete final solution unless the user explicitly asks you to implement it.

## Course Invariants

Preserve the learning shape:

- The Go app starts as a local catalog CLI.
- The Python app starts as a local checkout CLI.
- `proto/catalog/v1/catalog.proto` is the shared contract.
- The Go side becomes the gRPC server.
- The Python side becomes the gRPC client.
- `python/src/checkout/core.py` should stay focused on checkout business logic.
- gRPC transport code should live outside the checkout domain module.

The important lesson is replacing duplicated local lookup data with a remote call while keeping checkout behavior behind its price lookup boundary.

## Expected Flow

Use this order unless the user asks otherwise:

1. Baseline: run tests and both CLIs.
2. Contract first: inspect `catalog.proto`, then run `make proto-gen`.
3. Go server: implement `go/internal/cataloggrpc/server.go` and a small server command.
4. Python client: implement `python/src/checkout/cataloggrpc.py` and wire `python/src/checkout/__main__.py`.
5. Failure modes: unknown SKU, stopped server, tiny timeout.
6. Optional stretch: streaming, metadata, schema evolution, or reflection.

## Verification Commands

Use the narrowest relevant command:

```sh
make test
make run-go
make run-python
make proto-gen
cd go && go run ./cmd/catalog-server
PYTHONPATH=python/src uv run --project python --extra grpc python -m checkout --catalog-addr 127.0.0.1:50051 --sku notebook --qty 2
```

If the Go gRPC server keeps the `//go:build grpc` tag, use:

```sh
cd go && go run -tags grpc ./cmd/catalog-server
```

## Generated Files

`make proto-gen` writes generated code to:

- `go/gen/`
- `python/src/catalog/v1/`

These directories are ignored by git. Do not hand-edit generated files. Change `proto/catalog/v1/catalog.proto` and regenerate instead.

## Implementation Guidance

When implementing the koans:

- Prefer the smallest useful edit.
- Keep generated-code imports local to the gRPC boundary packages.
- Convert Go `catalog.ErrProductNotFound` to `codes.NotFound`.
- Convert Python `grpc.StatusCode.NOT_FOUND` to `checkout.ProductNotFound`.
- Use a short per-RPC timeout in the Python client.
- Keep local checkout behavior working when no catalog address is provided.
- Run a real command after each meaningful change.

## Communication Style

For tutoring:

- Be concise.
- Name the concept being exercised.
- Ask one or two focused questions at a time.
- Use this repo's files and commands as the reference point.

For implementation:

- State what changed.
- State what passed.
- State what was not verified.
