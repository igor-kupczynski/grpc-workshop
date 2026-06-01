import json
from pathlib import Path
import unittest

from checkout import InvalidQuantity, LocalCatalog, Product, ProductNotFound, new_receipt


PRODUCT_FIXTURE = (
    Path(__file__).resolve().parents[2] / "testdata" / "catalog" / "products.json"
)


class CheckoutTests(unittest.TestCase):
    def test_local_catalog_matches_shared_fixture(self) -> None:
        # The workshop intentionally starts with duplicated local seed data.
        # This test keeps that duplication from drifting by accident.
        with PRODUCT_FIXTURE.open() as fixture:
            expected = {
                item["sku"]: Product(
                    sku=item["sku"],
                    name=item["name"],
                    unit_price_cents=item["unit_price_cents"],
                )
                for item in json.load(fixture)
            }

        self.assertEqual(LocalCatalog()._products, expected)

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

    def test_product_not_found_is_not_key_error(self) -> None:
        with self.assertRaises(ProductNotFound) as err:
            LocalCatalog().lookup_product("missing")

        self.assertNotIsInstance(err.exception, KeyError)


if __name__ == "__main__":
    unittest.main()
