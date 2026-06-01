import unittest

from catalog import store


class StoreTests(unittest.TestCase):
    def test_get_product_normalizes_sku(self) -> None:
        product = store.get_product(" NOTEBOOK ")

        self.assertEqual(product.sku, "notebook")
        self.assertEqual(product.unit_price_cents, 1299)

    def test_get_product_raises_for_unknown_sku(self) -> None:
        with self.assertRaises(store.ProductNotFound):
            store.get_product("missing")

    def test_list_products_is_sorted_by_sku(self) -> None:
        skus = [product.sku for product in store.list_products()]

        self.assertEqual(skus, sorted(skus))


if __name__ == "__main__":
    unittest.main()
