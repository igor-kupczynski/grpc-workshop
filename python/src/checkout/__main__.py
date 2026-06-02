from __future__ import annotations

import argparse
import sys

from checkout import InvalidQuantity, LocalCatalog, ProductNotFound, format_receipt, new_receipt, cataloggrpc


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="Create a checkout receipt.")
    parser.add_argument("--sku", default="notebook", help="product SKU to buy")
    parser.add_argument("--qty", type=int, default=1, help="quantity to buy")
    parser.add_argument("--catalog-addr", default="", help="catalog gRPC server address")
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)

    if args.catalog_addr == "":
        lookup = LocalCatalog()
    else:
        lookup = cataloggrpc.Client(args.catalog_addr)
        

    try:
        receipt = new_receipt(lookup, args.sku, args.qty)
    except ProductNotFound:
        print(f"unknown sku: {args.sku}", file=sys.stderr)
        return 2
    except InvalidQuantity as err:
        print(f"checkout: {err}", file=sys.stderr)
        return 2

    print(format_receipt(receipt))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
