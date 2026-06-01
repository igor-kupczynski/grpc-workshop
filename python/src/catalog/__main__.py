from __future__ import annotations

import argparse
import sys

from catalog import store


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="Inspect the local Python product catalog.")
    subparsers = parser.add_subparsers(dest="command", required=True)

    subparsers.add_parser("list", help="List products in the local catalog.")

    get_parser = subparsers.add_parser("get", help="Show one product by SKU.")
    get_parser.add_argument("sku", help="Product SKU, for example 'notebook'.")

    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)

    if args.command == "list":
        for product in store.list_products():
            print(store.format_product(product))
        return 0

    if args.command == "get":
        try:
            print(store.format_product(store.get_product(args.sku)))
        except store.ProductNotFound:
            print(f"unknown sku: {args.sku}", file=sys.stderr)
            return 2
        return 0

    raise AssertionError(f"unhandled command: {args.command}")


if __name__ == "__main__":
    raise SystemExit(main())
