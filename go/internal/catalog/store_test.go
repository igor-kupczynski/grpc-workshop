package catalog

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type fixtureProduct struct {
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	UnitPriceCents int    `json:"unit_price_cents"`
}

func loadProductFixture(t *testing.T) []Product {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "catalog", "products.json"))
	if err != nil {
		t.Fatalf("read product fixture: %v", err)
	}

	var fixture []fixtureProduct
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode product fixture: %v", err)
	}

	products := make([]Product, 0, len(fixture))
	for _, product := range fixture {
		products = append(products, Product{
			SKU:            product.SKU,
			Name:           product.Name,
			UnitPriceCents: product.UnitPriceCents,
		})
	}

	return products
}

func TestProductsMatchSharedFixture(t *testing.T) {
	if got, want := ListProducts(), loadProductFixture(t); !reflect.DeepEqual(got, want) {
		t.Fatalf("ListProducts() = %#v, want shared fixture %#v", got, want)
	}
}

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
