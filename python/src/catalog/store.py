from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class Product:
    sku: str
    name: str
    unit_price_cents: int


class ProductNotFound(KeyError):
    """Raised when a SKU is not present in the local catalog."""


CATALOG: dict[str, Product] = {
    "notebook": Product(sku="notebook", name="Hardcover notebook", unit_price_cents=1299),
    "pencil": Product(sku="pencil", name="Mechanical pencil", unit_price_cents=349),
    "sticker": Product(sku="sticker", name="gRPC sticker pack", unit_price_cents=499),
}


def list_products() -> list[Product]:
    return sorted(CATALOG.values(), key=lambda product: product.sku)


def get_product(sku: str) -> Product:
    normalized_sku = sku.strip().lower()
    if normalized_sku not in CATALOG:
        raise ProductNotFound(normalized_sku)
    return CATALOG[normalized_sku]


def format_cents(cents: int) -> str:
    return f"${cents / 100:.2f}"


def format_product(product: Product) -> str:
    return f"{product.sku}: {product.name} ({format_cents(product.unit_price_cents)})"
