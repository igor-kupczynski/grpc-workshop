package catalog

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var ErrProductNotFound = errors.New("product not found")

type Product struct {
	SKU            string
	Name           string
	UnitPriceCents int
}

var products = map[string]Product{
	"notebook": {SKU: "notebook", Name: "Hardcover notebook", UnitPriceCents: 1299},
	"pencil":   {SKU: "pencil", Name: "Mechanical pencil", UnitPriceCents: 349},
	"sticker":  {SKU: "sticker", Name: "gRPC sticker pack", UnitPriceCents: 499},
}

func ListProducts() []Product {
	result := make([]Product, 0, len(products))
	for _, product := range products {
		result = append(result, product)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].SKU < result[j].SKU
	})

	return result
}

func GetProduct(sku string) (Product, error) {
	normalizedSKU := strings.ToLower(strings.TrimSpace(sku))
	product, ok := products[normalizedSKU]
	if !ok {
		return Product{}, fmt.Errorf("%w: %s", ErrProductNotFound, normalizedSKU)
	}

	return product, nil
}

func FormatCents(cents int) string {
	return fmt.Sprintf("$%.2f", float64(cents)/100)
}

func FormatProduct(product Product) string {
	return fmt.Sprintf(
		"%s: %s (%s)",
		product.SKU,
		product.Name,
		FormatCents(product.UnitPriceCents),
	)
}
