PYTHON ?= python3
GO ?= go

PYTHON_ARGS ?= --sku notebook --qty 2
GO_ARGS ?= list

.PHONY: test test-go test-python run-go run-python proto-gen clean

test: test-go test-python

test-go:
	cd go && $(GO) test ./...

test-python:
	PYTHONPATH=python/src $(PYTHON) -m unittest discover -s python/tests -v

run-go:
	cd go && $(GO) run ./cmd/catalog $(GO_ARGS)

run-python:
	PYTHONPATH=python/src $(PYTHON) -m checkout $(PYTHON_ARGS)

proto-gen:
	cd go && $(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	cd go && $(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	$(PYTHON) -m pip install -r python/requirements-grpc.txt
	PATH="$$($(GO) env GOPATH)/bin:$$PATH" $(PYTHON) -m grpc_tools.protoc -I proto \
		--python_out=python/src --grpc_python_out=python/src \
		--go_out=go --go_opt=module=github.com/igor-kupczynski/grpc-workshop/go \
		--go-grpc_out=go --go-grpc_opt=module=github.com/igor-kupczynski/grpc-workshop/go \
		proto/catalog/v1/catalog.proto

clean:
	rm -rf go/gen python/src/catalog/v1
