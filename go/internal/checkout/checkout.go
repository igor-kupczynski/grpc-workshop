package checkout

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidQuantity = errors.New("quantity must be greater than zero")
	ErrProductNotFound = errors.New("product not found")
)

type Product struct {
	SKU            string
	Name           string
	UnitPriceCents int
}

type PriceLookup interface {
	LookupProduct(ctx context.Context, sku string) (Product, error)
}

type LocalCatalog map[string]Product

func NewLocalCatalog() LocalCatalog {
	return LocalCatalog{
		"notebook": {SKU: "notebook", Name: "Hardcover notebook", UnitPriceCents: 1299},
		"pencil":   {SKU: "pencil", Name: "Mechanical pencil", UnitPriceCents: 349},
		"sticker":  {SKU: "sticker", Name: "gRPC sticker pack", UnitPriceCents: 499},
	}
}

func (catalog LocalCatalog) LookupProduct(ctx context.Context, sku string) (Product, error) {
	select {
	case <-ctx.Done():
		return Product{}, ctx.Err()
	default:
	}

	normalizedSKU := strings.ToLower(strings.TrimSpace(sku))
	product, ok := catalog[normalizedSKU]
	if !ok {
		return Product{}, fmt.Errorf("%w: %s", ErrProductNotFound, normalizedSKU)
	}

	return product, nil
}

type Receipt struct {
	SKU            string
	Name           string
	Quantity       int
	UnitPriceCents int
	TotalCents     int
}

func NewReceipt(ctx context.Context, lookup PriceLookup, sku string, quantity int) (Receipt, error) {
	if quantity <= 0 {
		return Receipt{}, ErrInvalidQuantity
	}

	product, err := lookup.LookupProduct(ctx, sku)
	if err != nil {
		return Receipt{}, err
	}

	return Receipt{
		SKU:            product.SKU,
		Name:           product.Name,
		Quantity:       quantity,
		UnitPriceCents: product.UnitPriceCents,
		TotalCents:     product.UnitPriceCents * quantity,
	}, nil
}

func FormatCents(cents int) string {
	return fmt.Sprintf("$%.2f", float64(cents)/100)
}

func FormatReceipt(receipt Receipt) string {
	return fmt.Sprintf(
		"%d x %s (%s) = %s",
		receipt.Quantity,
		receipt.Name,
		FormatCents(receipt.UnitPriceCents),
		FormatCents(receipt.TotalCents),
	)
}
