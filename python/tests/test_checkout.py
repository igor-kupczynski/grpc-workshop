import unittest

from checkout import InvalidQuantity, LocalCatalog, ProductNotFound, new_receipt


class CheckoutTests(unittest.TestCase):
    def test_new_receipt_uses_price_lookup(self) -> None:
        receipt = new_receipt(LocalCatalog(), "notebook", 2)

        self.assertEqual(receipt.sku, "notebook")
        self.assertEqual(receipt.total_cents, 2598)

    def test_new_receipt_rejects_invalid_quantity(self) -> None:
        with self.assertRaises(InvalidQuantity):
            new_receipt(LocalCatalog(), "notebook", 0)

    def test_local_catalog_normalizes_sku(self) -> None:
        product = LocalCatalog().lookup_product(" NOTEBOOK ")

        self.assertEqual(product.sku, "notebook")
        self.assertEqual(product.unit_price_cents, 1299)

    def test_local_catalog_raises_for_unknown_sku(self) -> None:
        with self.assertRaises(ProductNotFound):
            LocalCatalog().lookup_product("missing")


if __name__ == "__main__":
    unittest.main()
