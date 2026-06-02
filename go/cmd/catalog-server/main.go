package main

import (
	"fmt"
	"os"

	"github.com/igor-kupczynski/grpc-workshop/go/internal/cataloggrpc"
)

func main() {
	address := "127.0.0.1:50051"
	fmt.Println("serving catalog gRPC server on", address)
	err := cataloggrpc.Serve(address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to serve: %v\n", err)
		os.Exit(1)
	}
}
