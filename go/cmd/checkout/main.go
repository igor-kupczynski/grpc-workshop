package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/igor-kupczynski/grpc-workshop/go/internal/checkout"
)

func main() {
	sku := flag.String("sku", "notebook", "product SKU to buy")
	quantity := flag.Int("qty", 1, "quantity to buy")
	flag.Parse()

	receipt, err := checkout.NewReceipt(
		context.Background(),
		checkout.NewLocalCatalog(),
		*sku,
		*quantity,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "checkout: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(checkout.FormatReceipt(receipt))
}
