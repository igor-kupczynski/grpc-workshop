package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/igor-kupczynski/grpc-workshop/go/internal/catalog"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "list":
		for _, product := range catalog.ListProducts() {
			fmt.Println(catalog.FormatProduct(product))
		}
	case "get":
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, "catalog get requires a SKU")
			os.Exit(2)
		}

		product, err := catalog.GetProduct(os.Args[2])
		if errors.Is(err, catalog.ErrProductNotFound) {
			fmt.Fprintf(os.Stderr, "unknown sku: %s\n", os.Args[2])
			os.Exit(2)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "catalog: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(catalog.FormatProduct(product))
	default:
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: catalog list | catalog get SKU")
}
