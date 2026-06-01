from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol


class InvalidQuantity(ValueError):
    """Raised when checkout quantity is not positive."""


class ProductNotFound(Exception):
    """Raised when a SKU is not present in the selected catalog."""


@dataclass(frozen=True)
class Product:
    sku: str
    name: str
    unit_price_cents: int


class PriceLookup(Protocol):
    def lookup_product(self, sku: str) -> Product:
        """Return product pricing for a SKU."""


class LocalCatalog:
    def __init__(self) -> None:
        self._products = {
            "notebook": Product(sku="notebook", name="Hardcover notebook", unit_price_cents=1299),
            "pencil": Product(sku="pencil", name="Mechanical pencil", unit_price_cents=349),
            "sticker": Product(sku="sticker", name="gRPC sticker pack", unit_price_cents=499),
        }

    def lookup_product(self, sku: str) -> Product:
        normalized_sku = sku.strip().lower()
        if normalized_sku not in self._products:
            raise ProductNotFound(normalized_sku)
        return self._products[normalized_sku]


@dataclass(frozen=True)
class Receipt:
    sku: str
    name: str
    quantity: int
    unit_price_cents: int
    total_cents: int


def new_receipt(lookup: PriceLookup, sku: str, quantity: int) -> Receipt:
    if quantity <= 0:
        raise InvalidQuantity("quantity must be greater than zero")

    product = lookup.lookup_product(sku)

    return Receipt(
        sku=product.sku,
        name=product.name,
        quantity=quantity,
        unit_price_cents=product.unit_price_cents,
        total_cents=product.unit_price_cents * quantity,
    )


def format_cents(cents: int) -> str:
    return f"${cents / 100:.2f}"


def format_receipt(receipt: Receipt) -> str:
    return (
        f"{receipt.quantity} x {receipt.name} "
        f"({format_cents(receipt.unit_price_cents)}) = {format_cents(receipt.total_cents)}"
    )
