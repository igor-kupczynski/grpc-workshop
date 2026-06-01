package catalog

import (
	"errors"
	"testing"
)

func TestGetProductNormalizesSKU(t *testing.T) {
	product, err := GetProduct(" NOTEBOOK ")
	if err != nil {
		t.Fatalf("GetProduct returned error: %v", err)
	}

	if product.SKU != "notebook" {
		t.Fatalf("SKU = %q, want notebook", product.SKU)
	}

	if product.UnitPriceCents != 1299 {
		t.Fatalf("UnitPriceCents = %d, want 1299", product.UnitPriceCents)
	}
}

func TestGetProductReportsUnknownSKU(t *testing.T) {
	_, err := GetProduct("missing")

	if !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("error = %v, want ErrProductNotFound", err)
	}
}

func TestListProductsIsSortedBySKU(t *testing.T) {
	products := ListProducts()

	for i := 1; i < len(products); i++ {
		if products[i-1].SKU > products[i].SKU {
			t.Fatalf("products are not sorted by SKU: %#v", products)
		}
	}
}
