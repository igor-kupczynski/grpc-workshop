//go:build grpc

// Package cataloggrpc is intentionally stubbed at the start of the workshop.
//
// Koan 2 target:
//   - generate Go code from proto/catalog/v1/catalog.proto
//   - implement the generated CatalogServiceServer interface
//   - expose catalog.GetProduct through GetProduct
//   - translate catalog.ErrProductNotFound into codes.NotFound
//   - listen on 127.0.0.1:50051 by default
package cataloggrpc

import "fmt"

func Serve(address string) error {
	return fmt.Errorf("implement the Go gRPC server in Koan 2; it should listen on %s by default", address)
}
