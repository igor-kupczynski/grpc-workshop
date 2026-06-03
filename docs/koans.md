# gRPC Workshop Koans

These koans are the main course material. They are written for an LLM-guided lab where an agent acts as your tutor inside the same editor workspace.

The starting point is intentionally boring: one Go CLI catalog and one Python CLI checkout. The "aha" moment comes from replacing the Python app's local product lookup with a network call to the Go app without changing checkout business logic.

Keep your editor, terminal, and LLM agent open together. Ask for hints before asking for code. The best learning loop is: inspect, predict, edit, run, explain.

## Course Goal

By the end of Koan 4:

- `proto/catalog/v1/catalog.proto` defines the shared API contract.
- `go/internal/cataloggrpc/server.go` serves the Go catalog over gRPC.
- `python/src/checkout/cataloggrpc.py` implements the existing checkout lookup boundary through gRPC.
- `python/src/checkout/__main__.py` can use either local catalog data or the Go gRPC server.
- You can distinguish domain errors, gRPC status errors, deadlines, and transport failures.

## Tutor Prompt

Use this prompt with Cursor, Claude Code, or another coding agent:

```text
Use AGENTS.md and docs/koans.md. Tutor me through this gRPC workshop one koan at a time. Act as a tutor, not an autopilot: do not generate code or run commands unless I explicitly ask you to, or I have agreed to the next specific step. Ask me to inspect relevant files and predict behavior before editing. Give hints first, then code only when I ask for it. When it is time to change code, ask me to make the smallest useful edit and run the narrowest useful verification command. After each command, ask me to paste or summarize the output before giving the next hint.
```

Note for the tutor: the `Tasks:` and `Shape to aim for:` blocks in each koan are tutor reference, not a script to read aloud. Use them to know where a koan is heading, but reveal their contents progressively per the hint ladder in `AGENTS.md`. The learner-facing `Goal:`, `Concept checkpoint:`, and `Questions:` are meant to be shared directly.

## Command Location

Unless a command says otherwise, run it from the repo root. Commands that include `uv run --project python` assume that location because `uv` needs to find `python/pyproject.toml`.

If your terminal is already in `python/`, drop `--project python` and use `PYTHONPATH=src` instead:

```sh
PYTHONPATH=src uv run --extra grpc python -m checkout --catalog-addr 127.0.0.1:50051 --sku notebook --qty 2
```

## Koan 0: Baseline

Goal: know what is local before making it remote.

Run:

```sh
make test
make run-go
make run-python
```

Then inspect:

- `go/internal/catalog/store.go`
- `go/cmd/catalog/main.go`
- `python/src/checkout/core.py`
- `python/src/checkout/__main__.py`

Concept checkpoint:

- Go owns catalog data today.
- Python owns checkout behavior today.
- Python already depends on a price lookup boundary. That boundary is where the gRPC client will fit.
- Nothing is remote yet. Both CLIs use local in-memory data.
- Until Koan 3, the Go and Python in-memory catalogs must intentionally match. `testdata/catalog/products.json` is the test fixture that catches accidental drift; if one side changes, update the fixture and the other map deliberately.

Questions:

- What does the Go app know that the Python app currently duplicates?
- Which Python code should remain unchanged when the catalog becomes remote?
- What behavior should still work if no gRPC server is running?

AI tutor prompt:

```text
Guide me through Koan 0. Ask me to identify the local data ownership and the Python price lookup boundary that will become the gRPC boundary.
```

## Koan 1: Contract First

Goal: feel that gRPC starts with an IDL, not handler URLs.

Open `proto/catalog/v1/catalog.proto`.

Read it before generating anything. Identify:

- The protobuf package.
- The Go package option.
- The `CatalogService` service.
- The `GetProduct` RPC.
- The request, response, and product messages.
- The field numbers.

Run:

```sh
make proto-gen
```

This installs pinned Go gRPC/protobuf tooling, uses `uv` to run the pinned Python gRPC/protobuf tooling, and generates code into:

- `go/gen/`
- `python/src/catalog/v1/`

It also updates `go/go.mod` and `go/go.sum` with the pinned Go runtime dependencies used by the generated files, so module-wide Go commands keep working after generation.

Inspect the generated files briefly, but do not try to memorize them. Generated code is mostly machinery.

Concept checkpoint:

- The proto file is the shared contract, not documentation beside the contract.
- Field numbers are part of the wire format. Names help humans and generated APIs.
- The service definition creates a client shape and a server shape.
- The same contract produces Go server hooks and Python client types.

Questions:

- Which generated Go type looks like the server interface you will implement?
- Which generated Python type looks like the client you will call?
- In HTTP/JSON terms, what replaces the route path and JSON schema?

AI tutor prompt:

```text
Guide me through Koan 1. Help me map the proto service and messages to the generated Go and Python code, but do not ask me to memorize generated internals.
```

## Koan 2: Go Becomes The Server

Goal: implement a unary RPC with explicit status semantics.

Edit `go/internal/cataloggrpc/server.go`.

The starter file is behind a `//go:build grpc` tag so the initial repo has no gRPC dependency. `make proto-gen` added the generated-code dependencies in Koan 1. Once you add the real server, either remove that build tag or continue running the server with `-tags grpc`. For the simplest self-guided path, remove the tag during this koan.

Tasks:

- Import the generated Go package from `go/gen/catalog/v1`.
- Implement the generated `CatalogServiceServer` interface.
- In `GetProduct`, call `catalog.GetProduct(request.GetSku())`.
- Return `GetProductResponse{Product: &catalogv1.Product{...}}` on success.
- Convert `catalog.ErrProductNotFound` into `codes.NotFound`.
- Start a gRPC server on `127.0.0.1:50051`.
- Update `go/cmd/catalog-server/main.go` to call `cataloggrpc.Serve("127.0.0.1:50051")`.

Shape to aim for:

```go
type Server struct {
    catalogv1.UnimplementedCatalogServiceServer
}

func (s *Server) GetProduct(ctx context.Context, request *catalogv1.GetProductRequest) (*catalogv1.GetProductResponse, error) {
    // ...
}
```

The starter command in `go/cmd/catalog-server/main.go` is intentionally a placeholder. Replace it when `cataloggrpc.Serve` is implemented.

Run the server:

```sh
cd go
go run ./cmd/catalog-server
```

If you kept the build tag, run:

```sh
cd go
go run -tags grpc ./cmd/catalog-server
```

Keep it running in one terminal for Koan 3.

Concept checkpoint:

- There is no route string in the handler. The method name comes from the proto.
- The request and response are typed generated messages.
- Application errors should become appropriate gRPC status codes at the service boundary.
- `NOT_FOUND` is better than returning a successful response with an error-shaped payload.

Questions:

- Where does the Go implementation translate from domain model to protobuf message?
- Why should `catalog.ErrProductNotFound` become `codes.NotFound` instead of an arbitrary error?
- What would need to change if another language implemented the client?

AI tutor prompt:

```text
Guide me through Koan 2. Give me hints for implementing the Go gRPC server and ask me to run the server when the edit is complete.
```

## Koan 3: Python Becomes The Client

Goal: replace local lookup with a gRPC-backed implementation of the same checkout boundary.

The Python gRPC dependencies are declared in `python/pyproject.toml`. `uv` installs them automatically when you run `make proto-gen` or any direct command with `--extra grpc`.

Edit `python/src/checkout/cataloggrpc.py`.

Tasks:

- Import `grpc`.
- Import the generated modules from `catalog.v1`.
- Add a `Client` type that connects to the Go server.
- Implement `lookup_product(sku)` so it matches the existing checkout lookup boundary.
- Wrap each RPC in a short timeout, for example `timeout=0.5`.
- Translate `grpc.StatusCode.NOT_FOUND` into `checkout.ProductNotFound`.
- Return other RPC errors with useful context.

Then edit `python/src/checkout/__main__.py`.

Tasks:

- Add a `--catalog-addr` flag.
- If the flag is empty, keep using `checkout.LocalCatalog()`.
- If the flag is set, use `checkout.cataloggrpc.Client`.
- Keep the checkout business logic in `python/src/checkout/core.py` unchanged.

Run the Go server in one terminal:

```sh
cd go
go run ./cmd/catalog-server
```

From the repo root, run the Python checkout in another terminal:

```sh
PYTHONPATH=python/src uv run --project python --extra grpc python -m checkout --catalog-addr 127.0.0.1:50051 --sku notebook --qty 2
```

Concept checkpoint:

- The generated client method looks like a function call, but it is still a network call.
- Timeouts are part of normal gRPC client code.
- gRPC status codes should usually be translated at service boundaries.
- The checkout code does not need to know whether prices came from memory or the network.

Questions:

- Where does Python translate from protobuf message to checkout domain type?
- Which module owns transport concerns, and which module owns checkout behavior?
- Why should local checkout still work without `--catalog-addr`?

AI tutor prompt:

```text
Guide me through Koan 3. Help me implement the Python gRPC client behind the existing price lookup boundary, then wire it into the CLI without changing checkout business logic.
```

## Koan 4: Failure Has A Shape

Goal: build intuition for runtime behavior that HTTP/JSON often hides in conventions.

Run these experiments after Koans 2 and 3 are working.

Experiment 1: unknown SKU.

From the repo root:

```sh
PYTHONPATH=python/src uv run --project python --extra grpc python -m checkout --catalog-addr 127.0.0.1:50051 --sku missing --qty 1
```

Expected learning:

- Go should return `NOT_FOUND`.
- Python should translate that into `checkout.ProductNotFound`.
- The CLI should print a checkout-domain error, not a protobuf object.

Experiment 2: stopped server.

Stop the Go server, then run the Python command again.

Expected learning:

- This is not `NOT_FOUND`.
- The failure is transport-level, usually `UNAVAILABLE`.
- On loopback, connection refused normally fails fast. The client timeout is only the maximum wait, not a guarantee that every failure waits that long.

Experiment 3: tiny timeout.

Start the Go server again. Temporarily lower the Python client timeout to something unrealistic, such as `timeout=0.000001`, then run the Python command again.

Expected learning:

- Deadline failures have their own status, usually `DEADLINE_EXCEEDED`.
- A timeout is a caller policy, not just a server behavior.

Experiment 4: request context.

Optionally add a small print/log on the Go side for peer information or incoming metadata.

Expected learning:

- gRPC carries request context beyond the request message.
- Metadata is useful, but it should not replace typed request fields for business data.

Concept checkpoint:

- Domain errors belong in domain language inside the application.
- gRPC status codes belong at the service boundary.
- Transport failures, deadlines, and application `NOT_FOUND` are different events.
- Retry policy belongs near the client/caller, not hidden in checkout business logic.

Questions:

- Which errors should cross the proto boundary as gRPC statuses?
- Which errors should become app-domain errors immediately?
- Where would retries belong in this repo?

AI tutor prompt:

```text
Guide me through Koan 4. Ask me to run each failure experiment, classify the error, and explain where translation should happen.
```

## Advanced Track: Reconnecting Streams

Do this only after Koans 0-4 are working. This track is optional and should take about 30-45 minutes with an LLM tutor.

Goal: move from "I can make a gRPC call" toward "I can operate, stream, reconnect, and test gRPC behavior."

Advanced concept checkpoint:

- `grpcurl` is the closest practical equivalent to `curl` for gRPC.
- Reflection lets tools discover services at runtime. Without reflection, tools need local `.proto` files or descriptor sets.
- Streams have lifecycles. A stream can end cleanly, be canceled, hit a deadline, or fail mid-flight.
- Long-lived clients need to separate application intent from the current stream instance.
- Reconnect code should resubscribe the active intent, not leak transport details into domain logic.
- In-process gRPC tests can exercise real generated clients and servers without opening a TCP port.

## Koan 5: Curl For gRPC

Goal: inspect and call a gRPC service from the command line without writing client code.

Install `grpcurl` if you do not already have it. On macOS:

```sh
brew install grpcurl
```

Run the Go server in one terminal:

```sh
cd go
go run ./cmd/catalog-server
```

If you kept the build tag, run:

```sh
cd go
go run -tags grpc ./cmd/catalog-server
```

From the repo root, call the unary RPC using the local proto file:

```sh
grpcurl -plaintext \
  -import-path proto \
  -proto catalog/v1/catalog.proto \
  -d '{"sku":"notebook"}' \
  127.0.0.1:50051 \
  catalog.v1.CatalogService/GetProduct
```

Then try an unknown SKU:

```sh
grpcurl -plaintext \
  -import-path proto \
  -proto catalog/v1/catalog.proto \
  -d '{"sku":"missing"}' \
  127.0.0.1:50051 \
  catalog.v1.CatalogService/GetProduct
```

Optional reflection experiment:

- In `go/internal/cataloggrpc/server.go`, enable server reflection by importing `google.golang.org/grpc/reflection` and registering it on the gRPC server.
- Restart the server.
- Run `grpcurl -plaintext 127.0.0.1:50051 list`.
- Run `grpcurl -plaintext 127.0.0.1:50051 describe catalog.v1.CatalogService`.

Concept checkpoint:

- Plain `curl` is the wrong tool for normal gRPC requests because the wire format is protobuf over HTTP/2.
- `grpcurl` accepts JSON input for humans, but it still needs the protobuf schema to encode the real request.
- Reflection is an operational convenience, not a replacement for the proto contract.
- The status you see from `grpcurl` should match the status your Python client translates in Koan 3.

Questions:

- What information did `grpcurl` need when reflection was not enabled?
- Which parts of the response came from protobuf fields, and which parts came from gRPC status?
- When would you prefer reflection, and when would you prefer passing local `.proto` files?

AI tutor prompt:

```text
Guide me through Koan 5. Help me call the existing GetProduct RPC with grpcurl, then compare proto-file mode with reflection mode if I choose to enable reflection.
```

## Koan 6: Streaming Is A Lifecycle, Not A Response

Goal: add one small server-streaming RPC and observe how a client consumes a stream.

Edit `proto/catalog/v1/catalog.proto`.

Tasks:

- Add `rpc ListProducts(ListProductsRequest) returns (stream Product);`.
- Add an empty `ListProductsRequest` message.
- Run `make proto-gen`.
- In `go/internal/cataloggrpc/server.go`, implement `ListProducts` by iterating over `catalog.ListProducts()` and calling `stream.Send(...)` once per product.
- In `python/src/checkout/cataloggrpc.py`, add the smallest helper that calls `ListProducts` and iterates over the streamed responses.

Try the stream with `grpcurl`:

```sh
grpcurl -plaintext \
  -import-path proto \
  -proto catalog/v1/catalog.proto \
  -d '{}' \
  127.0.0.1:50051 \
  catalog.v1.CatalogService/ListProducts
```

Concept checkpoint:

- A server-streaming RPC has one request and zero or more response messages.
- The server decides when the stream is complete.
- A clean end of stream is not the same as an error.
- A streaming client usually has a loop around `Recv`, `for response in ...`, or the language-specific equivalent.
- The stream should translate protobuf products at the gRPC boundary, not in checkout business logic.

Questions:

- Where does Go decide that the stream is finished?
- How does Python know the stream ended normally?
- What would change if the stream were long-lived instead of a finite product list?

AI tutor prompt:

```text
Guide me through Koan 6. Help me add a small ListProducts server-streaming RPC, regenerate code, implement it on the Go server, and consume it from Python without changing checkout core logic.
```

## Koan 7: Reconnect And Resubscribe

Goal: understand why reconnecting a stream is more than dialing again.

Start from the `ListProducts` stream if you completed Koan 6. For a deeper version, sketch a `WatchProducts` stream where the client has an active set of SKUs it wants updates for.

Design a tiny client-side wrapper around the stream:

- Keep application intent in memory, for example the SKUs or request parameters the caller cares about.
- Keep the current stream separate from that intent.
- When `Recv` returns a retryable transport error, create a new stream.
- After reconnecting, resend or replay the active intent before expecting new events.
- Treat EOF, canceled context, and deadline exceeded as different outcomes.
- Keep retries near the gRPC boundary. Do not hide retry policy inside `python/src/checkout/core.py`.

If you implement the deeper version, keep it deliberately small:

- One stream.
- One map or set of active subscriptions.
- One reconnect loop.
- One timeout or backoff constant.
- No generic framework.

Concept checkpoint:

- A stream instance is transport state. The caller's subscription intent is application state.
- Reconnect code must avoid delivering events from a stale stream after a newer stream is active.
- Retrying `Send` and retrying `Recv` are different failure paths.
- Backoff prevents tight reconnect loops when a server is unavailable.
- A close method should make the listener stop cleanly and should be safe to call more than once.

Questions:

- What state survives a reconnect?
- What state should be discarded with the broken stream?
- Which errors should stop the listener instead of reconnecting?
- Where would you expose the retry budget to a caller?

AI tutor prompt:

```text
Guide me through Koan 7. Help me design the smallest reconnect-and-resubscribe wrapper for a streaming catalog client, and keep the retry logic at the gRPC boundary instead of inside checkout business logic.
```

## Koan 8: Test The Stream Without A Network

Goal: test streaming behavior through real generated gRPC clients and servers without opening a real port.

Do this in Go with `google.golang.org/grpc/test/bufconn`.

Tasks:

- Create a small scripted test server that implements the catalog gRPC service.
- Start a `grpc.Server` on a `bufconn.Listener`.
- Dial it with `grpc.DialContext` and a custom context dialer that calls `listener.Dial()`.
- Use the generated Go client to call the service under test.
- Script one test where the first stream sends one product and then fails.
- Assert that your client opens a second stream or returns the expected status, depending on the reconnect behavior you chose in Koan 7.

Shape to aim for:

```go
listener := bufconn.Listen(1024 * 1024)
server := grpc.NewServer()
catalogv1.RegisterCatalogServiceServer(server, scriptedServer)

conn, err := grpc.DialContext(
    context.Background(),
    "bufnet",
    grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
        return listener.Dial()
    }),
    grpc.WithTransportCredentials(insecure.NewCredentials()),
)
```

Concept checkpoint:

- `bufconn` still uses gRPC clients, servers, generated types, metadata, status codes, and stream behavior.
- The test is faster and less flaky than coordinating a real TCP port.
- A scripted server lets you force failures that are hard to reproduce manually.
- Test public behavior first. Avoid tests that only prove private implementation details.

Questions:

- What does `bufconn` remove from the test, and what does it preserve?
- Which behavior should be asserted through the public client API?
- How can the scripted server prove that resubscription happened?

AI tutor prompt:

```text
Guide me through Koan 8. Help me write a small bufconn integration test that scripts a streaming failure and verifies the client behavior through generated gRPC clients and public APIs.
```
