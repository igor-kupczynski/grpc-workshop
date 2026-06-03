from __future__ import annotations

import grpc
from catalog.v1 import catalog_pb2, catalog_pb2_grpc
from checkout.core import Product, ProductNotFound

class Client:
    """Completed during Koan 3."""

    def __init__(self, address: str) -> None:
        self._channel = grpc.insecure_channel(address)
        self._stub = catalog_pb2_grpc.CatalogServiceStub(self._channel)

    def lookup_product(self, sku: str) -> Product:
        try:
            response = self._stub.GetProduct(catalog_pb2.GetProductRequest(sku=sku), timeout=0.5)
        except grpc.RpcError as e:
            if e.code() == grpc.StatusCode.NOT_FOUND:
                raise ProductNotFound(sku) from e
            raise RuntimeError(f"catalog lookup failed: {e.code()}: {e.details()}") from e
        return _translate_product(response.product)

    def list_products(self) -> list[Product]:
        products = []
        try:
            for response in self._stub.ListProducts(catalog_pb2.ListProductsRequest(), timeout=0.5):
                products.append(_translate_product(response))
        except grpc.RpcError as e:
            raise RuntimeError(f"catalog list failed: {e.code()}: {e.details()}") from e
        return products

    def close(self) -> None:
        self._channel.close()


def _translate_product(product: catalog_pb2.Product) -> Product:
    return Product(sku=product.sku, name=product.name, unit_price_cents=product.unit_price_cents)