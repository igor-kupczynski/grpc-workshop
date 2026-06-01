# gRPC Workshop Koans

The starting point is intentionally boring: one Python CLI catalog and one Go CLI checkout. The "aha" moment comes from replacing the Go app's local product lookup with a network call to the Python app without changing checkout business logic.

## Koan 0: Baseline

Goal: know what is local before making it remote.

Run:

```sh
make test
make run-python
make run-go
```

Notice:

- Python owns catalog data in `python/src/catalog/store.py`.
- Go owns checkout logic in `go/internal/checkout/checkout.go`.
- Go already depends on a `PriceLookup` interface. That is the future client boundary.

## Koan 1: Contract First

Goal: feel that gRPC starts with an IDL, not handler URLs.

Open `proto/catalog/v1/catalog.proto`.

Tasks:

- Read the package, service, request, response, and message definitions.
- Run `make proto-gen`.
- Inspect the generated Python and Go files, but do not try to memorize them.
- Answer: which generated type feels like the HTTP client, and which generated type feels like a server router?

Things to notice:

- Field numbers are the wire contract. Names help humans and generated APIs.
- The service definition creates both client and server shapes.
- Generated code is noisy because it handles serialization, framing, and compatibility.

## Koan 2: Python Becomes The Server

Goal: implement a unary RPC with explicit status semantics.

Edit `python/src/catalog/grpc_server.py`.

Tasks:

- Import `grpc`, `concurrent.futures`, `catalog.store`, and generated modules under `catalog.v1`.
- Implement the generated servicer base class.
- In `GetProduct`, call `store.get_product(request.sku)`.
- Return `GetProductResponse(product=Product(...))` on success.
- Convert `store.ProductNotFound` into `grpc.StatusCode.NOT_FOUND`.
- Start a gRPC server on `127.0.0.1:50051`.

Shape to aim for:

```python
class CatalogService(...Servicer):
    def GetProduct(self, request, context):
        ...
```

Run:

```sh
PYTHONPATH=python/src python3 -m catalog.grpc_server
```

Things to notice:

- There is no route string in the handler. The method name comes from the proto.
- Errors are status codes plus optional details, not arbitrary JSON envelopes.
- The server is reusable from any generated client, not just Go.

## Koan 3: Go Becomes The Client

Goal: replace local lookup with a gRPC-backed implementation of the same interface.

Edit `go/internal/cataloggrpc/client.go`.

Tasks:

- Add generated Go imports from `gen/catalog/v1`.
- Add a `Client` type that holds `catalogv1.CatalogServiceClient`.
- Add a constructor that accepts a `grpc.ClientConnInterface`.
- Implement `LookupProduct(ctx, sku)` so it satisfies `checkout.PriceLookup`.
- Wrap each RPC in a short deadline, for example `500 * time.Millisecond`.
- Translate `codes.NotFound` into `checkout.ErrProductNotFound`.

Then edit `go/cmd/checkout/main.go`.

Tasks:

- Add a `--catalog-addr` flag.
- If the flag is empty, keep using `checkout.NewLocalCatalog()`.
- If the flag is set, dial the Python server with insecure local credentials and use the gRPC client.

Run:

```sh
cd go
go get google.golang.org/grpc google.golang.org/grpc/credentials/insecure google.golang.org/protobuf
go run -tags grpc ./cmd/checkout --catalog-addr 127.0.0.1:50051 --sku notebook --qty 2
```

Things to notice:

- Business logic stays behind `checkout.PriceLookup`.
- The generated client method looks like a function call, but deadlines make the network visible.
- gRPC status codes deserve translation at service boundaries.

## Koan 4: Failure Has A Shape

Goal: build intuition for the runtime behavior that HTTP/JSON often hides in conventions.

Experiments:

- Ask for an unknown SKU. Confirm Python returns `NOT_FOUND` and Go reports a checkout-domain error.
- Stop the Python server and run the Go command again. Observe connection failure wording.
- Lower the client deadline to `1 * time.Nanosecond`. Observe `DEADLINE_EXCEEDED`.
- Add a print/log of gRPC metadata or peer address on the Python side.

Questions:

- Which errors should cross the proto boundary as gRPC statuses?
- Which errors should become app-domain errors immediately?
- Where would retries belong?

## Koan 5: Optional Stretch

Pick one if time remains:

- Add `ListProducts` as a server-streaming RPC and compare it with paginated JSON.
- Add `currency_code = 4` to `Product`, regenerate, and watch how both languages change.
- Add request metadata like `x-workshop-user` and read it in Python.
- Enable server reflection and query the service with `grpcurl`.
