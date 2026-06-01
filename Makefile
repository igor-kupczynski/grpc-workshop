UV ?= uv
PYTHON ?= python
GO ?= go

PROTOC_GEN_GO_VERSION ?= v1.36.11
PROTOC_GEN_GO_GRPC_VERSION ?= v1.6.2
GO_GRPC_VERSION ?= v1.81.1
GO_PROTOBUF_VERSION ?= v1.36.11

PYTHON_ARGS ?= --sku notebook --qty 2
GO_ARGS ?= list

.PHONY: test test-go test-python run-go run-python proto-gen clean

test: test-go test-python

test-go:
	cd go && $(GO) test ./...

test-python:
	PYTHONPATH=python/src $(UV) run --project python $(PYTHON) -m unittest discover -s python/tests -v

run-go:
	cd go && $(GO) run ./cmd/catalog $(GO_ARGS)

run-python:
	PYTHONPATH=python/src $(UV) run --project python $(PYTHON) -m checkout $(PYTHON_ARGS)

proto-gen:
	cd go && $(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	cd go && $(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION)
	PATH="$$($(GO) env GOPATH)/bin:$$PATH" $(UV) run --project python --extra grpc $(PYTHON) -m grpc_tools.protoc -I proto \
		--python_out=python/src --grpc_python_out=python/src \
		--go_out=go --go_opt=module=github.com/igor-kupczynski/grpc-workshop/go \
		--go-grpc_out=go --go-grpc_opt=module=github.com/igor-kupczynski/grpc-workshop/go \
		proto/catalog/v1/catalog.proto
	cd go && $(GO) get google.golang.org/grpc@$(GO_GRPC_VERSION) google.golang.org/protobuf@$(GO_PROTOBUF_VERSION)
	cd go && $(GO) mod tidy

clean:
	rm -rf go/gen python/src/catalog
