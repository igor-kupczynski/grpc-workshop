package checkout

import (
	"context"
	"errors"
	"testing"
)

func TestNewReceiptUsesPriceLookup(t *testing.T) {
	receipt, err := NewReceipt(context.Background(), NewLocalCatalog(), "notebook", 2)
	if err != nil {
		t.Fatalf("NewReceipt returned error: %v", err)
	}

	if receipt.TotalCents != 2598 {
		t.Fatalf("TotalCents = %d, want 2598", receipt.TotalCents)
	}
}

func TestNewReceiptRejectsInvalidQuantity(t *testing.T) {
	_, err := NewReceipt(context.Background(), NewLocalCatalog(), "notebook", 0)

	if !errors.Is(err, ErrInvalidQuantity) {
		t.Fatalf("error = %v, want ErrInvalidQuantity", err)
	}
}

func TestLocalCatalogReportsUnknownSKU(t *testing.T) {
	_, err := NewLocalCatalog().LookupProduct(context.Background(), "missing")

	if !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("error = %v, want ErrProductNotFound", err)
	}
}
