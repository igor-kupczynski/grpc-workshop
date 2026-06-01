//go:build grpc

// Package cataloggrpc is intentionally empty at the start of the workshop.
//
// Koan 3 target:
//   - generate Go code from proto/catalog/v1/catalog.proto
//   - add a Client type that implements checkout.PriceLookup
//   - translate gRPC NOT_FOUND into checkout.ErrProductNotFound
//   - use a short per-RPC deadline so failures feel different from local calls
package cataloggrpc
